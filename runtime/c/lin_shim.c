#include "lin_runtime.h"

#include <setjmp.h>
#include <stdlib.h>
#include <string.h>
#ifdef _WIN32
#ifndef _WIN32_WINNT
#define _WIN32_WINNT 0x0600
#endif
#define WIN32_LEAN_AND_MEAN
#include <fcntl.h>
#include <io.h>
#include <windows.h>
#else
#include <dirent.h>
#include <pthread.h>
#include <sys/stat.h>
#include <time.h>
#endif

// Helpers exported by Pure Lin runtime (runtime/*.lin -> runtime/c/lin_core.c).
extern size_t lin_rt_defer_used(void);
extern void lin_rt_defer_restore(size_t top_off, size_t used);
extern int lin_rt_gc_inhibit_get(void);
extern void lin_rt_gc_inhibit_set(int v);
extern void *lin_rt_gc_alloc_bytes(size_t sz);
extern void lin_rt_task_run_and_cleanup(void *raw_task);

static inline LinString lin_str_heap(char *data, int64_t len) {
    LinString s;
    s.data = data;
    s.len = len;
    s.heap = 1;
    return s;
}

// --- Platform GC Lock & Standard Stream I/O Shims ---

#ifdef _WIN32
static SRWLOCK lin_gc_mu = SRWLOCK_INIT;
void lin_plat_gc_lock(void) { AcquireSRWLockExclusive(&lin_gc_mu); }
void lin_plat_gc_unlock(void) { ReleaseSRWLockExclusive(&lin_gc_mu); }
#else
static pthread_mutex_t lin_gc_mu = PTHREAD_MUTEX_INITIALIZER;
void lin_plat_gc_lock(void) { pthread_mutex_lock(&lin_gc_mu); }
void lin_plat_gc_unlock(void) { pthread_mutex_unlock(&lin_gc_mu); }
#endif

