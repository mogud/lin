#ifndef LIN_RUNTIME_H
#define LIN_RUNTIME_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

typedef struct LinTypeDesc {
    const char *name;
    size_t size;
    size_t ptr_count;
    const size_t *ptr_offsets;
} LinTypeDesc;

typedef struct LinGcRootFrame {
    struct LinGcRootFrame *prev;
    size_t count;
    void ***slots;
} LinGcRootFrame;

typedef struct LinString {
    const char *data;
    int64_t len;
} LinString;

extern LinGcRootFrame *lin_gc_top_frame;

static inline void lin_gc_push_frame(LinGcRootFrame *frame, void ***slots, size_t count) {
    frame->prev = lin_gc_top_frame;
    frame->count = count;
    frame->slots = slots;
    lin_gc_top_frame = frame;
}

static inline void lin_gc_pop_frame(LinGcRootFrame *frame) {
    lin_gc_top_frame = frame->prev;
}

void *lin_gc_alloc(const LinTypeDesc *desc);
void lin_gc_collect(void);
void lin_gc_shutdown(void);
size_t lin_gc_live_objects(void);

LinString lin_str_lit(const char *data, int64_t len);
LinString lin_str_concat(LinString a, LinString b);
bool lin_str_eq(LinString a, LinString b);

void lin_print_i64(int64_t v, bool nl);
void lin_print_u64(uint64_t v, bool nl);
void lin_print_f64(double v, bool nl);
void lin_print_bool(bool v, bool nl);
void lin_print_char(uint32_t v, bool nl);
void lin_print_str(LinString s, bool nl);
void lin_assert(bool cond, LinString msg);

#endif
