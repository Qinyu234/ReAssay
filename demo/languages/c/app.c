#include <ctype.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define TABLE_SIZE 128
#define WORD_SIZE 32

typedef struct {
    char word[WORD_SIZE];
    int count;
    int used;
} Entry;

typedef struct {
    Entry entries[TABLE_SIZE];
    int unique;
} Table;

static unsigned long hash_word(const char *word) {
    unsigned long hash = 5381;
    while (*word != '\0') {
        hash = ((hash << 5) + hash) + (unsigned char)*word;
        word++;
    }
    return hash;
}

static Entry *find_slot(Table *table, const char *word) {
    unsigned long start = hash_word(word) % TABLE_SIZE;
    for (unsigned long step = 0; step < TABLE_SIZE; step++) {
        unsigned long index = (start + step) % TABLE_SIZE;
        Entry *entry = &table->entries[index];
        if (!entry->used) {
            size_t length = strlen(word);
            if (length >= WORD_SIZE) {
                length = WORD_SIZE - 1;
            }
            memcpy(entry->word, word, length);
            entry->word[length] = '\0';
            entry->used = 1;
            table->unique++;
            return entry;
        }
        if (strcmp(entry->word, word) == 0) {
            return entry;
        }
    }
    return NULL;
}

static int compare_entries(const void *left, const void *right) {
    const Entry *a = (const Entry *)left;
    const Entry *b = (const Entry *)right;
    if (a->count != b->count) {
        return b->count - a->count;
    }
    return strcmp(a->word, b->word);
}

int main(void) {
    const char *text = "The quick brown fox jumps over the lazy dog the fox runs";
    Table table;
    memset(&table, 0, sizeof(table));
    char word[WORD_SIZE];
    int length = 0;
    int words = 0;
    for (const char *cursor = text;; cursor++) {
        if (isalpha((unsigned char)*cursor)) {
            if (length < WORD_SIZE - 1) {
                word[length] = (char)tolower((unsigned char)*cursor);
                length++;
            }
        } else {
            if (length > 0) {
                word[length] = '\0';
                Entry *entry = find_slot(&table, word);
                if (entry == NULL) {
                    fprintf(stderr, "hash table full\n");
                    return 1;
                }
                entry->count++;
                words++;
                length = 0;
            }
            if (*cursor == '\0') {
                break;
            }
        }
    }
    Entry ranked[TABLE_SIZE];
    int ranked_count = 0;
    for (int index = 0; index < TABLE_SIZE; index++) {
        if (table.entries[index].used) {
            ranked[ranked_count] = table.entries[index];
            ranked_count++;
        }
    }
    if (ranked_count == 0) {
        return 1;
    }
    qsort(ranked, (size_t)ranked_count, sizeof(Entry), compare_entries);
    printf("C_OK words=%d unique=%d top=%s:%d\n", words, table.unique, ranked[0].word, ranked[0].count);
    return 0;
}
