#ifndef LIN_RUNTIME_H
#define LIN_RUNTIME_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

static inline void lin_rt_copy(void *dst, const void *src, size_t n) {
    unsigned char *d = (unsigned char *)dst;
    const unsigned char *s = (const unsigned char *)src;
    for (size_t i = 0; i < n; i++) d[i] = s[i];
}

typedef void (*LinTraceFn)(void *payload);

typedef struct LinTypeDesc {
    const char *name;
    size_t size;
    size_t ptr_count;
    const size_t *ptr_offsets;
    LinTraceFn trace;
} LinTypeDesc;

typedef struct LinGcRootFrame {
    struct LinGcRootFrame *prev;
    size_t count;
    void ***slots;
    void *traced_addr;
    LinTraceFn traced_fn;
} LinGcRootFrame;

typedef void (*LinDeferFn)(void *env);
size_t lin_defer_mark(void);
void lin_defer_push(LinDeferFn fn, LinTraceFn trace, const void *env, size_t env_size);
void lin_defer_run_until(size_t mark);

typedef struct LinString {
    const char *data;
    int64_t len;
    uint8_t heap;
} LinString;

typedef struct LinStringBuilder {
    char *data;
    int64_t len;
    int64_t cap;
} LinStringBuilder;

typedef enum LinElemKind {
    LIN_ELEM_RAW = 0,
    LIN_ELEM_PTR = 1,
    LIN_ELEM_STR = 2,
    LIN_ELEM_STRUCT = 3,
} LinElemKind;

typedef struct LinList {
    void *data;
    int64_t len;
    int64_t cap;
    size_t elem_size;
    LinElemKind elem_kind;
    const LinTypeDesc *elem_desc;
} LinList;

typedef struct LinSlice {
    void *data;
    int64_t len;
} LinSlice;

typedef uint64_t (*LinHashFn)(const void *key);
typedef bool (*LinEqFn)(const void *a, const void *b);

typedef struct LinMap LinMap;
typedef struct LinMutex LinMutex;
typedef struct LinChannel LinChannel;
typedef struct LinTask LinTask;
typedef void (*LinTaskFn)(void *env);
typedef void (*LinTaskRunFn)(void *env, void *out_res);

extern _Thread_local LinGcRootFrame *lin_gc_top_frame;

static inline void lin_gc_push_frame(LinGcRootFrame *frame, void ***slots, size_t count) {
    frame->prev = lin_gc_top_frame;
    frame->count = count;
    frame->slots = slots;
    frame->traced_addr = NULL;
    frame->traced_fn = NULL;
    lin_gc_top_frame = frame;
}

static inline void lin_gc_push_traced(LinGcRootFrame *frame, void *addr, LinTraceFn fn) {
    frame->prev = lin_gc_top_frame;
    frame->count = 0;
    frame->slots = NULL;
    frame->traced_addr = addr;
    frame->traced_fn = fn;
    lin_gc_top_frame = frame;
}

static inline void lin_gc_pop_frame(LinGcRootFrame *frame) {
    lin_gc_top_frame = frame->prev;
}

void lin_gc_mark(void *payload);
void lin_gc_mark_str(LinString s);
void lin_gc_trace_str(void *raw);
void *lin_gc_alloc(const LinTypeDesc *desc);
void lin_gc_collect(void);
void lin_gc_shutdown(void);
size_t lin_gc_live_objects(void);

static inline LinString lin_str_lit(const char *data, int64_t len) {
    LinString s;
    s.data = data;
    s.len = len;
    s.heap = 0;
    return s;
}

static inline int64_t lin_str_len(LinString s) {
    return s.len;
}

static inline bool lin_str_eq(LinString a, LinString b) {
    if (a.len != b.len) {
        return false;
    }
    if (a.data == b.data || a.len == 0) {
        return true;
    }
    for (int64_t i = 0; i < a.len; i++) {
        if (a.data[i] != b.data[i]) return false;
    }
    return true;
}

static inline bool lin_str_starts_with(LinString s, LinString prefix) {
    if (prefix.len > s.len) return false;
    for (int64_t i = 0; i < prefix.len; i++) {
        if (s.data[i] != prefix.data[i]) return false;
    }
    return true;
}

static inline bool lin_str_ends_with(LinString s, LinString suffix) {
    if (suffix.len > s.len) return false;
    int64_t off = s.len - suffix.len;
    for (int64_t i = 0; i < suffix.len; i++) {
        if (s.data[off + i] != suffix.data[i]) return false;
    }
    return true;
}

static inline int lin_str_cmp(LinString a, LinString b) {
    int64_t n = a.len < b.len ? a.len : b.len;
    for (int64_t i = 0; i < n; i++) {
        unsigned char ca = (unsigned char)a.data[i];
        unsigned char cb = (unsigned char)b.data[i];
        if (ca != cb) return ca < cb ? -1 : 1;
    }
    return a.len < b.len ? -1 : (a.len > b.len ? 1 : 0);
}

