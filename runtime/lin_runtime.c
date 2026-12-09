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

typedef struct LinGcHeader {
    struct LinGcHeader *next;
    const LinTypeDesc *desc;
    uint8_t marked;
} LinGcHeader;

_Thread_local LinGcRootFrame *lin_gc_top_frame = NULL;
static _Thread_local int lin_gc_inhibit = 0;

typedef struct LinDeferEntry {
    LinDeferFn fn;
    LinTraceFn trace;
    size_t prev_top_off;
    size_t prev_used;
    size_t env_size;
    size_t _pad;
} LinDeferEntry;

static _Thread_local uint8_t lin_defer_inline[4096];
static _Thread_local uint8_t *lin_defer_buf = NULL;
static _Thread_local size_t lin_defer_cap = 0;
static _Thread_local size_t lin_defer_used = 0;
static _Thread_local size_t lin_defer_top_off = 0;

size_t lin_defer_mark(void) {
    return lin_defer_top_off;
}

void lin_defer_push(LinDeferFn fn, LinTraceFn trace, const void *env, size_t env_size) {
    if (lin_defer_buf == NULL) {
        lin_defer_buf = lin_defer_inline;
        lin_defer_cap = sizeof(lin_defer_inline);
        lin_defer_used = 16;
        lin_defer_top_off = 0;
    } else if (lin_defer_used < 16) {
        lin_defer_used = 16;
    }
    size_t aligned_env = (env_size + 15) & ~(size_t)15;
    size_t stride = sizeof(LinDeferEntry) + aligned_env;
    if (lin_defer_used + stride > lin_defer_cap) {
        size_t ncap = lin_defer_cap * 2;
        while (ncap < lin_defer_used + stride) ncap *= 2;
        if (lin_defer_buf == lin_defer_inline) {
            uint8_t *nbuf = (uint8_t *)malloc(ncap);
            if (nbuf == NULL) {
                fprintf(stderr, "lin runtime: out of defer stack memory\n");
                abort();
            }
            memcpy(nbuf, lin_defer_inline, lin_defer_used);
            lin_defer_buf = nbuf;
        } else {
            uint8_t *nbuf = (uint8_t *)realloc(lin_defer_buf, ncap);
            if (nbuf == NULL) {
                fprintf(stderr, "lin runtime: out of defer stack memory\n");
                abort();
            }
            lin_defer_buf = nbuf;
        }
        lin_defer_cap = ncap;
    }
    size_t off = lin_defer_used;
    LinDeferEntry *e = (LinDeferEntry *)(lin_defer_buf + off);
    e->fn = fn;
    e->trace = trace;
    e->prev_top_off = lin_defer_top_off;
    e->prev_used = off;
    e->env_size = env_size;
    e->_pad = 0;
    if (env != NULL && env_size > 0) {
        memcpy((uint8_t *)(e + 1), env, env_size);
    }
    lin_defer_top_off = off;
    lin_defer_used = off + stride;
}

void lin_defer_run_until(size_t mark) {
    while (lin_defer_top_off != mark && lin_defer_top_off != 0) {
        size_t off = lin_defer_top_off;
        LinDeferEntry *cur = (LinDeferEntry *)(lin_defer_buf + off);
        LinDeferFn fn = cur->fn;
        size_t prev_top = cur->prev_top_off;
        size_t prev_used = cur->prev_used;
        void *env_ptr = cur->env_size > 0 ? (void *)(cur + 1) : NULL;
        lin_defer_top_off = prev_top;
        if (fn != NULL) {
            fn(env_ptr);
        }
        if (lin_defer_top_off == prev_top) {
            lin_defer_used = prev_used;
        }
    }
}

typedef struct LinRecoverFrame {
    struct LinRecoverFrame *prev;
    jmp_buf jmp;
    LinGcRootFrame *saved_gc_top;
    size_t saved_defer_top;
    size_t saved_defer_used;
    int saved_gc_inhibit;
    char msg_buf[512];
    size_t msg_len;
} LinRecoverFrame;

static _Thread_local LinRecoverFrame *lin_recover_top = NULL;

static LinGcHeader *lin_gc_head = NULL;
static size_t lin_gc_live_bytes = 0;
static size_t lin_gc_live_count = 0;
static size_t lin_gc_threshold = 512 * 1024;
static int lin_active_threads = 0;

#ifdef _WIN32
static SRWLOCK lin_gc_mu = SRWLOCK_INIT;
static inline void lin_gc_lock(void) { AcquireSRWLockExclusive(&lin_gc_mu); }
static inline void lin_gc_unlock(void) { ReleaseSRWLockExclusive(&lin_gc_mu); }
#else
static pthread_mutex_t lin_gc_mu = PTHREAD_MUTEX_INITIALIZER;
static inline void lin_gc_lock(void) { pthread_mutex_lock(&lin_gc_mu); }
static inline void lin_gc_unlock(void) { pthread_mutex_unlock(&lin_gc_mu); }
#endif

static const LinTypeDesc lin_raw_bytes_desc = {
    "Bytes",
    0,
    0,
    NULL,
    NULL,
};

static const size_t lin_sb_ptrs[] = { offsetof(LinStringBuilder, data) };
static const LinTypeDesc lin_sb_desc = { "StringBuilder", sizeof(LinStringBuilder), 1, lin_sb_ptrs, NULL };
static const size_t lin_list_ptrs[] = { offsetof(LinList, data) };
static const LinTypeDesc lin_list_desc = { "List", sizeof(LinList), 1, lin_list_ptrs, NULL };

struct LinMap {
    uint8_t *states; // 0 = empty, 1 = occupied, 2 = tombstone
    uint8_t *keys;
    uint8_t *vals;
    int64_t len;
    int64_t cap;
    size_t key_size;
    size_t val_size;
    LinHashFn hash;
    LinEqFn eq;
    LinElemKind key_kind;
    LinElemKind val_kind;
    const LinTypeDesc *val_desc;
};

static const size_t lin_map_ptrs[] = {
    offsetof(LinMap, states),
    offsetof(LinMap, keys),
    offsetof(LinMap, vals),
};
static const LinTypeDesc lin_map_desc = { "Map", sizeof(LinMap), 3, lin_map_ptrs, NULL };

