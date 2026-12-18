#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>
#include <stdarg.h>
#include <math.h>
#include <ctype.h>

#include "mupdf/fitz.h"

typedef struct {
    char *data;
    size_t len;
    size_t cap;
} sbuf;

static void sb_init(sbuf *b) {
    b->data = NULL;
    b->len = 0;
    b->cap = 0;
}

static void sb_free(sbuf *b) {
    free(b->data);
    b->data = NULL;
    b->len = 0;
    b->cap = 0;
}

static void sb_reserve(sbuf *b, size_t extra) {
    size_t need = b->len + extra + 1;
    if (need <= b->cap) {
        return;
    }
    size_t ncap = b->cap ? b->cap : 4096;
    while (ncap < need) {
        ncap *= 2;
    }
    char *p = (char *)realloc(b->data, ncap);
    if (!p) {
        fputs("out of memory", stderr);
        abort();
    }
    b->data = p;
    b->cap = ncap;
}

static void sb_appendn(sbuf *b, const char *s, size_t n) {
    sb_reserve(b, n);
    memcpy(b->data + b->len, s, n);
    b->len += n;
    b->data[b->len] = '\0';
}

static void sb_append(sbuf *b, const char *s) {
    sb_appendn(b, s, strlen(s));
}

static void sb_putc(sbuf *b, char c) {
    sb_reserve(b, 1);
    b->data[b->len++] = c;
    b->data[b->len] = '\0';
}

static void sb_printf(sbuf *b, const char *fmt, ...) {
    char tmp[160];
    va_list ap;
    va_start(ap, fmt);
    int n = vsnprintf(tmp, sizeof(tmp), fmt, ap);
    va_end(ap);
    if (n > 0 && (size_t)n < sizeof(tmp)) {
        sb_appendn(b, tmp, (size_t)n);
    }
}

static void sb_json_str(sbuf *b, const char *s) {
    sb_putc(b, '"');
    for (const unsigned char *p = (const unsigned char *)s; p && *p; p++) {
        unsigned char c = *p;
        switch (c) {
        case '"':
            sb_append(b, "\\\"");
            break;
        case '\\':
            sb_append(b, "\\\\");
            break;
        case '\b':
            sb_append(b, "\\b");
            break;
        case '\f':
            sb_append(b, "\\f");
            break;
        case '\n':
            sb_append(b, "\\n");
            break;
        case '\r':
            sb_append(b, "\\r");
            break;
        case '\t':
            sb_append(b, "\\t");
            break;
        default:
            if (c < 0x20) {
                sb_printf(b, "\\u%04x", (unsigned)c);
            } else {
                sb_putc(b, (char)c);
            }
        }
    }
    sb_putc(b, '"');
}

static void sb_put_utf8(sbuf *b, int cp) {
    char buf[4];
    size_t n = 0;
    if (cp < 0 || cp > 0x10FFFF || (cp >= 0xD800 && cp <= 0xDFFF)) {
        cp = '?';
    }
    if (cp < 0x80) {
        buf[n++] = (char)cp;
    } else if (cp < 0x800) {
        buf[n++] = (char)(0xC0 | (cp >> 6));
        buf[n++] = (char)(0x80 | (cp & 0x3F));
    } else if (cp < 0x10000) {
        buf[n++] = (char)(0xE0 | (cp >> 12));
        buf[n++] = (char)(0x80 | ((cp >> 6) & 0x3F));
        buf[n++] = (char)(0x80 | (cp & 0x3F));
    } else {
        buf[n++] = (char)(0xF0 | (cp >> 18));
        buf[n++] = (char)(0x80 | ((cp >> 12) & 0x3F));
        buf[n++] = (char)(0x80 | ((cp >> 6) & 0x3F));
        buf[n++] = (char)(0x80 | (cp & 0x3F));
    }
    sb_appendn(b, buf, n);
}

static int font_name_is_bold(const char *name) {
    return name && strstr(name, "Bold") != NULL;
}

static int font_name_is_mono(const char *name) {
    if (!name) {
        return 0;
    }
    return strstr(name, "Mono") != NULL || strstr(name, "Courier") != NULL ||
           strstr(name, "Consol") != NULL || strstr(name, "LucidaConsole") != NULL;
}