static void lin_plat_write_stream(FILE *stream, const char *data, int64_t len, bool nl) {
#ifdef _WIN32
    int fd = _fileno(stream);
    if (fd >= 0) {
        HANDLE h = (HANDLE)_get_osfhandle(fd);
        DWORD mode = 0;
        if (h != INVALID_HANDLE_VALUE && GetConsoleMode(h, &mode)) {
            fflush(stream);
            if (len > 0 && data != NULL) {
                int wlen = MultiByteToWideChar(CP_UTF8, 0, data, (int)len, NULL, 0);
                if (wlen > 0) {
                    wchar_t stack_buf[512];
                    wchar_t *wbuf = wlen <= 512 ? stack_buf : (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
                    if (wbuf != NULL) {
                        MultiByteToWideChar(CP_UTF8, 0, data, (int)len, wbuf, wlen);
                        DWORD written = 0;
                        WriteConsoleW(h, wbuf, (DWORD)wlen, &written, NULL);
                        if (wbuf != stack_buf) free(wbuf);
                    }
                }
            }
            if (nl) {
                DWORD written = 0;
                WriteConsoleW(h, L"\r\n", 2, &written, NULL);
            }
            return;
        }
    }
#endif
    if (len > 0 && data != NULL) {
        fwrite(data, 1, (size_t)len, stream);
    }
    if (nl) fputc('\n', stream);
}

void lin_plat_write_stdout(const char *data, int64_t len, bool nl) {
    lin_plat_write_stream(stdout, data, len, nl);
}

void lin_plat_write_stderr(const char *data, int64_t len, bool nl) {
    lin_plat_write_stream(stderr, data, len, nl);
    fflush(stderr);
}

void lin_plat_write_panic(const char *data, int64_t len) {
    lin_plat_write_stream(stderr, "panic: ", 7, false);
    lin_plat_write_stream(stderr, data, len, true);
    fflush(stderr);
}

void lin_plat_flush_stdout(void) {
    fflush(stdout);
}

// --- Panic / Recover (setjmp / longjmp stack frames) ---

typedef struct LinRecoverFrame {
    jmp_buf jmp;
    struct LinRecoverFrame *prev;
    LinGcRootFrame *saved_gc_top;
    size_t saved_defer_top;
    size_t saved_defer_used;
    int saved_gc_inhibit;
    size_t msg_len;
    char msg_buf[512];
} LinRecoverFrame;

static _Thread_local LinRecoverFrame *lin_recover_top = NULL;

void *lin_plat_try_recover_unwind(const char *msg_data, int64_t msg_len,
                                  LinGcRootFrame **out_top, size_t *out_defer_top,
                                  size_t *out_defer_used, int *out_inhibit) {
    if (lin_recover_top == NULL) return NULL;
    LinRecoverFrame *rf = lin_recover_top;
    size_t n = msg_len > 0 ? (size_t)msg_len : 0;
    if (n >= sizeof(rf->msg_buf)) n = sizeof(rf->msg_buf) - 1;
    if (n > 0 && msg_data != NULL) memcpy(rf->msg_buf, msg_data, n);
    rf->msg_buf[n] = '\0';
    rf->msg_len = n;
    *out_top = rf->saved_gc_top;
    *out_defer_top = rf->saved_defer_top;
    *out_defer_used = rf->saved_defer_used;
    *out_inhibit = rf->saved_gc_inhibit;
    return rf;
}

_Noreturn void lin_plat_recover_longjmp(void *frame) {
    LinRecoverFrame *rf = (LinRecoverFrame *)frame;
    lin_recover_top = rf->prev;
    longjmp(rf->jmp, 1);
}

bool lin_recover_run(LinRecoverFn fn, void *env, LinString *out_err) {
    LinRecoverFrame rf;
    rf.prev = lin_recover_top;
    rf.saved_gc_top = lin_gc_top_frame;
    rf.saved_defer_top = lin_defer_mark();
    rf.saved_defer_used = lin_rt_defer_used();
    rf.saved_gc_inhibit = lin_rt_gc_inhibit_get();
    rf.msg_len = 0;
    rf.msg_buf[0] = '\0';
    lin_recover_top = &rf;
    if (setjmp(rf.jmp) == 0) {
        fn(env);
        lin_recover_top = rf.prev;
        return true;
    }
    *out_err = lin_str_from_bytes((const uint8_t *)rf.msg_buf, (int64_t)rf.msg_len);
    return false;
}

// --- Testing Harness (setjmp / longjmp test frames) ---

#define LIN_TEST_MAX_DEPTH 16

typedef struct {
    jmp_buf jmp;
    LinGcRootFrame *saved_top;
    size_t saved_defer_top;
    size_t saved_defer_used;
    LinRecoverFrame *saved_recover_top;
    char fail_buf[512];
    char log_buf[2048];
    size_t log_len;
    bool soft_failed;
} LinTestFrame;

static LinTestFrame lin_test_frames[LIN_TEST_MAX_DEPTH];
static int lin_test_depth = 0;
static int64_t lin_test_passed = 0;
static int64_t lin_test_failed = 0;
static int64_t lin_test_skipped = 0;

bool lin_plat_test_active(void) {
    return lin_test_depth > 0;
}

void lin_test_fail(LinString msg) {
    if (lin_test_depth > 0) {
        LinTestFrame *f = &lin_test_frames[lin_test_depth - 1];
        size_t n = msg.len > 0 ? (size_t)msg.len : 0;
        if (n >= sizeof(f->fail_buf)) {
            n = sizeof(f->fail_buf) - 1;
        }
        if (n > 0 && msg.data != NULL) {
            memcpy(f->fail_buf, msg.data, n);
        }
        f->fail_buf[n] = '\0';
        lin_defer_run_until(f->saved_defer_top);
        lin_rt_defer_restore(f->saved_defer_top, f->saved_defer_used);
        lin_recover_top = f->saved_recover_top;
        lin_gc_top_frame = f->saved_top;
        lin_rt_gc_inhibit_set(0);
        longjmp(f->jmp, 1);
    }
    fprintf(stderr, "ASSERTION FAILED: ");
    if (msg.len > 0 && msg.data != NULL) {
        fwrite(msg.data, 1, (size_t)msg.len, stderr);
    }
    fputc('\n', stderr);
    exit(1);
}

void lin_test_error(LinString msg) {
    if (lin_test_depth > 0) {
        LinTestFrame *f = &lin_test_frames[lin_test_depth - 1];
        f->soft_failed = true;
        if (f->fail_buf[0] == '\0') {
            size_t n = msg.len > 0 ? (size_t)msg.len : 0;
            if (n >= sizeof(f->fail_buf)) n = sizeof(f->fail_buf) - 1;
            if (n > 0 && msg.data != NULL) memcpy(f->fail_buf, msg.data, n);
            f->fail_buf[n] = '\0';
        }
        lin_test_log(msg);
        return;
    }
    lin_test_fail(msg);
}

void lin_test_skip(LinString reason) {
    if (lin_test_depth > 0) {
        LinTestFrame *f = &lin_test_frames[lin_test_depth - 1];
        size_t n = reason.len > 0 ? (size_t)reason.len : 0;
        if (n >= sizeof(f->fail_buf)) n = sizeof(f->fail_buf) - 1;
        if (n > 0 && reason.data != NULL) memcpy(f->fail_buf, reason.data, n);
        f->fail_buf[n] = '\0';
        lin_defer_run_until(f->saved_defer_top);
        lin_rt_defer_restore(f->saved_defer_top, f->saved_defer_used);
        lin_recover_top = f->saved_recover_top;
        lin_gc_top_frame = f->saved_top;
        lin_rt_gc_inhibit_set(0);
        longjmp(f->jmp, 2);
    }
}

void lin_test_log(LinString msg) {
    if (lin_test_depth > 0) {
        LinTestFrame *f = &lin_test_frames[lin_test_depth - 1];
        size_t avail = sizeof(f->log_buf) - 1 - f->log_len;
        if (avail > 2 && msg.len > 0 && msg.data != NULL) {
            size_t n = (size_t)msg.len < avail - 2 ? (size_t)msg.len : avail - 2;
            memcpy(f->log_buf + f->log_len, msg.data, n);
            f->log_len += n;
            f->log_buf[f->log_len++] = '\n';
            f->log_buf[f->log_len] = '\0';
        }
    }
}

static void lin_test_finish_frame(const char *name, int status, LinTestFrame *f, bool count_top) {
    if (status == 0 && !f->soft_failed) {
        if (count_top) lin_test_passed++;
        printf("PASS %s\n", name);
    } else if (status == 2) {
        if (count_top) lin_test_skipped++;
        printf("SKIP %s: %s\n", name, f->fail_buf);
    } else {
        if (count_top) lin_test_failed++;
        printf("FAIL %s: %s\n", name, f->fail_buf);
        if (f->log_len > 0) {
            fwrite(f->log_buf, 1, f->log_len, stdout);
        }
    }
    fflush(stdout);
}

void lin_test_run(const char *name, void (*fn)(void)) {
    if (lin_test_depth >= LIN_TEST_MAX_DEPTH) return;
    LinTestFrame *f = &lin_test_frames[lin_test_depth++];
    f->saved_top = lin_gc_top_frame;
    f->saved_defer_top = lin_defer_mark();
    f->saved_defer_used = lin_rt_defer_used();
    f->saved_recover_top = lin_recover_top;
    f->fail_buf[0] = '\0';
    f->log_buf[0] = '\0';
    f->log_len = 0;
    f->soft_failed = false;
    int status = setjmp(f->jmp);
    if (status == 0) {
        fn();
    }
    lin_test_depth--;
    lin_test_finish_frame(name, status, f, true);
}

void lin_test_run_ctx(const char *name, void (*fn)(void *), void *ctx) {
    if (lin_test_depth >= LIN_TEST_MAX_DEPTH) return;
    LinTestFrame *f = &lin_test_frames[lin_test_depth++];
    f->saved_top = lin_gc_top_frame;
    f->saved_defer_top = lin_defer_mark();
    f->saved_defer_used = lin_rt_defer_used();
    f->saved_recover_top = lin_recover_top;
    f->fail_buf[0] = '\0';
    f->log_buf[0] = '\0';
    f->log_len = 0;
    f->soft_failed = false;
    int status = setjmp(f->jmp);
    if (status == 0) {
        fn(ctx);
    }
    lin_test_depth--;
    lin_test_finish_frame(name, status, f, true);
}

void lin_test_subrun(LinString parent, LinString sub, void (*fn)(void *, void *), void *env, void *sub_ctx) {
    if (lin_test_depth >= LIN_TEST_MAX_DEPTH) return;
    char full[256];
    int plen = parent.len > 120 ? 120 : (int)parent.len;
    int slen = sub.len > 120 ? 120 : (int)sub.len;
    snprintf(full, sizeof(full), "%.*s/%.*s",
        plen, parent.data ? parent.data : "",
        slen, sub.data ? sub.data : "");
    LinTestFrame *f = &lin_test_frames[lin_test_depth++];
    f->saved_top = lin_gc_top_frame;
    f->saved_defer_top = lin_defer_mark();
    f->saved_defer_used = lin_rt_defer_used();
    f->saved_recover_top = lin_recover_top;
    f->fail_buf[0] = '\0';
    f->log_buf[0] = '\0';
    f->log_len = 0;
    f->soft_failed = false;
    int status = setjmp(f->jmp);
    if (status == 0) {
        fn(env, sub_ctx);
    }
    lin_test_depth--;
    if (status == 1 || f->soft_failed) {
        if (lin_test_depth > 0) {
            lin_test_frames[lin_test_depth - 1].soft_failed = true;
            if (lin_test_frames[lin_test_depth - 1].fail_buf[0] == '\0') {
                snprintf(lin_test_frames[lin_test_depth - 1].fail_buf,
                    sizeof(lin_test_frames[lin_test_depth - 1].fail_buf),
                    "subtest %s failed", full);
            }
        }
    }
    lin_test_finish_frame(full, status, f, false);
}

void lin_test_summary(void) {
    if (lin_test_failed > 0) {
        printf("%lld passed, %lld failed\n", (long long)lin_test_passed, (long long)lin_test_failed);
        fflush(stdout);
        lin_os_exit(1);
    } else if (lin_test_skipped > 0) {
        printf("%lld passed, %lld skipped\n", (long long)lin_test_passed, (long long)lin_test_skipped);
        fflush(stdout);
    } else {
        printf("%lld passed\n", (long long)lin_test_passed);
        fflush(stdout);
    }
}

// --- OS / File / Env / Time / Process Shims ---

static int lin_saved_argc = 0;
static char **lin_saved_argv = NULL;

#ifdef _WIN32
static UINT lin_saved_console_out_cp = 0;
static UINT lin_saved_console_cp = 0;
static bool lin_console_cp_saved = false;

static void lin_restore_console_cp(void) {
    if (!lin_console_cp_saved) return;
    if (lin_saved_console_out_cp != 0 && lin_saved_console_out_cp != CP_UTF8) {
        SetConsoleOutputCP(lin_saved_console_out_cp);
    }
    if (lin_saved_console_cp != 0 && lin_saved_console_cp != CP_UTF8) {
        SetConsoleCP(lin_saved_console_cp);
    }
}

static void lin_init_console_utf8(void) {
    if (lin_console_cp_saved) return;
    lin_saved_console_out_cp = GetConsoleOutputCP();
    lin_saved_console_cp = GetConsoleCP();
    if (lin_saved_console_out_cp == 0 && lin_saved_console_cp == 0) return;
    lin_console_cp_saved = true;
    if (lin_saved_console_out_cp != 0 && lin_saved_console_out_cp != CP_UTF8) {
        SetConsoleOutputCP(CP_UTF8);
    }
    if (lin_saved_console_cp != 0 && lin_saved_console_cp != CP_UTF8) {
        SetConsoleCP(CP_UTF8);
    }
    atexit(lin_restore_console_cp);
}
#endif

void lin_set_args(int argc, char **argv) {
    lin_saved_argc = argc;
    lin_saved_argv = argv;
#ifdef _WIN32
    lin_init_console_utf8();
#endif
}

LinList *lin_os_args(void) {
    LinList *l = lin_list_new(sizeof(LinString), lin_saved_argc > 0 ? lin_saved_argc : 4);
    for (int i = 0; i < lin_saved_argc; i++) {
        const char *s = lin_saved_argv[i];
        LinString ls = lin_str_lit(s, (int64_t)strlen(s));
        lin_list_ensure(l, l->len + 1);
        ((LinString *)l->data)[l->len++] = ls;
    }
    return l;
}

LinString lin_os_env(LinString name) {
    char *cname = (char *)malloc((size_t)name.len + 1);
    memcpy(cname, name.data, (size_t)name.len);
    cname[name.len] = '\0';
    const char *val = getenv(cname);
    free(cname);
    if (val == NULL) return lin_str_lit("", 0);
    int64_t n = (int64_t)strlen(val);
    char *buf = (char *)lin_rt_gc_alloc_bytes((size_t)n + 1);
    memcpy(buf, val, (size_t)n + 1);
    return lin_str_heap(buf, n);
}

LinString lin_os_read_file(LinString path) {
    char *cpath = (char *)malloc((size_t)path.len + 1);
    memcpy(cpath, path.data, (size_t)path.len);
    cpath[path.len] = '\0';
    FILE *fp = fopen(cpath, "rb");
    free(cpath);
    if (fp == NULL) {
        return lin_str_lit("", 0);
    }
    fseek(fp, 0, SEEK_END);
    long sz = ftell(fp);
    fseek(fp, 0, SEEK_SET);
    if (sz < 0) sz = 0;
    char *buf = (char *)lin_rt_gc_alloc_bytes((size_t)sz + 1);
    size_t readn = fread(buf, 1, (size_t)sz, fp);
    fclose(fp);
    buf[readn] = '\0';
    return lin_str_heap(buf, (int64_t)readn);
}

bool lin_os_write_file(LinString path, LinString content) {
    char *cpath = (char *)malloc((size_t)path.len + 1);
    memcpy(cpath, path.data, (size_t)path.len);
    cpath[path.len] = '\0';
    FILE *fp = fopen(cpath, "wb");
    free(cpath);
    if (fp == NULL) return false;
    size_t written = 0;
    if (content.len > 0) {
        written = fwrite(content.data, 1, (size_t)content.len, fp);
    }
    fclose(fp);
    return written == (size_t)content.len;
}

void *lin_fs_open(LinString path, LinString mode) {
    char *cpath = (char *)malloc((size_t)path.len + 1);
    memcpy(cpath, path.data, (size_t)path.len);
    cpath[path.len] = '\0';
    char *cmode = (char *)malloc((size_t)mode.len + 1);
    memcpy(cmode, mode.data, (size_t)mode.len);
    cmode[mode.len] = '\0';
    FILE *fp = fopen(cpath, cmode);
    free(cpath);
    free(cmode);
    return (void *)fp;
}

int64_t lin_fs_write(void *fp, LinString content) {
    if (!fp) return -1;
    if (content.len <= 0) return 0;
    return (int64_t)fwrite(content.data, 1, (size_t)content.len, (FILE *)fp);
}

LinString lin_fs_read_chunk(void *fp, int64_t cap) {
    if (!fp || cap <= 0) return lin_str_lit("", 0);
    char *buf = (char *)lin_rt_gc_alloc_bytes((size_t)cap + 1);
    size_t n = fread(buf, 1, (size_t)cap, (FILE *)fp);
    buf[n] = '\0';
    return lin_str_heap(buf, (int64_t)n);
}

void lin_fs_close(void *fp) {
    if (fp) fclose((FILE *)fp);
}

bool lin_os_is_dir(LinString path) {
    if (path.len <= 0) return false;
    char *cpath = (char *)malloc((size_t)path.len + 1);
    memcpy(cpath, path.data, (size_t)path.len);
    cpath[path.len] = '\0';
#ifdef _WIN32
    DWORD attr = GetFileAttributesA(cpath);
    free(cpath);
    return attr != INVALID_FILE_ATTRIBUTES && (attr & FILE_ATTRIBUTE_DIRECTORY) != 0;
#else
    struct stat st;
    int rc = stat(cpath, &st);
    free(cpath);
    return rc == 0 && S_ISDIR(st.st_mode);
#endif
}

static int lin_cmp_str_ptr(const void *a, const void *b) {
    const LinString *sa = (const LinString *)a;
    const LinString *sb = (const LinString *)b;
    int64_t minLen = sa->len < sb->len ? sa->len : sb->len;
    int cmp = minLen > 0 ? memcmp(sa->data, sb->data, (size_t)minLen) : 0;
    if (cmp != 0) return cmp;
    if (sa->len < sb->len) return -1;
    if (sa->len > sb->len) return 1;
    return 0;
}

LinList *lin_os_list_dir(LinString dir) {
    int prevInhibit = lin_rt_gc_inhibit_get();
    lin_rt_gc_inhibit_set(prevInhibit + 1);
    LinList *out = lin_list_new_traced(sizeof(LinString), 8, LIN_ELEM_STR, NULL);
    if (dir.len <= 0) {
        lin_rt_gc_inhibit_set(prevInhibit);
        return out;
    }
#ifdef _WIN32
    char *pattern = (char *)malloc((size_t)dir.len + 4);
    memcpy(pattern, dir.data, (size_t)dir.len);
    pattern[dir.len] = '\\';
    pattern[dir.len + 1] = '*';
    pattern[dir.len + 2] = '\0';
    WIN32_FIND_DATAA ffd;
    HANDLE hFind = FindFirstFileA(pattern, &ffd);
    free(pattern);
    if (hFind != INVALID_HANDLE_VALUE) {
        do {
            const char *name = ffd.cFileName;
            if (strcmp(name, ".") == 0 || strcmp(name, "..") == 0) continue;
            int64_t n = (int64_t)strlen(name);
            char *buf = (char *)lin_rt_gc_alloc_bytes((size_t)n + 1);
            memcpy(buf, name, (size_t)n + 1);
            lin_list_ensure(out, out->len + 1);
            ((LinString *)out->data)[out->len++] = lin_str_heap(buf, n);
        } while (FindNextFileA(hFind, &ffd) != 0);
        FindClose(hFind);
    }
#else
    char *cdir = (char *)malloc((size_t)dir.len + 1);
    memcpy(cdir, dir.data, (size_t)dir.len);
    cdir[dir.len] = '\0';
    DIR *dp = opendir(cdir);
    free(cdir);
    if (dp != NULL) {
        struct dirent *de;
        while ((de = readdir(dp)) != NULL) {
            const char *name = de->d_name;
            if (strcmp(name, ".") == 0 || strcmp(name, "..") == 0) continue;
            int64_t n = (int64_t)strlen(name);
            char *buf = (char *)lin_rt_gc_alloc_bytes((size_t)n + 1);
            memcpy(buf, name, (size_t)n + 1);
            lin_list_ensure(out, out->len + 1);
            ((LinString *)out->data)[out->len++] = lin_str_heap(buf, n);
        }
        closedir(dp);
    }
#endif
    if (out->len > 1) {
        qsort(out->data, (size_t)out->len, sizeof(LinString), lin_cmp_str_ptr);
    }
    lin_rt_gc_inhibit_set(prevInhibit);
    return out;
}

bool lin_os_mkdir_all(LinString dir) {
    if (dir.len <= 0) return false;
    char *buf = (char *)malloc((size_t)dir.len + 1);
    memcpy(buf, dir.data, (size_t)dir.len);
    buf[dir.len] = '\0';
    for (int64_t i = 1; i <= dir.len; i++) {
        if (buf[i] == '/' || buf[i] == '\\' || buf[i] == '\0') {
            char saved = buf[i];
            buf[i] = '\0';
            if (buf[0] != '\0' && !(i == 2 && buf[1] == ':')) {
#ifdef _WIN32
                CreateDirectoryA(buf, NULL);
#else
                mkdir(buf, 0755);
#endif
            }
            buf[i] = saved;
        }
    }
    free(buf);
    return lin_os_is_dir(dir);
}

bool lin_os_remove(LinString path) {
    if (path.len <= 0) return false;
    char *cpath = (char *)malloc((size_t)path.len + 1);
    memcpy(cpath, path.data, (size_t)path.len);
    cpath[path.len] = '\0';
    int rc = remove(cpath);
    free(cpath);
    return rc == 0;
}

int64_t lin_os_now_nanos(void) {
#ifdef _WIN32
    static LARGE_INTEGER freq = {0};
    if (freq.QuadPart == 0) {
        QueryPerformanceFrequency(&freq);
    }
    LARGE_INTEGER cnt;
    QueryPerformanceCounter(&cnt);
    return (int64_t)((double)cnt.QuadPart * 1000000000.0 / (double)freq.QuadPart);
#else
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
#endif
}

void lin_bench_run(const char *name, void (*fn)(void)) {
    fn();
    int64_t iters = 1;
    int64_t elapsed = 0;
    const int64_t target_ns = 100000000LL;
    const int64_t max_iters = 10000000LL;
    for (;;) {
        int64_t start = lin_os_now_nanos();
        for (int64_t i = 0; i < iters; i++) {
            fn();
        }
        elapsed = lin_os_now_nanos() - start;
        if (elapsed >= target_ns || iters >= max_iters) {
            break;
        }
        iters *= 2;
    }
    int64_t ns_per_op = iters > 0 ? (elapsed / iters) : 0;
    printf("BENCH %-32s %10lld ops %10lld ns/op\n", name, (long long)iters, (long long)ns_per_op);
    fflush(stdout);
}

void lin_bench_iter(LinString name, int64_t bytes_per_op, void (*fn)(void *), void *env) {
    void *_env_root = env;
    void **_env_slots[] = { &_env_root };
    LinGcRootFrame _rf_env;
    lin_gc_push_frame(&_rf_env, _env_slots, 1);
    LinGcRootFrame _rf_name;
    lin_gc_push_traced(&_rf_name, &name, lin_gc_trace_str);
    fn(env);
    int64_t iters = 1;
    int64_t elapsed = 0;
    const int64_t target_ns = 100000000LL;
    const int64_t max_iters = 10000000LL;
    for (;;) {
        int64_t start = lin_os_now_nanos();
        for (int64_t i = 0; i < iters; i++) {
            fn(env);
        }
        elapsed = lin_os_now_nanos() - start;
        if (elapsed >= target_ns || iters >= max_iters) {
            break;
        }
        iters *= 2;
    }
    int64_t ns_per_op = iters > 0 ? (elapsed / iters) : 0;
    int nlen = name.len > 32 ? 32 : (int)name.len;
    if (bytes_per_op > 0 && elapsed > 0) {
        double mb_per_s = ((double)bytes_per_op * (double)iters) / ((double)elapsed / 1000.0);
        printf("BENCH %-32.*s %10lld ops %10lld ns/op %8.1f MB/s\n",
            nlen, name.data ? name.data : "", (long long)iters, (long long)ns_per_op, mb_per_s);
    } else {
        printf("BENCH %-32.*s %10lld ops %10lld ns/op\n",
            nlen, name.data ? name.data : "", (long long)iters, (long long)ns_per_op);
    }
    fflush(stdout);
    lin_gc_pop_frame(&_rf_name);
    lin_gc_pop_frame(&_rf_env);
}

int64_t lin_os_run_cmd(LinString cmd) {
    char *ccmd = (char *)malloc((size_t)cmd.len + 1);
    memcpy(ccmd, cmd.data, (size_t)cmd.len);
    ccmd[cmd.len] = '\0';
    int rc = system(ccmd);
    free(ccmd);
    return (int64_t)rc;
}

static void lin_os_ensure_binary_stdio(void) {
#ifdef _WIN32
    static bool initialized = false;
    if (!initialized) {
        _setmode(_fileno(stdin), _O_BINARY);
        _setmode(_fileno(stdout), _O_BINARY);
        initialized = true;
    }
#endif
}

LinString lin_os_read_stdin_line(void) {
    lin_os_ensure_binary_stdio();
    size_t cap = 128;
    size_t len = 0;
    char *tmp = (char *)malloc(cap);
    if (tmp == NULL) return lin_str_lit("", 0);
    int ch;
    while ((ch = fgetc(stdin)) != EOF) {
        if (len + 1 >= cap) {
            cap *= 2;
            char *next = (char *)realloc(tmp, cap);
            if (next == NULL) {
                free(tmp);
                return lin_str_lit("", 0);
            }
            tmp = next;
        }
        tmp[len++] = (char)ch;
        if (ch == '\n') break;
    }
    if (len == 0) {
        free(tmp);
        return lin_str_lit("", 0);
    }
    char *buf = (char *)lin_rt_gc_alloc_bytes(len + 1);
    memcpy(buf, tmp, len);
    buf[len] = '\0';
    free(tmp);
    return lin_str_heap(buf, (int64_t)len);
}

LinString lin_os_read_stdin_bytes(int64_t n) {
    lin_os_ensure_binary_stdio();
    if (n <= 0) return lin_str_lit("", 0);
    char *tmp = (char *)malloc((size_t)n + 1);
    if (tmp == NULL) return lin_str_lit("", 0);
    size_t got = 0;
    while (got < (size_t)n) {
        size_t r = fread(tmp + got, 1, (size_t)n - got, stdin);
        if (r == 0) break;
        got += r;
    }
    if (got == 0) {
        free(tmp);
        return lin_str_lit("", 0);
    }
    char *buf = (char *)lin_rt_gc_alloc_bytes(got + 1);
    memcpy(buf, tmp, got);
    buf[got] = '\0';
    free(tmp);
    return lin_str_heap(buf, (int64_t)got);
}

void lin_os_write_stdout(LinString s) {
    lin_os_ensure_binary_stdio();
    if (s.len > 0 && s.data != NULL) {
        fwrite(s.data, 1, (size_t)s.len, stdout);
    }
    fflush(stdout);
}

LinString lin_os_host_os(void) {
#if defined(_WIN32)
    return lin_str_lit("windows", 7);
#elif defined(__APPLE__)
    return lin_str_lit("macos", 5);
#elif defined(__linux__)
    return lin_str_lit("linux", 5);
#else
    return lin_str_lit("unknown", 7);
#endif
}

LinString lin_os_host_arch(void) {
#if defined(__x86_64__) || defined(_M_X64)
    return lin_str_lit("x86_64", 6);
#elif defined(__aarch64__) || defined(_M_ARM64)
    return lin_str_lit("aarch64", 7);
#else
    return lin_str_lit("unknown", 7);
#endif
}

// --- Platform Mutex / Condvar / Thread Shims ---

typedef struct {
#ifdef _WIN32
    CRITICAL_SECTION cs;
#else
    pthread_mutex_t mu;
#endif
} LinPlatMutex;

void *lin_plat_mutex_create(void) {
    LinPlatMutex *m = (LinPlatMutex *)calloc(1, sizeof(LinPlatMutex));
#ifdef _WIN32
    InitializeCriticalSection(&m->cs);
#else
    pthread_mutex_init(&m->mu, NULL);
#endif
    return m;
}

void lin_plat_mutex_lock(void *m_raw) {
    LinPlatMutex *m = (LinPlatMutex *)m_raw;
#ifdef _WIN32
    EnterCriticalSection(&m->cs);
#else
    pthread_mutex_lock(&m->mu);
#endif
}

void lin_plat_mutex_unlock(void *m_raw) {
    LinPlatMutex *m = (LinPlatMutex *)m_raw;
#ifdef _WIN32
    LeaveCriticalSection(&m->cs);
#else
    pthread_mutex_unlock(&m->mu);
#endif
}

typedef struct {
#ifdef _WIN32
    CRITICAL_SECTION cs;
    CONDITION_VARIABLE not_empty;
    CONDITION_VARIABLE not_full;
#else
    pthread_mutex_t mu;
    pthread_cond_t not_empty;
    pthread_cond_t not_full;
#endif
} LinPlatChanSync;

void *lin_plat_chan_create(void) {
    LinPlatChanSync *s = (LinPlatChanSync *)calloc(1, sizeof(LinPlatChanSync));
#ifdef _WIN32
    InitializeCriticalSection(&s->cs);
    InitializeConditionVariable(&s->not_empty);
    InitializeConditionVariable(&s->not_full);
#else
    pthread_mutex_init(&s->mu, NULL);
    pthread_cond_init(&s->not_empty, NULL);
    pthread_cond_init(&s->not_full, NULL);
#endif
    return s;
}

void lin_plat_chan_lock(void *s_raw) {
    LinPlatChanSync *s = (LinPlatChanSync *)s_raw;
#ifdef _WIN32
    EnterCriticalSection(&s->cs);
#else
    pthread_mutex_lock(&s->mu);
#endif
}

void lin_plat_chan_unlock(void *s_raw) {
    LinPlatChanSync *s = (LinPlatChanSync *)s_raw;
#ifdef _WIN32
    LeaveCriticalSection(&s->cs);
#else
    pthread_mutex_unlock(&s->mu);
#endif
}

void lin_plat_chan_wait_not_empty(void *s_raw) {
    LinPlatChanSync *s = (LinPlatChanSync *)s_raw;
#ifdef _WIN32
    SleepConditionVariableCS(&s->not_empty, &s->cs, INFINITE);
#else
    pthread_cond_wait(&s->not_empty, &s->mu);
#endif
}

void lin_plat_chan_wait_not_full(void *s_raw) {
    LinPlatChanSync *s = (LinPlatChanSync *)s_raw;
#ifdef _WIN32
    SleepConditionVariableCS(&s->not_full, &s->cs, INFINITE);
#else
    pthread_cond_wait(&s->not_full, &s->mu);
#endif
}

void lin_plat_chan_signal_not_empty(void *s_raw) {
    LinPlatChanSync *s = (LinPlatChanSync *)s_raw;
#ifdef _WIN32
    WakeConditionVariable(&s->not_empty);
#else
    pthread_cond_signal(&s->not_empty);
#endif
}

void lin_plat_chan_signal_not_full(void *s_raw) {
    LinPlatChanSync *s = (LinPlatChanSync *)s_raw;
#ifdef _WIN32
    WakeConditionVariable(&s->not_full);
#else
    pthread_cond_signal(&s->not_full);
#endif
}

void lin_plat_chan_broadcast_all(void *s_raw) {
    LinPlatChanSync *s = (LinPlatChanSync *)s_raw;
#ifdef _WIN32
    WakeAllConditionVariable(&s->not_empty);
    WakeAllConditionVariable(&s->not_full);
#else
    pthread_cond_broadcast(&s->not_empty);
    pthread_cond_broadcast(&s->not_full);
#endif
}

#ifdef _WIN32
static DWORD WINAPI lin_plat_thread_entry(LPVOID arg) {
    lin_rt_task_run_and_cleanup(arg);
    return 0;
}

void *lin_plat_thread_spawn(void *task_ptr) {
    return (void *)CreateThread(NULL, 0, lin_plat_thread_entry, task_ptr, 0, NULL);
}

void lin_plat_thread_join(void *handle) {
    if (handle == NULL) return;
    WaitForSingleObject((HANDLE)handle, INFINITE);
    CloseHandle((HANDLE)handle);
}
#else
typedef struct {
    pthread_t thr;
} LinPlatThread;

static void *lin_plat_thread_entry(void *arg) {
    lin_rt_task_run_and_cleanup(arg);
    return NULL;
}

void *lin_plat_thread_spawn(void *task_ptr) {
    LinPlatThread *pt = (LinPlatThread *)calloc(1, sizeof(LinPlatThread));
    if (pt == NULL) return NULL;
    if (pthread_create(&pt->thr, NULL, lin_plat_thread_entry, task_ptr) != 0) {
        free(pt);
        return NULL;
    }
    return pt;
}

void lin_plat_thread_join(void *handle) {
    if (handle == NULL) return;
    LinPlatThread *pt = (LinPlatThread *)handle;
    pthread_join(pt->thr, NULL);
    free(pt);
}
#endif