struct LinChannel {
    uint8_t *buf;
    int64_t cap;
    int64_t head;
    int64_t count;
    size_t elem_size;
    LinElemKind elem_kind;
    const LinTypeDesc *elem_desc;
    bool closed;
#ifdef _WIN32
    CRITICAL_SECTION cs;
    CONDITION_VARIABLE not_empty;
    CONDITION_VARIABLE not_full;
#else
    pthread_mutex_t mu;
    pthread_cond_t not_empty;
    pthread_cond_t not_full;
#endif
};

static const size_t lin_chan_ptrs[] = { offsetof(LinChannel, buf) };
static const LinTypeDesc lin_chan_desc = { "Channel", sizeof(LinChannel), 1, lin_chan_ptrs, NULL };

struct LinMutex {
    void *val;
    size_t val_size;
    LinElemKind val_kind;
    const LinTypeDesc *val_desc;
#ifdef _WIN32
    CRITICAL_SECTION cs;
#else
    pthread_mutex_t mu;
#endif
};

static const size_t lin_mutex_ptrs[] = { offsetof(LinMutex, val) };
static const LinTypeDesc lin_mutex_desc = { "Mutex", sizeof(LinMutex), 1, lin_mutex_ptrs, NULL };

static void lin_gc_mark_ptr(void *payload);

void lin_gc_mark(void *payload) {
    lin_gc_mark_ptr(payload);
}

void lin_gc_mark_str(LinString s) {
    if (s.heap && s.data != NULL) {
        lin_gc_mark_ptr((void *)s.data);
    }
}

void lin_gc_trace_str(void *raw) {
    lin_gc_mark_str(*(LinString *)raw);
}

static void lin_gc_mark_elem(const uint8_t *elem, LinElemKind kind, const LinTypeDesc *desc) {
    if (kind == LIN_ELEM_PTR) {
        void *child = NULL;
        memcpy(&child, elem, sizeof(void *));
        lin_gc_mark_ptr(child);
    } else if (kind == LIN_ELEM_STR) {
        LinString s;
        memcpy(&s, elem, sizeof(LinString));
        lin_gc_mark_str(s);
    } else if (kind == LIN_ELEM_STRUCT && desc != NULL) {
        if (desc->trace != NULL) {
            desc->trace((void *)elem);
            return;
        }
        for (size_t i = 0; i < desc->ptr_count; i++) {
            void *child = NULL;
            memcpy(&child, elem + desc->ptr_offsets[i], sizeof(void *));
            lin_gc_mark_ptr(child);
        }
    }
}

static void lin_gc_mark_ptr(void *payload) {
    if (payload == NULL) {
        return;
    }
    LinGcHeader *hdr = ((LinGcHeader *)payload) - 1;
    if (hdr->marked) {
        return;
    }
    hdr->marked = 1;
    if (hdr->desc == NULL) {
        return;
    }
    if (hdr->desc->trace != NULL) {
        hdr->desc->trace(payload);
    }
    uint8_t *base = (uint8_t *)payload;
    for (size_t i = 0; i < hdr->desc->ptr_count; i++) {
        void *child = NULL;
        memcpy(&child, base + hdr->desc->ptr_offsets[i], sizeof(void *));
        lin_gc_mark_ptr(child);
    }
    // Trace heap elements stored inside List[T] and Map[K, V].
    if (hdr->desc == &lin_list_desc) {
        LinList *l = (LinList *)payload;
        if (l->data != NULL && l->elem_kind != LIN_ELEM_RAW) {
            uint8_t *arr = (uint8_t *)l->data;
            for (int64_t i = 0; i < l->len; i++) {
                lin_gc_mark_elem(arr + l->elem_size * (size_t)i, l->elem_kind, l->elem_desc);
            }
        }
    } else if (hdr->desc == &lin_map_desc) {
        LinMap *m = (LinMap *)payload;
        if (m->states != NULL && (m->key_kind != LIN_ELEM_RAW || m->val_kind != LIN_ELEM_RAW)) {
            for (int64_t i = 0; i < m->cap; i++) {
                if (m->states[i] == 1) {
                    if (m->keys != NULL && m->key_kind != LIN_ELEM_RAW) {
                        lin_gc_mark_elem(m->keys + m->key_size * (size_t)i, m->key_kind, NULL);
                    }
                    if (m->vals != NULL && m->val_kind != LIN_ELEM_RAW) {
                        lin_gc_mark_elem(m->vals + m->val_size * (size_t)i, m->val_kind, m->val_desc);
                    }
                }
            }
        }
    } else if (hdr->desc == &lin_chan_desc) {
        LinChannel *ch = (LinChannel *)payload;
        if (ch->buf != NULL && ch->elem_kind != LIN_ELEM_RAW) {
            for (int64_t i = 0; i < ch->count; i++) {
                int64_t idx = (ch->head + i) % ch->cap;
                lin_gc_mark_elem(ch->buf + ch->elem_size * (size_t)idx, ch->elem_kind, ch->elem_desc);
            }
        }
    } else if (hdr->desc == &lin_mutex_desc) {
        LinMutex *m = (LinMutex *)payload;
        if (m->val != NULL && m->val_kind != LIN_ELEM_RAW) {
            lin_gc_mark_elem((const uint8_t *)m->val, m->val_kind, m->val_desc);
        }
    }
}

static void lin_gc_collect_locked(void) {
    // Mark from shadow stack frames.
    for (LinGcRootFrame *f = lin_gc_top_frame; f != NULL; f = f->prev) {
        if (f->traced_fn != NULL && f->traced_addr != NULL) {
            f->traced_fn(f->traced_addr);
        }
        for (size_t i = 0; i < f->count; i++) {
            if (f->slots[i] != NULL) {
                lin_gc_mark_ptr(*f->slots[i]);
            }
        }
    }
    // Mark captured values inside active defer stack entries.
    if (lin_defer_buf != NULL) {
        size_t off = lin_defer_top_off;
        while (off != 0) {
            LinDeferEntry *de = (LinDeferEntry *)(lin_defer_buf + off);
            if (de->trace != NULL && de->env_size > 0) {
                de->trace((void *)(de + 1));
            }
            off = de->prev_top_off;
        }
    }

    // Sweep unmarked objects.
    LinGcHeader **cursor = &lin_gc_head;
    size_t kept_bytes = 0;
    size_t kept_count = 0;
    while (*cursor != NULL) {
        LinGcHeader *hdr = *cursor;
        if (!hdr->marked) {
            *cursor = hdr->next;
            free(hdr);
        } else {
            hdr->marked = 0;
            kept_bytes += hdr->desc ? hdr->desc->size : 0;
            kept_count++;
            cursor = &hdr->next;
        }
    }
    lin_gc_live_bytes = kept_bytes;
    lin_gc_live_count = kept_count;
    size_t next_threshold = kept_bytes * 2;
    if (next_threshold < 512 * 1024) {
        next_threshold = 512 * 1024;
    }
    lin_gc_threshold = next_threshold;
}