LinString lin_str_concat(LinString a, LinString b);
uint8_t lin_str_byte_at(LinString s, int64_t idx);
LinString lin_str_slice(LinString s, int64_t start, int64_t end);
bool lin_str_contains(LinString s, LinString sub);
LinString lin_i64_to_str(int64_t n);

LinStringBuilder *lin_sb_new(void);
void lin_sb_append(LinStringBuilder *sb, LinString s);
void lin_sb_append_i64(LinStringBuilder *sb, int64_t n);
void lin_sb_append_u64(LinStringBuilder *sb, uint64_t n);
void lin_sb_append_f64(LinStringBuilder *sb, double v);
void lin_sb_append_bool(LinStringBuilder *sb, bool b);
void lin_sb_append_char(LinStringBuilder *sb, uint32_t c);
void lin_sb_append_rune(LinStringBuilder *sb, uint32_t cp);
int64_t lin_sb_len(LinStringBuilder *sb);
LinString lin_sb_build(LinStringBuilder *sb);

LinList *lin_list_new(size_t elem_size, int64_t init_cap);
LinList *lin_list_new_traced(size_t elem_size, int64_t init_cap, LinElemKind kind, const LinTypeDesc *elem_desc);
void lin_list_ensure(LinList *l, int64_t need);
void lin_list_check_bounds(int64_t idx, int64_t len);
static inline int64_t lin_list_len(LinList *l) {
    return l->len;
}
static inline void lin_list_clear(LinList *l) {
    l->len = 0;
}
LinSlice lin_list_slice(LinList *l, int64_t start, int64_t end);
LinSlice lin_slice_sub(LinSlice s, int64_t start, int64_t end, size_t elem_size);

uint64_t lin_hash_i64(const void *key);
bool lin_eq_i64_ptr(const void *a, const void *b);
uint64_t lin_hash_str(const void *key);
bool lin_eq_str_ptr(const void *a, const void *b);

LinMap *lin_map_new(size_t key_size, size_t val_size, LinHashFn hash, LinEqFn eq);
LinMap *lin_map_new_traced(size_t key_size, size_t val_size, LinHashFn hash, LinEqFn eq, LinElemKind key_kind, LinElemKind val_kind, const LinTypeDesc *val_desc);
LinMap *lin_map_new_traced2(size_t key_size, size_t val_size, LinHashFn hash, LinEqFn eq, LinElemKind key_kind, const LinTypeDesc *key_desc, LinElemKind val_kind, const LinTypeDesc *val_desc);
void lin_map_set(LinMap *m, const void *key, const void *val);
bool lin_map_get(LinMap *m, const void *key, void *out_val);
bool lin_map_has(LinMap *m, const void *key);
bool lin_map_delete(LinMap *m, const void *key);
int64_t lin_map_len(LinMap *m);
int64_t lin_map_cap(LinMap *m);
bool lin_map_entry_at(LinMap *m, int64_t idx, void *out_key, void *out_val);

void lin_set_args(int argc, char **argv);
LinList *lin_os_args(void);
LinString lin_os_env(LinString name);
LinString lin_os_read_file(LinString path);
bool lin_os_write_file(LinString path, LinString content);
bool lin_os_is_dir(LinString path);
LinList *lin_os_list_dir(LinString dir);
bool lin_os_mkdir_all(LinString dir);
bool lin_os_remove(LinString path);
void *lin_fs_open(LinString path, LinString mode);
int64_t lin_fs_write(void *fp, LinString content);
LinString lin_fs_read_chunk(void *fp, int64_t cap);
void lin_fs_close(void *fp);
int64_t lin_os_now_nanos(void);
int64_t lin_os_run_cmd(LinString cmd);
LinString lin_os_read_stdin_line(void);
LinString lin_os_read_stdin_bytes(int64_t n);
void lin_os_write_stdout(LinString s);
void *lin_raw_alloc(int64_t bytes);
void lin_raw_free(void *ptr);
uint8_t *lin_str_as_raw_ptr(LinString s);
uint8_t *lin_str_to_cstr(LinString s);
LinString lin_str_from_cstr(const uint8_t *p);
LinString lin_str_from_bytes(const uint8_t *p, int64_t len);
_Noreturn void lin_os_exit(int64_t code);
_Noreturn void lin_panic(LinString msg);
typedef void (*LinRecoverFn)(void *env);
bool lin_recover_run(LinRecoverFn fn, void *env, LinString *out_err);

static inline int64_t lin_i64_div(int64_t a, int64_t b) {
    if (b == 0) lin_panic(lin_str_lit("division by zero", 16));
    if (a == INT64_MIN && b == -1) lin_panic(lin_str_lit("integer overflow in division", 28));
    return a / b;
}

