#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sys/stat.h>
#include <sys/types.h>
#include <dirent.h>

#ifndef _POSIX_C_SOURCE
#define _POSIX_C_SOURCE 200809L
#endif

#define MAX_PATH 4096
#define MAX_LINE 65536

typedef struct {
    char root[MAX_PATH];
    char state[MAX_PATH];
} Workspace;

typedef enum {
    K_WRITE, K_EDIT, K_INSERT, K_APPEND, K_DELETE_PATH, K_RESTORE_PATH,
    K_COPY_PATH, K_MOVE_PATH, K_READ, K_LIST_DIR, K_STAT_PATH, K_STAT_BLOB
} Kind;

typedef struct {
    Kind kind;
    char path[MAX_PATH];
    char src[MAX_PATH];
    char dst[MAX_PATH];
    unsigned long from;
    unsigned long to;
    unsigned long after;
    unsigned char *content;
    size_t content_len;
} Command;

static int is_reserved(const char *stem) {
    if (strcmp(stem, "CON") == 0 || strcmp(stem, "PRN") == 0 ||
        strcmp(stem, "AUX") == 0 || strcmp(stem, "NUL") == 0) return 1;
    if (strlen(stem) == 4 && (strncmp(stem, "COM", 3) == 0 || strncmp(stem, "LPT", 3) == 0))
        if (stem[3] >= '1' && stem[3] <= '9') return 1;
    return 0;
}

int ws_resolve(Workspace *ws, const char *rel, char *out) {
    if (!rel || !*rel || rel[0] == '/') return -1;
    char relbuf[MAX_PATH];
    if (strlen(rel) >= MAX_PATH) return -1;
    strcpy(relbuf, rel);
    char norm[MAX_PATH] = "";
    char *rp = relbuf;
    char *part;
    while ((part = strtok_r(rp, "/", &rp)) != NULL) {
        if (strcmp(part, ".") == 0 || strcmp(part, "..") == 0 || part[0] == '\0') return -1;
        size_t plen = strlen(part);
        if (is_reserved(part) || part[plen - 1] == '.' || part[plen - 1] == ' ') return -1;
        if (strlen(norm) + plen + 2 >= MAX_PATH) return -1;
        strcat(norm, "/");
        strcat(norm, part);
    }
    snprintf(out, MAX_PATH, "%s%s", ws->root, norm);
    return 0;
}

static int ws_slurp(const char *path, unsigned char **buf, size_t *len) {
    FILE *f = fopen(path, "rb");
    if (!f) return -1;
    fseek(f, 0, SEEK_END);
    long sz = ftell(f);
    fseek(f, 0, SEEK_SET);
    unsigned char *b = malloc(sz > 0 ? (size_t)sz : 1);
    *len = fread(b, 1, (size_t)sz, f);
    fclose(f);
    *buf = b;
    return 0;
}

static int ws_spew(const char *path, const unsigned char *buf, size_t len) {
    FILE *f = fopen(path, "wb");
    if (!f) return -1;
    fwrite(buf, 1, len, f);
    fclose(f);
    return 0;
}

int ws_init(Workspace *ws, const char *root) {
    struct stat st;
    if (stat(root, &st) != 0) mkdir(root, 0755);
    realpath(root, ws->root);
    snprintf(ws->state, MAX_PATH, "%s.reassay", ws->root);
    mkdir(ws->state, 0755);
    char obj[MAX_PATH];
    snprintf(obj, MAX_PATH, "%s/objects", ws->state);
    mkdir(obj, 0755);
    return 0;
}

int ws_read_bytes(Workspace *ws, const char *rel, unsigned char **buf, size_t *len) {
    char out[MAX_PATH];
    if (ws_resolve(ws, rel, out) != 0) return -1;
    return ws_slurp(out, buf, len);
}

int ws_exists_file(Workspace *ws, const char *rel) {
    char out[MAX_PATH];
    if (ws_resolve(ws, rel, out) != 0) return 0;
    struct stat st;
    return (stat(out, &st) == 0 && S_ISREG(st.st_mode));
}

int ws_write_bytes(Workspace *ws, const char *rel, const unsigned char *buf, size_t len) {
    char out[MAX_PATH];
    if (ws_resolve(ws, rel, out) != 0) return -1;
    char dir[MAX_PATH];
    strncpy(dir, out, MAX_PATH - 1);
    char *slash = strrchr(dir, '/');
    if (slash) { *slash = '\0'; mkdir(dir, 0755); }
    return ws_spew(out, buf, len);
}

int ws_remove(Workspace *ws, const char *rel) {
    char out[MAX_PATH];
    if (ws_resolve(ws, rel, out) != 0) return -1;
    return unlink(out);
}