void lin_gc_collect(void) {
    lin_gc_lock();
    if (lin_active_threads == 0) {
        lin_gc_collect_locked();
    }
    lin_gc_unlock();
}

static void *lin_gc_alloc_raw(const LinTypeDesc *desc, size_t payload_size) {
    lin_gc_lock();
    if (lin_gc_inhibit == 0 && lin_active_threads == 0 && lin_gc_live_bytes + payload_size >= lin_gc_threshold) {
        lin_gc_collect_locked();
    }
    size_t total = sizeof(LinGcHeader) + payload_size;
    LinGcHeader *hdr = (LinGcHeader *)calloc(1, total);
    if (hdr == NULL) {
        lin_gc_unlock();
        fprintf(stderr, "lin runtime: out of memory\n");
        abort();
    }
    hdr->next = lin_gc_head;
    hdr->desc = desc;
    hdr->marked = 0;
    lin_gc_head = hdr;
    lin_gc_live_bytes += payload_size;
    lin_gc_live_count++;
    lin_gc_unlock();
    return (void *)(hdr + 1);
}

void *lin_gc_alloc(const LinTypeDesc *desc) {
    size_t sz = desc != NULL ? desc->size : 0;
    if (sz == 0) {
        sz = 1;
    }
    return lin_gc_alloc_raw(desc, sz);
}

void lin_gc_shutdown(void) {
    LinGcHeader *cur = lin_gc_head;
    while (cur != NULL) {
        LinGcHeader *next = cur->next;
        free(cur);
        cur = next;
    }
    lin_gc_head = NULL;
    lin_gc_live_bytes = 0;
    lin_gc_live_count = 0;
    if (lin_defer_buf != NULL && lin_defer_buf != lin_defer_inline) {
        free(lin_defer_buf);
    }
    lin_defer_buf = NULL;
    lin_defer_cap = 0;
    lin_defer_used = 0;
    lin_defer_top_off = 0;
}

size_t lin_gc_live_objects(void) {
    return lin_gc_live_count;
}

static LinString lin_str_heap(char *data, int64_t len) {
    LinString s;
    s.data = data;
    s.len = len;
    s.heap = 1;
    return s;
}

LinString lin_str_concat(LinString a, LinString b) {
    lin_gc_inhibit++;
    int64_t total = a.len + b.len;
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)total + 1);
    if (a.len > 0) {
        memcpy(buf, a.data, (size_t)a.len);
    }
    if (b.len > 0) {
        memcpy(buf + a.len, b.data, (size_t)b.len);
    }
    buf[total] = '\0';
    lin_gc_inhibit--;
    return lin_str_heap(buf, total);
}

int64_t lin_str_byte_at(LinString s, int64_t idx) {
    if (idx < 0 || idx >= s.len) {
        char buf[128];
        int len = snprintf(buf, sizeof(buf), "string index %lld out of bounds (len %lld)", (long long)idx, (long long)s.len);
        lin_panic(lin_str_lit(buf, len));
    }
    return (int64_t)(unsigned char)s.data[idx];
}

LinString lin_str_slice(LinString s, int64_t start, int64_t end) {
    if (start < 0) start = 0;
    if (end > s.len) end = s.len;
    if (start > end) start = end;
    int64_t n = end - start;
    if (n == 0) {
        return lin_str_lit("", 0);
    }
    if (!s.heap) {
        return lin_str_lit(s.data + start, n);
    }
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)n + 1);
    memcpy(buf, s.data + start, (size_t)n);
    buf[n] = '\0';
    return lin_str_heap(buf, n);
}

bool lin_str_contains(LinString s, LinString sub) {
    if (sub.len == 0) return true;
    if (sub.len > s.len) return false;
    for (int64_t i = 0; i <= s.len - sub.len; i++) {
        if (memcmp(s.data + i, sub.data, (size_t)sub.len) == 0) {
            return true;
        }
    }
    return false;
}

LinString lin_i64_to_str(int64_t n) {
    char tmp[32];
    int len = snprintf(tmp, sizeof(tmp), "%lld", (long long)n);
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)len + 1);
    memcpy(buf, tmp, (size_t)len + 1);
    return lin_str_heap(buf, (int64_t)len);
}

LinStringBuilder *lin_sb_new(void) {
    lin_gc_inhibit++;
    LinStringBuilder *sb = (LinStringBuilder *)lin_gc_alloc(&lin_sb_desc);
    sb->cap = 32;
    sb->len = 0;
    sb->data = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)sb->cap);
    lin_gc_inhibit--;
    return sb;
}

static void lin_sb_grow(LinStringBuilder *sb, int64_t extra) {
    if (sb->len + extra + 1 <= sb->cap) {
        return;
    }
    lin_gc_inhibit++;
    int64_t ncap = sb->cap * 2;
    while (ncap < sb->len + extra + 1) {
        ncap *= 2;
    }
    char *nbuf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)ncap);
    if (sb->len > 0) {
        memcpy(nbuf, sb->data, (size_t)sb->len);
    }
    sb->data = nbuf;
    sb->cap = ncap;
    lin_gc_inhibit--;
}

void lin_sb_append(LinStringBuilder *sb, LinString s) {
    if (s.len <= 0) return;
    lin_sb_grow(sb, s.len);
    memcpy(sb->data + sb->len, s.data, (size_t)s.len);
    sb->len += s.len;
}

void lin_sb_append_i64(LinStringBuilder *sb, int64_t n) {
    char tmp[32];
    int len = snprintf(tmp, sizeof(tmp), "%lld", (long long)n);
    lin_sb_grow(sb, len);
    memcpy(sb->data + sb->len, tmp, (size_t)len);
    sb->len += len;
}