static inline int64_t lin_i64_mod(int64_t a, int64_t b) {
    if (b == 0) lin_panic(lin_str_lit("modulo by zero", 14));
    if (a == INT64_MIN && b == -1) return 0;
    return a % b;
}

static inline uint64_t lin_u64_div(uint64_t a, uint64_t b) {
    if (b == 0) lin_panic(lin_str_lit("division by zero", 16));
    return a / b;
}

static inline uint64_t lin_u64_mod(uint64_t a, uint64_t b) {
    if (b == 0) lin_panic(lin_str_lit("modulo by zero", 14));
    return a % b;
}

static inline int64_t lin_i_shl(int64_t a, int64_t s, int64_t bits) {
    if (s < 0 || s >= bits) lin_panic(lin_str_lit("shift out of range", 18));
    return (int64_t)((uint64_t)a << s);
}

static inline uint64_t lin_u_shl(uint64_t a, int64_t s, int64_t bits) {
    if (s < 0 || s >= bits) lin_panic(lin_str_lit("shift out of range", 18));
    return a << s;
}

static inline int64_t lin_i_shr(int64_t a, int64_t s, int64_t bits) {
    if (s < 0 || s >= bits) lin_panic(lin_str_lit("shift out of range", 18));
    if (a >= 0) return (int64_t)((uint64_t)a >> s);
    return (int64_t)(~((~(uint64_t)a) >> s));
}

static inline uint64_t lin_u_shr(uint64_t a, int64_t s, int64_t bits) {
    if (s < 0 || s >= bits) lin_panic(lin_str_lit("shift out of range", 18));
    return a >> s;
}
LinString lin_os_host_os(void);
LinString lin_os_host_arch(void);

LinMutex *lin_mutex_new(void);
LinMutex *lin_mutex_new_traced(size_t val_size, const void *init_val, LinElemKind val_kind, const LinTypeDesc *val_desc);
void *lin_mutex_val_ptr(LinMutex *m);
void lin_mutex_lock(LinMutex *m);
void lin_mutex_unlock(LinMutex *m);

LinChannel *lin_chan_new_traced(size_t elem_size, int64_t cap, LinElemKind elem_kind, const LinTypeDesc *elem_desc);
bool lin_chan_send_res(LinChannel *ch, const void *val);
int32_t lin_chan_try_send(LinChannel *ch, const void *val);
bool lin_chan_recv(LinChannel *ch, void *out_val);
int32_t lin_chan_try_recv(LinChannel *ch, void *out_val);
void lin_chan_close(LinChannel *ch);
int64_t lin_chan_len(LinChannel *ch);
int64_t lin_chan_cap(LinChannel *ch);
bool lin_chan_is_closed(LinChannel *ch);

typedef struct LinSelectCase {
    LinChannel *ch;
    int32_t kind;
    void *val_ptr;
} LinSelectCase;

int64_t lin_chan_select(const LinSelectCase *cases, int64_t count, bool has_default, bool *out_ok);

LinTask *lin_task_spawn_traced(LinTaskRunFn fn, void *env, size_t res_size, LinElemKind res_kind, const LinTypeDesc *res_desc);
void lin_task_join_val(LinTask *t, void *out_res);

void lin_print_i64(int64_t v, bool nl);
void lin_print_u64(uint64_t v, bool nl);
void lin_print_f64(double v, bool nl);
void lin_print_bool(bool v, bool nl);
void lin_print_char(uint32_t v, bool nl);
void lin_print_str(LinString s, bool nl);
void lin_assert(bool cond, LinString msg);
void lin_test_fail(LinString msg);
void lin_assert_eq_i64(int64_t actual, int64_t expected);
void lin_assert_eq_f64(double actual, double expected);
void lin_assert_eq_bool(bool actual, bool expected);
void lin_assert_eq_str(LinString actual, LinString expected);
void lin_assert_ne_i64(int64_t actual, int64_t expected);
void lin_assert_ne_f64(double actual, double expected);
void lin_assert_ne_bool(bool actual, bool expected);
void lin_assert_ne_str(LinString actual, LinString expected);
void lin_test_run(const char *name, void (*fn)(void));
void lin_test_run_ctx(const char *name, void (*fn)(void *), void *ctx);
void lin_test_subrun(LinString parent, LinString sub, void (*fn)(void *, void *), void *env, void *sub_ctx);
void lin_test_error(LinString msg);
void lin_test_skip(LinString reason);
void lin_test_log(LinString msg);
LinString lin_test_temp_dir(LinString test_name);
void lin_test_summary(void);
void lin_bench_run(const char *name, void (*fn)(void));
void lin_bench_iter(LinString name, int64_t bytes_per_op, void (*fn)(void *), void *env);
void lin_bench_keep(const void *p);

#endif
