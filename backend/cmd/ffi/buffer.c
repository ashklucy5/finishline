#include <stddef.h>
#include <stdint.h>
#include <stdlib.h>

typedef struct {
    size_t length;
    uint8_t data[];
} fl_owned_buffer;

void *fl_buffer_allocate(size_t length) {
    const size_t header = offsetof(fl_owned_buffer, data);

    if (length == 0 || length > SIZE_MAX - header) {
        return NULL;
    }

    fl_owned_buffer *buffer = malloc(header + length);

    if (buffer == NULL) {
        return NULL;
    }

    buffer->length = length;

    return buffer->data;
}

void fl_buffer_release(void *data) {
    if (data == NULL) {
        return;
    }

    fl_owned_buffer *buffer =
        (fl_owned_buffer *)(
            (uint8_t *)data -
            offsetof(fl_owned_buffer, data)
        );

    volatile uint8_t *bytes = buffer->data;
    size_t length = buffer->length;

    while (length-- > 0) {
        *bytes++ = 0;
    }

    buffer->length = 0;

    free(buffer);
}