void lin_sb_append_u64(LinStringBuilder *sb, uint64_t n) {
    char tmp[32];
    int len = snprintf(tmp, sizeof(tmp), "%llu", (unsigned long long)n);
    lin_sb_grow(sb, len);
    memcpy(sb->data + sb->len, tmp, (size_t)len);
    sb->len += len;
}

void lin_sb_append_f64(LinStringBuilder *sb, double v) {
    char tmp[64];
    int len = snprintf(tmp, sizeof(tmp), "%.15g", v);
    lin_sb_grow(sb, len);
    memcpy(sb->data + sb->len, tmp, (size_t)len);
    sb->len += len;
}

void lin_sb_append_bool(LinStringBuilder *sb, bool b) {
    if (b) {
        lin_sb_grow(sb, 4);
        memcpy(sb->data + sb->len, "true", 4);
        sb->len += 4;
    } else {
        lin_sb_grow(sb, 5);
        memcpy(sb->data + sb->len, "false", 5);
        sb->len += 5;
    }
}

void lin_sb_append_char(LinStringBuilder *sb, uint32_t c) {
    char ch = (char)c;
    lin_sb_grow(sb, 1);
    sb->data[sb->len++] = ch;
}

void lin_sb_append_rune(LinStringBuilder *sb, uint32_t cp) {
    char buf[4];
    int len = 0;
    if (cp <= 0x7Fu) {
        buf[0] = (char)cp;
        len = 1;
    } else if (cp <= 0x7FFu) {
        buf[0] = (char)(0xC0u | (cp >> 6));
        buf[1] = (char)(0x80u | (cp & 0x3Fu));
        len = 2;
    } else if (cp <= 0xFFFFu) {
        buf[0] = (char)(0xE0u | (cp >> 12));
        buf[1] = (char)(0x80u | ((cp >> 6) & 0x3Fu));
        buf[2] = (char)(0x80u | (cp & 0x3Fu));
        len = 3;
    } else if (cp <= 0x10FFFFu) {
        buf[0] = (char)(0xF0u | (cp >> 18));
        buf[1] = (char)(0x80u | ((cp >> 12) & 0x3Fu));
        buf[2] = (char)(0x80u | ((cp >> 6) & 0x3Fu));
        buf[3] = (char)(0x80u | (cp & 0x3Fu));
        len = 4;
    } else {
        buf[0] = '?';
        len = 1;
    }
    lin_sb_grow(sb, len);
    memcpy(sb->data + sb->len, buf, (size_t)len);
    sb->len += len;
}

int64_t lin_sb_len(LinStringBuilder *sb) {
    return sb->len;
}

LinString lin_sb_build(LinStringBuilder *sb) {
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)sb->len + 1);
    if (sb->len > 0) {
        memcpy(buf, sb->data, (size_t)sb->len);
    }
    buf[sb->len] = '\0';
    return lin_str_heap(buf, sb->len);
}

LinList *lin_list_new_traced(size_t elem_size, int64_t init_cap, LinElemKind kind, const LinTypeDesc *elem_desc) {
    lin_gc_inhibit++;
    LinList *l = (LinList *)lin_gc_alloc(&lin_list_desc);
    l->elem_size = elem_size > 0 ? elem_size : 1;
    l->len = 0;
    l->cap = init_cap > 0 ? init_cap : 4;
    l->elem_kind = kind;
    l->elem_desc = elem_desc;
    l->data = lin_gc_alloc_raw(&lin_raw_bytes_desc, l->elem_size * (size_t)l->cap);
    lin_gc_inhibit--;
    return l;
}

LinList *lin_list_new(size_t elem_size, int64_t init_cap) {
    return lin_list_new_traced(elem_size, init_cap, LIN_ELEM_RAW, NULL);
}

void lin_list_ensure(LinList *l, int64_t need) {
    if (need <= l->cap) {
        return;
    }
    lin_gc_inhibit++;
    int64_t ncap = l->cap > 0 ? l->cap * 2 : 4;
    while (ncap < need) {
        ncap *= 2;
    }
    void *ndata = lin_gc_alloc_raw(&lin_raw_bytes_desc, l->elem_size * (size_t)ncap);
    if (l->len > 0 && l->data != NULL) {
        memcpy(ndata, l->data, l->elem_size * (size_t)l->len);
    }
    l->data = ndata;
    l->cap = ncap;
    lin_gc_inhibit--;
}

void lin_list_check_bounds(int64_t idx, int64_t len) {
    if (idx < 0 || idx >= len) {
        char buf[128];
        int n = snprintf(buf, sizeof(buf), "index %lld out of bounds (len %lld)", (long long)idx, (long long)len);
        lin_panic(lin_str_lit(buf, n));
    }
}

LinSlice lin_list_slice(LinList *l, int64_t start, int64_t end) {
    if (start < 0) start = 0;
    if (end > l->len) end = l->len;
    if (start > end) start = end;
    LinSlice s;
    s.data = (uint8_t *)l->data + l->elem_size * (size_t)start;
    s.len = end - start;
    return s;
}

LinSlice lin_slice_sub(LinSlice s, int64_t start, int64_t end, size_t elem_size) {
    if (start < 0) start = 0;
    if (end > s.len) end = s.len;
    if (start > end) start = end;
    LinSlice out;
    out.data = (uint8_t *)s.data + elem_size * (size_t)start;
    out.len = end - start;
    return out;
}

void lin_print_i64(int64_t v, bool nl) {
    printf(nl ? "%lld\n" : "%lld", (long long)v);
}

void lin_print_u64(uint64_t v, bool nl) {
    printf(nl ? "%llu\n" : "%llu", (unsigned long long)v);
}

void lin_print_f64(double v, bool nl) {
    printf(nl ? "%g\n" : "%g", v);
}

void lin_print_bool(bool v, bool nl) {
    printf(nl ? "%s\n" : "%s", v ? "true" : "false");
}

void lin_print_char(uint32_t v, bool nl) {
    if (v < 0x80) {
        printf(nl ? "%c\n" : "%c", (char)v);
    } else {
        printf(nl ? "\\u{%X}\n" : "\\u{%X}", (unsigned)v);
    }
}