static void emit_outline(sbuf *out, fz_context *ctx, fz_document *doc, fz_outline *item, int level, int *first) {
    for (; item; item = item->next) {
        int pageno = 0;
        if (item->page.page >= 0) {
            int n = fz_page_number_from_location(ctx, doc, item->page);
            if (n >= 0) {
                pageno = n + 1;
            }
        }
        if (!*first) {
            sb_putc(out, ',');
        }
        *first = 0;
        sb_append(out, "{\"level\":");
        sb_printf(out, "%d", level);
        sb_append(out, ",\"title\":");
        sb_json_str(out, item->title ? item->title : "");
        sb_append(out, ",\"page\":");
        sb_printf(out, "%d", pageno);
        sb_putc(out, '}');
        if (item->down) {
            emit_outline(out, ctx, doc, item->down, level + 1, first);
        }
    }
}

static void emit_line(sbuf *out, fz_context *ctx, fz_stext_line *line) {
    sbuf lineText;
    sb_init(&lineText);

    sbuf spans;
    sb_init(&spans);
    sb_append(&spans, ",\"spans\":[");

    int firstSpan = 1;
    fz_stext_char *ch = line->first_char;
    while (ch) {
        fz_font *font = ch->font;
        float size = ch->size;
        uint32_t argb = ch->argb;
        const char *fontName = font ? fz_font_name(ctx, font) : "";
        if (!fontName) {
            fontName = "";
        }
        sbuf text;
        sb_init(&text);
        fz_rect spanBox = fz_empty_rect;
        fz_stext_char *next = ch;
        while (next && next->font == font && fabsf(next->size - size) < 0.05f && next->argb == argb) {
            sb_put_utf8(&text, next->c);
            sb_put_utf8(&lineText, next->c);
            fz_rect r = fz_rect_from_quad(next->quad);
            spanBox = fz_union_rect(spanBox, r);
            next = next->next;
        }
        if (!firstSpan) {
            sb_putc(&spans, ',');
        }
        firstSpan = 0;
        sb_append(&spans, "{\"text\":");
        sb_json_str(&spans, text.data ? text.data : "");
        sb_append(&spans, ",\"bbox\":[");
        sb_printf(&spans, "%.2f,%.2f,%.2f,%.2f", spanBox.x0, spanBox.y0, spanBox.x1, spanBox.y1);
        sb_append(&spans, "],\"origin\":[");
        sb_printf(&spans, "%.2f,%.2f", ch->origin.x, ch->origin.y);
        sb_append(&spans, "],\"font\":");
        sb_json_str(&spans, fontName);
        sb_printf(&spans, ",\"size\":%.2f", size);
        int bold = font ? fz_font_is_bold(ctx, font) : 0;
        if (!bold) {
            bold = font_name_is_bold(fontName);
        }
        int mono = font ? fz_font_is_monospaced(ctx, font) : 0;
        if (!mono) {
            mono = font_name_is_mono(fontName);
        }
        sb_append(&spans, bold ? ",\"bold\":true" : ",\"bold\":false");
        sb_append(&spans, mono ? ",\"monospace\":true" : ",\"monospace\":false");
        sb_printf(&spans, ",\"color\":%u}", (unsigned)argb);
        sb_free(&text);
        ch = next;
    }
    sb_append(&spans, "]");

    sb_append(out, "{\"bbox\":[");
    sb_printf(out, "%.2f,%.2f,%.2f,%.2f", line->bbox.x0, line->bbox.y0, line->bbox.x1, line->bbox.y1);
    sb_append(out, "],\"text\":");
    sb_json_str(out, lineText.data ? lineText.data : "");
    sb_appendn(out, spans.data, spans.len);
    sb_append(out, "}");

    sb_free(&spans);
    sb_free(&lineText);
}

