/*
 * rangoon_bof.h — Rangoon BOF SDK
 *
 * Supported object formats:
 *   - macOS: Mach-O MH_OBJECT
 *   - Linux: ELF ET_REL
 *
 * Required exported entry:
 *   long go(const unsigned char *args, unsigned long args_len)
 *
 * Required loader-provided output import:
 *   void bof_output(const char *s)
 *
 * Design rule:
 *   Keep the default SDK dependency-light. The helpers below do not require
 *   libc, so they work in static Linux Go agents too. If you want snprintf(),
 *   enable RANGOON_BOF_ENABLE_LIBC_PRINTF knowingly and test per platform.
 *
 * Cobalt Strike-style compatibility:
 *   This header provides familiar Beacon* helper names for developer
 *   ergonomics, but the runtime ABI is Rangoon's: entry is go(args,args_len)
 *   and output is bof_output(const char *). Do not assume this header is a
 *   byte-for-byte replacement for Cobalt Strike's beacon.h.
 */
#ifndef RANGOON_BOF_H
#define RANGOON_BOF_H

#include <stdint.h>
#include <stddef.h>

#ifdef RANGOON_BOF_ENABLE_LIBC_PRINTF
#include <stdarg.h>
#include <stdio.h>
#endif

#ifdef __cplusplus
extern "C" {
#endif

extern void bof_output(const char *s);

#define RANGOON_BOF_ENTRY long go(const unsigned char *args, unsigned long args_len)
#define RANGOON_BOF_RETURN() return 0
#define BOF_ENTRY RANGOON_BOF_ENTRY
#define BOF_RETURN RANGOON_BOF_RETURN

#if defined(__APPLE__) && defined(__MACH__)
#define RANGOON_BOF_PLATFORM_MACOS 1
#else
#define RANGOON_BOF_PLATFORM_MACOS 0
#endif

#if defined(__linux__)
#define RANGOON_BOF_PLATFORM_LINUX 1
#else
#define RANGOON_BOF_PLATFORM_LINUX 0
#endif

#if defined(__aarch64__) || defined(__arm64__)
#define RANGOON_BOF_ARCH_ARM64 1
#else
#define RANGOON_BOF_ARCH_ARM64 0
#endif

#if defined(__x86_64__) || defined(_M_X64)
#define RANGOON_BOF_ARCH_AMD64 1
#else
#define RANGOON_BOF_ARCH_AMD64 0
#endif

#define BOF_PRINT(s) bof_output((s))
#define BOF_HAS_ARGS() ((args) != 0 && (args_len) > 0)
#define BOF_ARG_STRING() ((const char *)(args))

enum {
    CALLBACK_OUTPUT = 0,
    CALLBACK_OUTPUT_OEM = 30,
    CALLBACK_ERROR = 13
};

static inline void bof_print(const char *s) {
    bof_output(s ? s : "");
}

static inline void bof_print_kv(const char *k, const char *v) {
    char line[1024];
    size_t pos = 0;
    if (!k) k = "";
    if (!v) v = "";
    while (*k && pos + 1 < sizeof(line)) line[pos++] = *k++;
    if (pos + 2 < sizeof(line)) { line[pos++] = ':'; line[pos++] = ' '; }
    while (*v && pos + 1 < sizeof(line)) line[pos++] = *v++;
    line[pos] = 0;
    bof_output(line);
}

static inline size_t bof_strlen(const char *s) {
    size_t n = 0;
    if (!s) return 0;
    while (s[n]) n++;
    return n;
}

static inline size_t bof_strnlen(const char *s, size_t max) {
    size_t n = 0;
    if (!s) return 0;
    while (n < max && s[n]) n++;
    return n;
}

static inline int bof_streq(const char *a, const char *b) {
    if (!a || !b) return 0;
    while (*a && *b && *a == *b) { a++; b++; }
    return *a == 0 && *b == 0;
}

static inline void *bof_memcpy(void *dst, const void *src, size_t n) {
    unsigned char *d = (unsigned char *)dst;
    const unsigned char *s = (const unsigned char *)src;
    while (n--) *d++ = *s++;
    return dst;
}

static inline void *bof_memset(void *dst, int c, size_t n) {
    unsigned char *d = (unsigned char *)dst;
    while (n--) *d++ = (unsigned char)c;
    return dst;
}

typedef struct {
    char *buf;
    size_t cap;
    size_t len;
    int truncated;
} rangoon_bof_line;

static inline void bof_line_init(rangoon_bof_line *b, char *buf, size_t cap) {
    b->buf = buf;
    b->cap = cap;
    b->len = 0;
    b->truncated = 0;
    if (cap) buf[0] = 0;
}

static inline void bof_line_ch(rangoon_bof_line *b, char c) {
    if (!b || !b->buf || b->cap == 0) return;
    if (b->len + 1 >= b->cap) {
        b->truncated = 1;
        b->buf[b->cap - 1] = 0;
        return;
    }
    b->buf[b->len++] = c;
    b->buf[b->len] = 0;
}

static inline void bof_line_strn(rangoon_bof_line *b, const char *s, size_t n) {
    if (!s) s = "";
    while (n-- && *s) bof_line_ch(b, *s++);
}

static inline void bof_line_str(rangoon_bof_line *b, const char *s) {
    if (!s) s = "";
    while (*s) bof_line_ch(b, *s++);
}

static inline void bof_line_u64(rangoon_bof_line *b, uint64_t v) {
    char tmp[32];
    int i = 0;
    if (v == 0) {
        bof_line_ch(b, '0');
        return;
    }
    while (v && i < (int)sizeof(tmp)) {
        tmp[i++] = (char)('0' + (v % 10));
        v /= 10;
    }
    while (i > 0) bof_line_ch(b, tmp[--i]);
}

static inline void bof_line_i64(rangoon_bof_line *b, int64_t v) {
    if (v < 0) {
        bof_line_ch(b, '-');
        bof_line_u64(b, (uint64_t)(-v));
    } else {
        bof_line_u64(b, (uint64_t)v);
    }
}

static inline void bof_line_hex64(rangoon_bof_line *b, uint64_t v) {
    static const char hex[] = "0123456789abcdef";
    int started = 0;
    bof_line_str(b, "0x");
    for (int i = 15; i >= 0; i--) {
        unsigned int nib = (unsigned int)((v >> (i * 4)) & 0xf);
        if (nib || started || i == 0) {
            started = 1;
            bof_line_ch(b, hex[nib]);
        }
    }
}

static inline void bof_line_bool(rangoon_bof_line *b, int v) {
    bof_line_str(b, v ? "true" : "false");
}

static inline void bof_line_emit(rangoon_bof_line *b) {
    if (!b || !b->buf) return;
    bof_output(b->buf);
}

#define BOF_LINE(name, size) \
    char name##_buf[(size)]; \
    rangoon_bof_line name;   \
    bof_line_init(&(name), name##_buf, sizeof(name##_buf))

#define RANGOON_ARG_STR(x) do { (x) = BOF_HAS_ARGS() ? (const char *)(args) : ""; } while (0)

typedef struct {
    const unsigned char *data;
    unsigned long len;
    unsigned long pos;
} rangoon_bof_args;

static inline void bof_args_init(rangoon_bof_args *a,
                                 const unsigned char *data,
                                 unsigned long len) {
    a->data = data;
    a->len = len;
    a->pos = 0;
}

static inline int bof_args_left(const rangoon_bof_args *a) {
    return a && a->data && a->pos < a->len;
}

static inline uint16_t bof_read_u16le(const unsigned char *p) {
    return (uint16_t)p[0] | ((uint16_t)p[1] << 8);
}

static inline uint32_t bof_read_u32le(const unsigned char *p) {
    return (uint32_t)p[0]
        | ((uint32_t)p[1] << 8)
        | ((uint32_t)p[2] << 16)
        | ((uint32_t)p[3] << 24);
}

static inline uint64_t bof_read_u64le(const unsigned char *p) {
    return (uint64_t)bof_read_u32le(p)
        | ((uint64_t)bof_read_u32le(p + 4) << 32);
}

static inline uint16_t bof_read_u16be(const unsigned char *p) {
    return ((uint16_t)p[0] << 8) | (uint16_t)p[1];
}

static inline uint32_t bof_read_u32be(const unsigned char *p) {
    return ((uint32_t)p[0] << 24)
        | ((uint32_t)p[1] << 16)
        | ((uint32_t)p[2] << 8)
        | (uint32_t)p[3];
}

static inline const unsigned char *bof_args_take(rangoon_bof_args *a,
                                                 unsigned long *out_len) {
    uint32_t n;
    if (out_len) *out_len = 0;
    if (!a || !a->data || a->pos + 4 > a->len) return 0;
    n = bof_read_u32le(a->data + a->pos);
    a->pos += 4;
    if (a->pos + n > a->len) return 0;
    const unsigned char *p = a->data + a->pos;
    a->pos += n;
    if (out_len) *out_len = n;
    return p;
}

static inline const char *bof_args_str(rangoon_bof_args *a) {
    unsigned long n = 0;
    const unsigned char *p = bof_args_take(a, &n);
    return (p && n > 0) ? (const char *)p : "";
}

static inline int32_t bof_args_i32(rangoon_bof_args *a) {
    unsigned long n = 0;
    const unsigned char *p = bof_args_take(a, &n);
    return (p && n >= 4) ? (int32_t)bof_read_u32le(p) : 0;
}

static inline uint32_t bof_args_u32(rangoon_bof_args *a) {
    unsigned long n = 0;
    const unsigned char *p = bof_args_take(a, &n);
    return (p && n >= 4) ? bof_read_u32le(p) : 0;
}

static inline uint64_t bof_args_u64(rangoon_bof_args *a) {
    unsigned long n = 0;
    const unsigned char *p = bof_args_take(a, &n);
    return (p && n >= 8) ? bof_read_u64le(p) : 0;
}

/* ---- Beacon-style output helpers --------------------------------- */

static inline void BeaconOutput(int type, const char *data, int len) {
    char out[1024];
    int pos = 0;
    (void)type;
    if (!data || len <= 0) {
        bof_output("");
        return;
    }
    while (pos < len) {
        size_t n = 0;
        while (pos < len && n + 1 < sizeof(out)) {
            char c = data[pos++];
            out[n++] = c ? c : ' ';
        }
        out[n] = 0;
        bof_output(out);
    }
}

#ifdef RANGOON_BOF_ENABLE_LIBC_PRINTF
static inline void BeaconPrintf(int type, const char *fmt, ...) {
    char buf[2048];
    va_list ap;
    int n;
    if (!fmt) {
        return;
    }
    va_start(ap, fmt);
    n = vsnprintf(buf, sizeof(buf), fmt, ap);
    va_end(ap);
    if (n > 0) {
        if (n >= (int)sizeof(buf)) {
            n = (int)sizeof(buf) - 1;
        }
        BeaconOutput(type, buf, n);
    }
}

#define BOF_PRINTF(fmt, ...) BeaconPrintf(CALLBACK_OUTPUT, (fmt), ##__VA_ARGS__)
#endif

/* ---- Beacon-style raw argument parser ----------------------------- */

typedef struct {
    const unsigned char *buffer;
    int length;
    int offset;
} datap;

static inline void BeaconDataParse(datap *parser, char *buffer, int size) {
    if (!parser) return;
    parser->buffer = (const unsigned char *)buffer;
    parser->length = size > 0 ? size : 0;
    parser->offset = 0;
}

static inline int BeaconDataLength(datap *parser) {
    if (!parser || !parser->buffer || parser->offset >= parser->length) {
        return 0;
    }
    return parser->length - parser->offset;
}

static inline char *BeaconDataExtract(datap *parser, int *size) {
    uint32_t n;
    int start;
    char *p;
    if (size) *size = 0;
    if (BeaconDataLength(parser) < 4) return 0;
    start = parser->offset;
    n = bof_read_u32be(parser->buffer + parser->offset);
    parser->offset += 4;
    if (n > (uint32_t)BeaconDataLength(parser)) {
        parser->offset = start;
        return 0;
    }
    p = (char *)(parser->buffer + parser->offset);
    parser->offset += (int)n;
    if (size) *size = (int)n;
    return p;
}

static inline int BeaconDataInt(datap *parser) {
    int v;
    if (BeaconDataLength(parser) < 4) return 0;
    v = (int)(int32_t)bof_read_u32be(parser->buffer + parser->offset);
    parser->offset += 4;
    return v;
}

static inline short BeaconDataShort(datap *parser) {
    short v;
    if (BeaconDataLength(parser) < 2) return 0;
    v = (short)(int16_t)bof_read_u16be(parser->buffer + parser->offset);
    parser->offset += 2;
    return v;
}

static inline unsigned char BeaconDataByte(datap *parser) {
    unsigned char v;
    if (BeaconDataLength(parser) < 1) return 0;
    v = parser->buffer[parser->offset];
    parser->offset++;
    return v;
}

static inline char *BeaconDataString(datap *parser, int *size) {
    return BeaconDataExtract(parser, size);
}

#ifdef __cplusplus
}
#endif

#endif /* RANGOON_BOF_H */