void lin_print_str(LinString s, bool nl) {
    if (s.len > 0 && s.data != NULL) {
        fwrite(s.data, 1, (size_t)s.len, stdout);
    }
    if (nl) {
        fputc('\n', stdout);
    }
}

#define LIN_TEST_MAX_DEPTH 16

typedef struct LinTestFrame {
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
static int64_t lin_test_tmp_seq = 0;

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
        if (lin_defer_buf != NULL) lin_defer_used = f->saved_defer_used >= 16 ? f->saved_defer_used : 16;
        lin_recover_top = f->saved_recover_top;
        lin_gc_top_frame = f->saved_top;
        lin_gc_inhibit = 0;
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
        if (lin_defer_buf != NULL) lin_defer_used = f->saved_defer_used >= 16 ? f->saved_defer_used : 16;
        lin_recover_top = f->saved_recover_top;
        lin_gc_top_frame = f->saved_top;
        lin_gc_inhibit = 0;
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

LinString lin_test_temp_dir(LinString test_name) {
    (void)test_name;
    lin_test_tmp_seq++;
    char buf[128];
    int len = snprintf(buf, sizeof(buf), ".lin/tmp/t_%lld", (long long)lin_test_tmp_seq);
    char *heap = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)len + 1);
    memcpy(heap, buf, (size_t)len + 1);
    LinString dir = lin_str_heap(heap, (int64_t)len);
    lin_os_mkdir_all(dir);
    return dir;
}

static void lin_test_fail_cstr(const char *msg) {
    lin_test_fail(lin_str_lit(msg, (int64_t)strlen(msg)));
}

void lin_assert(bool cond, LinString msg) {
    if (!cond) {
        lin_test_fail(msg);
    }
}

void lin_assert_eq_i64(int64_t actual, int64_t expected) {
    if (actual != expected) {
        char buf[128];
        snprintf(buf, sizeof(buf), "AssertEq failed: actual=%lld, expected=%lld", (long long)actual, (long long)expected);
        lin_test_fail_cstr(buf);
    }
}

void lin_assert_eq_f64(double actual, double expected) {
    if (actual != expected) {
        char buf[128];
        snprintf(buf, sizeof(buf), "AssertEq failed: actual=%g, expected=%g", actual, expected);
        lin_test_fail_cstr(buf);
    }
}

void lin_assert_eq_bool(bool actual, bool expected) {
    if (actual != expected) {
        char buf[128];
        snprintf(buf, sizeof(buf), "AssertEq failed: actual=%s, expected=%s", actual ? "true" : "false", expected ? "true" : "false");
        lin_test_fail_cstr(buf);
    }
}

void lin_assert_eq_str(LinString actual, LinString expected) {
    if (!lin_str_eq(actual, expected)) {
        char buf[512];
        int alen = actual.len > 180 ? 180 : (int)actual.len;
        int elen = expected.len > 180 ? 180 : (int)expected.len;
        snprintf(buf, sizeof(buf), "AssertEq failed: actual=\"%.*s\", expected=\"%.*s\"",
            alen, actual.data ? actual.data : "",
            elen, expected.data ? expected.data : "");
        lin_test_fail_cstr(buf);
    }
}

void lin_assert_ne_i64(int64_t actual, int64_t expected) {
    if (actual == expected) {
        char buf[128];
        snprintf(buf, sizeof(buf), "AssertNe failed: both equal %lld", (long long)actual);
        lin_test_fail_cstr(buf);
    }
}

void lin_assert_ne_f64(double actual, double expected) {
    if (actual == expected) {
        char buf[128];
        snprintf(buf, sizeof(buf), "AssertNe failed: both equal %g", actual);
        lin_test_fail_cstr(buf);
    }
}

void lin_assert_ne_bool(bool actual, bool expected) {
    if (actual == expected) {
        char buf[128];
        snprintf(buf, sizeof(buf), "AssertNe failed: both equal %s", actual ? "true" : "false");
        lin_test_fail_cstr(buf);
    }
}