static void emit_page(sbuf *out, fz_context *ctx, fz_document *doc, int number, const fz_stext_options *opts) {
    fz_page *page = NULL;
    fz_stext_page *stext = NULL;
    fz_var(page);
    fz_var(stext);

    fz_try(ctx) {
        page = fz_load_page(ctx, doc, number);
        fz_rect bounds = fz_bound_page(ctx, page);
        stext = fz_new_stext_page_from_page(ctx, page, opts);

        sb_append(out, "{\"number\":");
        sb_printf(out, "%d", number + 1);
        sb_printf(out, ",\"width\":%.2f,\"height\":%.2f", bounds.x1 - bounds.x0, bounds.y1 - bounds.y0);
        sb_append(out, ",\"blocks\":[");
        int firstBlock = 1;
        for (fz_stext_block *block = stext->first_block; block; block = block->next) {
            if (block->type != FZ_STEXT_BLOCK_TEXT) {
                continue;
            }
            if (!firstBlock) {
                sb_putc(out, ',');
            }
            firstBlock = 0;
            sb_append(out, "{\"bbox\":[");
            sb_printf(out, "%.2f,%.2f,%.2f,%.2f", block->bbox.x0, block->bbox.y0, block->bbox.x1, block->bbox.y1);
            sb_append(out, "],\"lines\":[");
            int firstLine = 1;
            for (fz_stext_line *line = block->u.t.first_line; line; line = line->next) {
                if (!firstLine) {
                    sb_putc(out, ',');
                }
                firstLine = 0;
                emit_line(out, ctx, line);
            }
            sb_append(out, "]}");
        }
        sb_append(out, "]}");
    }
    fz_always(ctx) {
        if (stext) {
            fz_drop_stext_page(ctx, stext);
        }
        if (page) {
            fz_drop_page(ctx, page);
        }
    }
    fz_catch(ctx) {
        fz_rethrow(ctx);
    }
}

static char *dup_error(const char *msg) {
    if (!msg) {
        msg = "unknown mupdf error";
    }
    size_t n = strlen(msg) + 1;
    char *p = (char *)malloc(n);
    if (p) {
        memcpy(p, msg, n);
    }
    return p;
}

/* Keep MuPDF from writing diagnostics to stderr; errors are returned to Go. */
static void quiet_callback(void *user, const char *message) {
    (void)user;
    (void)message;
}

const char *mupdf_version_string(void) {
    return FZ_VERSION;
}

char *mupdf_extract_json(const char *path, int max_pages, char **err_out, size_t *out_len) {
    fz_context *ctx = NULL;
    fz_document *doc = NULL;
    fz_outline *outline = NULL;
    sbuf out;
    int failed = 0;
    sb_init(&out);

    if (err_out) {
        *err_out = NULL;
    }
    if (out_len) {
        *out_len = 0;
    }

    ctx = fz_new_context(NULL, NULL, FZ_STORE_UNLIMITED);
    if (!ctx) {
        if (err_out) {
            *err_out = dup_error("cannot create mupdf context");
        }
        return NULL;
    }
    fz_set_error_callback(ctx, quiet_callback, NULL);
    fz_set_warning_callback(ctx, quiet_callback, NULL);

    fz_var(doc);
    fz_var(outline);

    fz_try(ctx) {
        fz_register_document_handlers(ctx);
        doc = fz_open_document(ctx, path);
        if (!doc) {
            fz_throw(ctx, FZ_ERROR_GENERIC, "cannot open document");
        }
        outline = fz_load_outline(ctx, doc);
        int pageCount = fz_count_pages(ctx, doc);
        if (max_pages > 0 && pageCount > max_pages) {
            fz_throw(ctx, FZ_ERROR_GENERIC, "document has %d pages, exceeding limit of %d pages", pageCount, max_pages);
        }

        fz_stext_options opts;
        memset(&opts, 0, sizeof(opts));
        fz_init_stext_options(ctx, &opts);
        opts.flags = 0;

        sb_append(&out, "{\"page_count\":");
        sb_printf(&out, "%d", pageCount);
        sb_append(&out, ",\"outline\":[");
        int firstOutline = 1;
        emit_outline(&out, ctx, doc, outline, 1, &firstOutline);
        sb_append(&out, "],\"pages\":[");
        for (int i = 0; i < pageCount; i++) {
            if (i > 0) {
                sb_putc(&out, ',');
            }
            emit_page(&out, ctx, doc, i, &opts);
        }
        sb_append(&out, "]}");
    }
    fz_catch(ctx) {
        failed = 1;
        if (err_out) {
            *err_out = dup_error(fz_caught_message(ctx));
        }
    }

    if (outline) {
        fz_drop_outline(ctx, outline);
    }
    if (doc) {
        fz_drop_document(ctx, doc);
    }
    fz_drop_context(ctx);

    if (failed) {
        sb_free(&out);
        return NULL;
    }
    if (!out.data) {
        sb_append(&out, "");
    }
    if (out_len) {
        *out_len = out.len;
    }
    return out.data;
}