static void ws_object_path(Workspace *ws, const char *rel, char *out) {
    char safe[MAX_PATH];
    int j = 0;
    for (int i = 0; rel[i] && j < MAX_PATH - 1; i++)
        safe[j++] = (rel[i] == '/' || rel[i] == '\\') ? '_' : rel[i];
    safe[j] = '\0';
    snprintf(out, MAX_PATH, "%s/objects/%s", ws->state, safe);
}

static int ws_retain(Workspace *ws, const char *rel, const unsigned char *buf, size_t len) {
    char out[MAX_PATH];
    ws_object_path(ws, rel, out);
    char dir[MAX_PATH];
    strncpy(dir, out, MAX_PATH - 1);
    char *slash = strrchr(dir, '/');
    if (slash) { *slash = '\0'; mkdir(dir, 0755); }
    return ws_spew(out, buf, len);
}

static int ws_recall(Workspace *ws, const char *rel, unsigned char **buf, size_t *len) {
    char out[MAX_PATH];
    ws_object_path(ws, rel, out);
    if (access(out, F_OK) != 0) { *buf = NULL; *len = 0; return 0; }
    return ws_slurp(out, buf, len);
}

static int ws_release(Workspace *ws, const char *rel) {
    char out[MAX_PATH];
    ws_object_path(ws, rel, out);
    return unlink(out);
}

int ws_write(Workspace *ws, const char *rel, const unsigned char *buf, size_t len) {
    return ws_write_bytes(ws, rel, buf, len);
}

int ws_append(Workspace *ws, const char *rel, const unsigned char *buf, size_t len) {
    unsigned char *prior; size_t plen;
    if (ws_read_bytes(ws, rel, &prior, &plen) != 0) return -1;
    unsigned char *next = malloc(plen + len);
    memcpy(next, prior, plen);
    memcpy(next + plen, buf, len);
    int rc = ws_write_bytes(ws, rel, next, plen + len);
    free(prior); free(next);
    return rc;
}

static int split_lines(unsigned char *buf, size_t len, unsigned char *lines[], int max) {
    int count = 0;
    unsigned char *start = buf;
    for (size_t i = 0; i < len && count < max; i++) {
        if (buf[i] == '\n') {
            lines[count++] = start;
            *(&buf[i]) = '\0';
            start = &buf[i + 1];
        }
    }
    if (count < max) lines[count++] = start;
    return count;
}

int ws_edit(Workspace *ws, const char *rel, unsigned long from, unsigned long to,
            const unsigned char *buf, size_t len) {
    unsigned char *prior; size_t plen;
    if (ws_read_bytes(ws, rel, &prior, &plen) != 0) return -1;
    unsigned char *lines[MAX_LINE];
    int n = split_lines(prior, plen, lines, MAX_LINE);
    if (from < 1 || from > to || to > (unsigned long)n) { free(prior); return -1; }
    size_t cap = plen + len + n + 1;
    unsigned char *next = malloc(cap);
    size_t pos = 0;
    for (int i = 0; i < n; i++) {
        int idx = i + 1;
        if (idx >= (int)from && idx <= (int)to) {
            if (idx == (int)from) { memcpy(next + pos, buf, len); pos += len; }
            continue;
        }
        size_t llen = strlen((char *)lines[i]);
        memcpy(next + pos, lines[i], llen); pos += llen;
        if (idx < n) next[pos++] = '\n';
    }
    int rc = ws_write_bytes(ws, rel, next, pos);
    free(prior); free(next);
    return rc;
}

int ws_insert(Workspace *ws, const char *rel, unsigned long after,
              const unsigned char *buf, size_t len) {
    unsigned char *prior; size_t plen;
    if (ws_read_bytes(ws, rel, &prior, &plen) != 0) return -1;
    unsigned char *lines[MAX_LINE];
    int n = split_lines(prior, plen, lines, MAX_LINE);
    if (after > (unsigned long)n) { free(prior); return -1; }
    size_t cap = plen + len + n + 1;
    unsigned char *next = malloc(cap);
    size_t pos = 0;
    for (int i = 0; i < n; i++) {
        int idx = i;
        if (idx == (int)after) { memcpy(next + pos, buf, len); pos += len; }
        size_t llen = strlen((char *)lines[i]);
        memcpy(next + pos, lines[i], llen); pos += llen;
        if (idx < n) next[pos++] = '\n';
    }
    if (after == (unsigned long)n) { memcpy(next + pos, buf, len); pos += len; }
    int rc = ws_write_bytes(ws, rel, next, pos);
    free(prior); free(next);
    return rc;
}