void lin_assert_ne_str(LinString actual, LinString expected) {
    if (lin_str_eq(actual, expected)) {
        char buf[512];
        int alen = actual.len > 200 ? 200 : (int)actual.len;
        snprintf(buf, sizeof(buf), "AssertNe failed: both equal \"%.*s\"",
            alen, actual.data ? actual.data : "");
        lin_test_fail_cstr(buf);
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
    f->saved_defer_top = lin_defer_top_off;
    f->saved_defer_used = lin_defer_used;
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
    f->saved_defer_top = lin_defer_top_off;
    f->saved_defer_used = lin_defer_used;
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
    f->saved_defer_top = lin_defer_top_off;
    f->saved_defer_used = lin_defer_used;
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

// --- Map / Set ---

uint64_t lin_hash_i64(const void *key) {
    uint64_t x = 0;
    memcpy(&x, key, sizeof(int64_t));
    x ^= x >> 33;
    x *= 0xff51afd7ed558ccdULL;
    x ^= x >> 33;
    return x;
}

bool lin_eq_i64_ptr(const void *a, const void *b) {
    int64_t x = 0, y = 0;
    memcpy(&x, a, sizeof(int64_t));
    memcpy(&y, b, sizeof(int64_t));
    return x == y;
}

uint64_t lin_hash_str(const void *key) {
    LinString s;
    memcpy(&s, key, sizeof(LinString));
    uint64_t h = 14695981039346656037ULL;
    for (int64_t i = 0; i < s.len; i++) {
        h ^= (uint8_t)s.data[i];
        h *= 1099511628211ULL;
    }
    return h;
}

bool lin_eq_str_ptr(const void *a, const void *b) {
    LinString x, y;
    memcpy(&x, a, sizeof(LinString));
    memcpy(&y, b, sizeof(LinString));
    return lin_str_eq(x, y);
}

static void lin_map_alloc_buckets(LinMap *m, int64_t cap) {
    m->cap = cap;
    m->states = (uint8_t *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)cap);
    m->keys = (uint8_t *)lin_gc_alloc_raw(&lin_raw_bytes_desc, m->key_size * (size_t)cap);
    if (m->val_size > 0) {
        m->vals = (uint8_t *)lin_gc_alloc_raw(&lin_raw_bytes_desc, m->val_size * (size_t)cap);
    } else {
        m->vals = NULL;
    }
}

LinMap *lin_map_new_traced(size_t key_size, size_t val_size, LinHashFn hash, LinEqFn eq, LinElemKind key_kind, LinElemKind val_kind, const LinTypeDesc *val_desc) {
    lin_gc_inhibit++;
    LinMap *m = (LinMap *)lin_gc_alloc(&lin_map_desc);
    m->key_size = key_size > 0 ? key_size : 1;
    m->val_size = val_size;
    m->hash = hash;
    m->eq = eq;
    m->key_kind = key_kind;
    m->val_kind = val_kind;
    m->val_desc = val_desc;
    m->len = 0;
    lin_map_alloc_buckets(m, 16);
    lin_gc_inhibit--;
    return m;
}

LinMap *lin_map_new(size_t key_size, size_t val_size, LinHashFn hash, LinEqFn eq) {
    return lin_map_new_traced(key_size, val_size, hash, eq, LIN_ELEM_RAW, LIN_ELEM_RAW, NULL);
}

static void lin_map_rehash(LinMap *m, int64_t new_cap) {
    lin_gc_inhibit++;
    uint8_t *old_states = m->states;
    uint8_t *old_keys = m->keys;
    uint8_t *old_vals = m->vals;
    int64_t old_cap = m->cap;

    lin_map_alloc_buckets(m, new_cap);
    m->len = 0;
    for (int64_t i = 0; i < old_cap; i++) {
        if (old_states[i] == 1) {
            const void *k = old_keys + m->key_size * (size_t)i;
            const void *v = m->val_size > 0 ? (old_vals + m->val_size * (size_t)i) : NULL;
            lin_map_set(m, k, v);
        }
    }
    lin_gc_inhibit--;
}

void lin_map_set(LinMap *m, const void *key, const void *val) {
    if ((m->len + 1) * 10 >= m->cap * 7) {
        lin_map_rehash(m, m->cap * 2);
    }
    uint64_t mask = (uint64_t)(m->cap - 1);
    uint64_t idx = m->hash(key) & mask;
    int64_t first_tomb = -1;
    for (int64_t step = 0; step < m->cap; step++) {
        uint64_t slot = (idx + (uint64_t)step) & mask;
        if (m->states[slot] == 0) {
            uint64_t dst = first_tomb >= 0 ? (uint64_t)first_tomb : slot;
            m->states[dst] = 1;
            memcpy(m->keys + m->key_size * (size_t)dst, key, m->key_size);
            if (m->val_size > 0 && val != NULL) {
                memcpy(m->vals + m->val_size * (size_t)dst, val, m->val_size);
            }
            m->len++;
            return;
        }
        if (m->states[slot] == 2) {
            if (first_tomb < 0) first_tomb = (int64_t)slot;
            continue;
        }
        if (m->eq(m->keys + m->key_size * (size_t)slot, key)) {
            if (m->val_size > 0 && val != NULL) {
                memcpy(m->vals + m->val_size * (size_t)slot, val, m->val_size);
            }
            return;
        }
    }
}

static int64_t lin_map_find(LinMap *m, const void *key) {
    uint64_t mask = (uint64_t)(m->cap - 1);
    uint64_t idx = m->hash(key) & mask;
    for (int64_t step = 0; step < m->cap; step++) {
        uint64_t slot = (idx + (uint64_t)step) & mask;
        if (m->states[slot] == 0) return -1;
        if (m->states[slot] == 1 && m->eq(m->keys + m->key_size * (size_t)slot, key)) {
            return (int64_t)slot;
        }
    }
    return -1;
}

bool lin_map_get(LinMap *m, const void *key, void *out_val) {
    int64_t slot = lin_map_find(m, key);
    if (slot < 0) return false;
    if (m->val_size > 0 && out_val != NULL) {
        memcpy(out_val, m->vals + m->val_size * (size_t)slot, m->val_size);
    }
    return true;
}

bool lin_map_has(LinMap *m, const void *key) {
    return lin_map_find(m, key) >= 0;
}

bool lin_map_delete(LinMap *m, const void *key) {
    int64_t slot = lin_map_find(m, key);
    if (slot < 0) return false;
    m->states[slot] = 2;
    m->len--;
    return true;
}

int64_t lin_map_len(LinMap *m) {
    return m->len;
}

// --- OS / File I/O ---

static int lin_saved_argc = 0;
static char **lin_saved_argv = NULL;

void lin_set_args(int argc, char **argv) {
    lin_saved_argc = argc;
    lin_saved_argv = argv;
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
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)n + 1);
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
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)sz + 1);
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
    lin_gc_inhibit++;
    LinList *out = lin_list_new_traced(sizeof(LinString), 8, LIN_ELEM_STR, NULL);
    if (dir.len <= 0) {
        lin_gc_inhibit--;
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
            char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)n + 1);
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
            char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)n + 1);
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
    lin_gc_inhibit--;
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
    // Warmup
    fn();
    int64_t iters = 1;
    int64_t elapsed = 0;
    const int64_t target_ns = 100000000LL; // 100ms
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
    // Warmup
    fn(env);
    int64_t iters = 1;
    int64_t elapsed = 0;
    const int64_t target_ns = 100000000LL; // 100ms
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

static volatile const void *lin_bench_sink = NULL;

void lin_bench_keep(const void *p) {
    lin_bench_sink = p;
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
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, len + 1);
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
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, got + 1);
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

void *lin_raw_alloc(int64_t bytes) {
    if (bytes <= 0) return NULL;
    return calloc(1, (size_t)bytes);
}

void lin_raw_free(void *ptr) {
    if (ptr != NULL) free(ptr);
}

uint8_t *lin_str_as_raw_ptr(LinString s) {
    return (uint8_t *)s.data;
}

uint8_t *lin_str_to_cstr(LinString s) {
    int64_t n = s.len > 0 ? s.len : 0;
    uint8_t *buf = (uint8_t *)malloc((size_t)n + 1);
    if (buf == NULL) return NULL;
    if (n > 0 && s.data != NULL) {
        memcpy(buf, s.data, (size_t)n);
    }
    buf[n] = '\0';
    return buf;
}

