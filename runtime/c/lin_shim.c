#include "lin_runtime.h"

#include <setjmp.h>
#include <stdlib.h>
#include <string.h>

// Helpers exported by Pure Lin runtime (runtime/*.lin -> runtime/c/lin_core.c).
extern size_t lin_rt_defer_used(void);
extern void lin_rt_defer_restore(size_t top_off, size_t used);
extern int lin_rt_gc_inhibit_get(void);
extern void lin_rt_gc_inhibit_set(int v);
extern void *lin_rt_gc_alloc_bytes(size_t sz);

static inline LinString lin_str_heap(char *data, int64_t len) {
    LinString s;
    s.data = data;
    s.len = len;
    s.heap = 1;
    return s;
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

#ifdef _WIN32
#include <windows.h>
#else
#include <sched.h>
#include <time.h>
#endif

void lin_sched_yield(void) {
#ifdef _WIN32
    SwitchToThread();
#else
    sched_yield();
#endif
}

void lin_sched_sleep_ns(int64_t ns) {
    if (ns <= 0) {
        lin_sched_yield();
        return;
    }
#ifdef _WIN32
    DWORD ms = (DWORD)((ns + 999999) / 1000000);
    if (ms < 1) ms = 1;
    Sleep(ms);
#else
    struct timespec ts;
    ts.tv_sec = (time_t)(ns / 1000000000LL);
    ts.tv_nsec = (long)(ns % 1000000000LL);
    nanosleep(&ts, NULL);
#endif
}

void lin_sched_enter_blocking(void) {}
void lin_sched_exit_blocking(void) {}