int ws_delete_path(Workspace *ws, const char *rel) {
    unsigned char *prior; size_t plen;
    if (ws_read_bytes(ws, rel, &prior, &plen) != 0) return -1;
    if (ws_retain(ws, rel, prior, plen) != 0) { free(prior); return -1; }
    free(prior);
    return ws_remove(ws, rel);
}

int ws_restore_path(Workspace *ws, const char *rel) {
    if (ws_exists_file(ws, rel)) return -1;
    unsigned char *recalled; size_t rlen;
    if (ws_recall(ws, rel, &recalled, &rlen) != 0 || !recalled) return -1;
    int rc = ws_write_bytes(ws, rel, recalled, rlen);
    free(recalled);
    ws_release(ws, rel);
    return rc;
}

int ws_copy_path(Workspace *ws, const char *src, const char *dst) {
    unsigned char *data; size_t len;
    if (ws_read_bytes(ws, src, &data, &len) != 0) return -1;
    int rc = ws_write_bytes(ws, dst, data, len);
    free(data);
    return rc;
}

int ws_move_path(Workspace *ws, const char *src, const char *dst) {
    if (ws_exists_file(ws, dst)) return -1;
    unsigned char *data; size_t len;
    if (ws_read_bytes(ws, src, &data, &len) != 0) return -1;
    if (ws_write_bytes(ws, dst, data, len) != 0) { free(data); return -1; }
    free(data);
    return ws_remove(ws, src);
}

int ws_list_dir(Workspace *ws, const char *rel, char out[][MAX_PATH], int max) {
    char resolved[MAX_PATH];
    if (ws_resolve(ws, rel, resolved) != 0) return -1;
    DIR *d = opendir(resolved);
    if (!d) return -1;
    int count = 0;
    struct dirent *e;
    while ((e = readdir(d)) != NULL && count < max) {
        if (strcmp(e->d_name, ".") == 0 || strcmp(e->d_name, "..") == 0) continue;
        strncpy(out[count++], e->d_name, MAX_PATH - 1);
    }
    closedir(d);
    return count;
}

int ws_stat_blob(Workspace *ws, const char *rel, unsigned char *sha256_out) {
    unsigned char *data; size_t len;
    if (ws_read_bytes(ws, rel, &data, &len) != 0) return -1;
    snprintf((char *)sha256_out, 65, "len=%zu", len);
    free(data);
    return 0;
}

int ws_apply(Workspace *ws, Command *c) {
    switch (c->kind) {
        case K_WRITE:  return ws_write(ws, c->path, c->content, c->content_len);
        case K_APPEND: return ws_append(ws, c->path, c->content, c->content_len);
        case K_EDIT:   return ws_edit(ws, c->path, c->from, c->to, c->content, c->content_len);
        case K_INSERT: return ws_insert(ws, c->path, c->after, c->content, c->content_len);
        case K_DELETE_PATH: return ws_delete_path(ws, c->path);
        case K_RESTORE_PATH: return ws_restore_path(ws, c->path);
        case K_COPY_PATH: return ws_copy_path(ws, c->src, c->dst);
        case K_MOVE_PATH: return ws_move_path(ws, c->src, c->dst);
        default: return -1;
    }
}

int ws_inverse(Workspace *ws, Command *c, Command *out) {
    *out = *c;
    switch (c->kind) {
        case K_WRITE:
            if (ws_exists_file(ws, c->path)) {
                unsigned char *b; size_t l;
                if (ws_read_bytes(ws, c->path, &b, &l) != 0) return -1;
                out->content = b; out->content_len = l;
            } else {
                out->kind = K_DELETE_PATH; out->content = NULL; out->content_len = 0;
            }
            return 0;
        case K_EDIT: case K_INSERT: case K_APPEND: {
            unsigned char *b; size_t l;
            if (ws_read_bytes(ws, c->path, &b, &l) != 0) return -1;
            out->kind = K_WRITE; out->content = b; out->content_len = l;
            return 0;
        }
        case K_DELETE_PATH:
            if (!ws_exists_file(ws, c->path)) return -1;
            out->kind = K_RESTORE_PATH;
            return 0;
        case K_RESTORE_PATH:
            out->kind = K_DELETE_PATH;
            return 0;
        case K_COPY_PATH:
            if (ws_exists_file(ws, c->dst)) {
                unsigned char *b; size_t l;
                if (ws_read_bytes(ws, c->dst, &b, &l) != 0) return -1;
                out->kind = K_WRITE; strcpy(out->path, c->dst);
                out->content = b; out->content_len = l;
            } else {
                out->kind = K_DELETE_PATH; strcpy(out->path, c->dst);
            }
            return 0;
        case K_MOVE_PATH:
            out->kind = K_MOVE_PATH; strcpy(out->src, c->dst); strcpy(out->dst, c->src);
            return 0;
        default:
            return -1;
    }
}