LinString lin_str_from_cstr(const uint8_t *p) {
    if (p == NULL) return lin_str_lit("", 0);
    int64_t n = (int64_t)strlen((const char *)p);
    if (n == 0) return lin_str_lit("", 0);
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)n + 1);
    memcpy(buf, p, (size_t)n);
    buf[n] = '\0';
    return lin_str_heap(buf, n);
}

LinString lin_str_from_bytes(const uint8_t *p, int64_t len) {
    if (p == NULL || len <= 0) return lin_str_lit("", 0);
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)len + 1);
    memcpy(buf, p, (size_t)len);
    buf[len] = '\0';
    return lin_str_heap(buf, len);
}

_Noreturn void lin_os_exit(int64_t code) {
    lin_gc_shutdown();
    exit((int)code);
}

_Noreturn void lin_panic(LinString msg) {
    if (lin_recover_top != NULL) {
        LinRecoverFrame *rf = lin_recover_top;
        size_t n = msg.len > 0 ? (size_t)msg.len : 0;
        if (n >= sizeof(rf->msg_buf)) n = sizeof(rf->msg_buf) - 1;
        if (n > 0 && msg.data != NULL) memcpy(rf->msg_buf, msg.data, n);
        rf->msg_buf[n] = '\0';
        rf->msg_len = n;
        lin_defer_run_until(rf->saved_defer_top);
        if (lin_defer_buf != NULL) lin_defer_used = rf->saved_defer_used >= 16 ? rf->saved_defer_used : 16;
        lin_recover_top = rf->prev;
        lin_gc_top_frame = rf->saved_gc_top;
        lin_gc_inhibit = rf->saved_gc_inhibit;
        longjmp(rf->jmp, 1);
    }
    if (lin_test_depth > 0) {
        lin_test_fail(msg);
        exit(1);
    }
    lin_defer_run_until(0);
    fprintf(stderr, "panic: %.*s\n", (int)msg.len, msg.data ? msg.data : "");
    fflush(stderr);
    lin_gc_shutdown();
    exit(1);
}

