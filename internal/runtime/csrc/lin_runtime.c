#include "lin_runtime.h"

#include <stdlib.h>
#include <string.h>

typedef struct LinGcHeader {
    struct LinGcHeader *next;
    const LinTypeDesc *desc;
    uint8_t marked;
} LinGcHeader;

LinGcRootFrame *lin_gc_top_frame = NULL;

static LinGcHeader *lin_gc_head = NULL;
static size_t lin_gc_live_bytes = 0;
static size_t lin_gc_live_count = 0;
static size_t lin_gc_threshold = 64 * 1024;

static const LinTypeDesc lin_raw_bytes_desc = {
    "Bytes",
    0,
    0,
    NULL,
};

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
    uint8_t *base = (uint8_t *)payload;
    for (size_t i = 0; i < hdr->desc->ptr_count; i++) {
        void *child = NULL;
        memcpy(&child, base + hdr->desc->ptr_offsets[i], sizeof(void *));
        lin_gc_mark_ptr(child);
    }
}

void lin_gc_collect(void) {
    // Mark from shadow stack frames.
    for (LinGcRootFrame *f = lin_gc_top_frame; f != NULL; f = f->prev) {
        for (size_t i = 0; i < f->count; i++) {
            if (f->slots[i] != NULL) {
                lin_gc_mark_ptr(*f->slots[i]);
            }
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
    if (next_threshold < 64 * 1024) {
        next_threshold = 64 * 1024;
    }
    lin_gc_threshold = next_threshold;
}

static void *lin_gc_alloc_raw(const LinTypeDesc *desc, size_t payload_size) {
    if (lin_gc_live_bytes + payload_size >= lin_gc_threshold) {
        lin_gc_collect();
    }
    size_t total = sizeof(LinGcHeader) + payload_size;
    LinGcHeader *hdr = (LinGcHeader *)calloc(1, total);
    if (hdr == NULL) {
        fprintf(stderr, "lin runtime: out of memory\n");
        abort();
    }
    hdr->next = lin_gc_head;
    hdr->desc = desc;
    hdr->marked = 0;
    lin_gc_head = hdr;
    lin_gc_live_bytes += payload_size;
    lin_gc_live_count++;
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
}

size_t lin_gc_live_objects(void) {
    return lin_gc_live_count;
}

LinString lin_str_lit(const char *data, int64_t len) {
    LinString s;
    s.data = data;
    s.len = len;
    return s;
}

LinString lin_str_concat(LinString a, LinString b) {
    int64_t total = a.len + b.len;
    char *buf = (char *)lin_gc_alloc_raw(&lin_raw_bytes_desc, (size_t)total + 1);
    if (a.len > 0) {
        memcpy(buf, a.data, (size_t)a.len);
    }
    if (b.len > 0) {
        memcpy(buf + a.len, b.data, (size_t)b.len);
    }
    buf[total] = '\0';
    LinString s;
    s.data = buf;
    s.len = total;
    return s;
}

bool lin_str_eq(LinString a, LinString b) {
    if (a.len != b.len) {
        return false;
    }
    if (a.len == 0) {
        return true;
    }
    return memcmp(a.data, b.data, (size_t)a.len) == 0;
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

void lin_assert(bool cond, LinString msg) {
    if (!cond) {
        fprintf(stderr, "ASSERTION FAILED: ");
        if (msg.len > 0 && msg.data != NULL) {
            fwrite(msg.data, 1, (size_t)msg.len, stderr);
        }
        fputc('\n', stderr);
        exit(1);
    }
}