bool lin_recover_run(LinRecoverFn fn, void *env, LinString *out_err) {
    LinRecoverFrame rf;
    rf.prev = lin_recover_top;
    rf.saved_gc_top = lin_gc_top_frame;
    rf.saved_defer_top = lin_defer_top_off;
    rf.saved_defer_used = lin_defer_used;
    rf.saved_gc_inhibit = lin_gc_inhibit;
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

// --- Concurrency: Mutex[T] ---

LinMutex *lin_mutex_new_traced(size_t val_size, const void *init_val, LinElemKind val_kind, const LinTypeDesc *val_desc) {
    if (val_size == 0) val_size = 1;
    lin_gc_inhibit++;
    LinMutex *m = (LinMutex *)lin_gc_alloc(&lin_mutex_desc);
    m->val_size = val_size;
    m->val_kind = val_kind;
    m->val_desc = val_desc;
    m->val = lin_gc_alloc_raw(&lin_raw_bytes_desc, val_size);
    if (init_val != NULL) {
        memcpy(m->val, init_val, val_size);
    }
#ifdef _WIN32
    InitializeCriticalSection(&m->cs);
#else
    pthread_mutex_init(&m->mu, NULL);
#endif
    lin_gc_inhibit--;
    return m;
}

LinMutex *lin_mutex_new(void) {
    return lin_mutex_new_traced(1, NULL, LIN_ELEM_RAW, NULL);
}

void *lin_mutex_val_ptr(LinMutex *m) {
    return m->val;
}

void lin_mutex_lock(LinMutex *m) {
#ifdef _WIN32
    EnterCriticalSection(&m->cs);
#else
    pthread_mutex_lock(&m->mu);
#endif
}

void lin_mutex_unlock(LinMutex *m) {
#ifdef _WIN32
    LeaveCriticalSection(&m->cs);
#else
    pthread_mutex_unlock(&m->mu);
#endif
}

// --- Concurrency: Channel[T] ---

LinChannel *lin_chan_new_traced(size_t elem_size, int64_t cap, LinElemKind elem_kind, const LinTypeDesc *elem_desc) {
    if (cap <= 0) cap = 1;
    if (elem_size == 0) elem_size = 1;
    lin_gc_inhibit++;
    LinChannel *ch = (LinChannel *)lin_gc_alloc(&lin_chan_desc);
    ch->cap = cap;
    ch->head = 0;
    ch->count = 0;
    ch->elem_size = elem_size;
    ch->elem_kind = elem_kind;
    ch->elem_desc = elem_desc;
    ch->closed = false;
    ch->buf = (uint8_t *)lin_gc_alloc_raw(&lin_raw_bytes_desc, elem_size * (size_t)cap);
#ifdef _WIN32
    InitializeCriticalSection(&ch->cs);
    InitializeConditionVariable(&ch->not_empty);
    InitializeConditionVariable(&ch->not_full);
#else
    pthread_mutex_init(&ch->mu, NULL);
    pthread_cond_init(&ch->not_empty, NULL);
    pthread_cond_init(&ch->not_full, NULL);
#endif
    lin_gc_inhibit--;
    return ch;
}

void lin_chan_send(LinChannel *ch, const void *val) {
#ifdef _WIN32
    EnterCriticalSection(&ch->cs);
    while (!ch->closed && ch->count >= ch->cap) {
        SleepConditionVariableCS(&ch->not_full, &ch->cs, INFINITE);
    }
    if (ch->closed) {
        LeaveCriticalSection(&ch->cs);
        lin_panic(lin_str_lit("send on closed Channel", 22));
    }
    int64_t tail = (ch->head + ch->count) % ch->cap;
    memcpy(ch->buf + ch->elem_size * (size_t)tail, val, ch->elem_size);
    ch->count++;
    WakeConditionVariable(&ch->not_empty);
    LeaveCriticalSection(&ch->cs);
#else
    pthread_mutex_lock(&ch->mu);
    while (!ch->closed && ch->count >= ch->cap) {
        pthread_cond_wait(&ch->not_full, &ch->mu);
    }
    if (ch->closed) {
        pthread_mutex_unlock(&ch->mu);
        lin_panic(lin_str_lit("send on closed Channel", 22));
    }
    int64_t tail = (ch->head + ch->count) % ch->cap;
    memcpy(ch->buf + ch->elem_size * (size_t)tail, val, ch->elem_size);
    ch->count++;
    pthread_cond_signal(&ch->not_empty);
    pthread_mutex_unlock(&ch->mu);
#endif
}

bool lin_chan_recv(LinChannel *ch, void *out_val) {
#ifdef _WIN32
    EnterCriticalSection(&ch->cs);
    while (ch->count == 0 && !ch->closed) {
        SleepConditionVariableCS(&ch->not_empty, &ch->cs, INFINITE);
    }
    if (ch->count == 0) {
        memset(out_val, 0, ch->elem_size);
        LeaveCriticalSection(&ch->cs);
        return false;
    }
    memcpy(out_val, ch->buf + ch->elem_size * (size_t)ch->head, ch->elem_size);
    ch->head = (ch->head + 1) % ch->cap;
    ch->count--;
    WakeConditionVariable(&ch->not_full);
    LeaveCriticalSection(&ch->cs);
    return true;
#else
    pthread_mutex_lock(&ch->mu);
    while (ch->count == 0 && !ch->closed) {
        pthread_cond_wait(&ch->not_empty, &ch->mu);
    }
    if (ch->count == 0) {
        memset(out_val, 0, ch->elem_size);
        pthread_mutex_unlock(&ch->mu);
        return false;
    }
    memcpy(out_val, ch->buf + ch->elem_size * (size_t)ch->head, ch->elem_size);
    ch->head = (ch->head + 1) % ch->cap;
    ch->count--;
    pthread_cond_signal(&ch->not_full);
    pthread_mutex_unlock(&ch->mu);
    return true;
#endif
}

void lin_chan_close(LinChannel *ch) {
#ifdef _WIN32
    EnterCriticalSection(&ch->cs);
    ch->closed = true;
    WakeAllConditionVariable(&ch->not_empty);
    WakeAllConditionVariable(&ch->not_full);
    LeaveCriticalSection(&ch->cs);
#else
    pthread_mutex_lock(&ch->mu);
    ch->closed = true;
    pthread_cond_broadcast(&ch->not_empty);
    pthread_cond_broadcast(&ch->not_full);
    pthread_mutex_unlock(&ch->mu);
#endif
}

int64_t lin_chan_len(LinChannel *ch) {
#ifdef _WIN32
    EnterCriticalSection(&ch->cs);
    int64_t n = ch->count;
    LeaveCriticalSection(&ch->cs);
    return n;
#else
    pthread_mutex_lock(&ch->mu);
    int64_t n = ch->count;
    pthread_mutex_unlock(&ch->mu);
    return n;
#endif
}

bool lin_chan_is_closed(LinChannel *ch) {
#ifdef _WIN32
    EnterCriticalSection(&ch->cs);
    bool c = ch->closed;
    LeaveCriticalSection(&ch->cs);
    return c;
#else
    pthread_mutex_lock(&ch->mu);
    bool c = ch->closed;
    pthread_mutex_unlock(&ch->mu);
    return c;
#endif
}

// --- Concurrency: Task ---

struct LinTask {
    LinTaskFn fn;
    void *env;
    bool joined;
#ifdef _WIN32
    HANDLE handle;
#else
    pthread_t handle;
#endif
};

static const size_t lin_task_ptrs[] = { offsetof(LinTask, env) };
static const LinTypeDesc lin_task_desc = { "Task", sizeof(LinTask), 1, lin_task_ptrs, NULL };

#ifdef _WIN32
static DWORD WINAPI lin_task_trampoline(LPVOID arg) {
    LinTask *t = (LinTask *)arg;
    lin_gc_top_frame = NULL;
    lin_defer_buf = NULL;
    lin_defer_cap = 0;
    lin_defer_used = 0;
    lin_defer_top_off = 0;
    lin_recover_top = NULL;
    lin_gc_inhibit = 0;
    t->fn(t->env);
    if (lin_defer_buf != NULL && lin_defer_buf != lin_defer_inline) {
        free(lin_defer_buf);
    }
    lin_defer_buf = NULL;
    lin_defer_cap = 0;
    lin_defer_used = 0;
    lin_defer_top_off = 0;
    lin_gc_lock();
    lin_active_threads--;
    lin_gc_unlock();
    return 0;
}
#else
static void *lin_task_trampoline(void *arg) {
    LinTask *t = (LinTask *)arg;
    lin_gc_top_frame = NULL;
    lin_defer_buf = NULL;
    lin_defer_cap = 0;
    lin_defer_used = 0;
    lin_defer_top_off = 0;
    lin_recover_top = NULL;
    lin_gc_inhibit = 0;
    t->fn(t->env);
    if (lin_defer_buf != NULL && lin_defer_buf != lin_defer_inline) {
        free(lin_defer_buf);
    }
    lin_defer_buf = NULL;
    lin_defer_cap = 0;
    lin_defer_used = 0;
    lin_defer_top_off = 0;
    lin_gc_lock();
    lin_active_threads--;
    lin_gc_unlock();
    return NULL;
}
#endif

LinTask *lin_task_spawn(LinTaskFn fn, void *env) {
    LinTask *t = (LinTask *)lin_gc_alloc(&lin_task_desc);
    t->fn = fn;
    t->env = env;
    t->joined = false;
    lin_gc_lock();
    lin_active_threads++;
    lin_gc_unlock();
#ifdef _WIN32
    t->handle = CreateThread(NULL, 0, lin_task_trampoline, t, 0, NULL);
    if (t->handle == NULL) {
        lin_gc_lock();
        lin_active_threads--;
        lin_gc_unlock();
        fprintf(stderr, "lin runtime: CreateThread failed\n");
        exit(1);
    }
#else
    if (pthread_create(&t->handle, NULL, lin_task_trampoline, t) != 0) {
        lin_gc_lock();
        lin_active_threads--;
        lin_gc_unlock();
        fprintf(stderr, "lin runtime: pthread_create failed\n");
        exit(1);
    }
#endif
    return t;
}

void lin_task_join(LinTask *t) {
    if (t == NULL || t->joined) return;
    t->joined = true;
#ifdef _WIN32
    WaitForSingleObject(t->handle, INFINITE);
    CloseHandle(t->handle);
    t->handle = NULL;
#else
    pthread_join(t->handle, NULL);
#endif
}
