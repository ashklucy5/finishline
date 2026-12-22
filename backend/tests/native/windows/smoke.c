#include <windows.h>
#include <stdint.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <wchar.h>

typedef uint32_t (__cdecl *FLVersionFn)(void);

typedef int32_t (__cdecl *FLInitializeWindowsFn)(
    uint8_t *,
    size_t
);

typedef int32_t (__cdecl *FLCallFn)(
    uint8_t *,
    size_t,
    uint8_t **,
    size_t *
);

typedef void (__cdecl *FLFreeFn)(uint8_t *);

typedef int32_t (__cdecl *FLCancelFn)(
    uint8_t *,
    size_t
);

typedef int32_t (__cdecl *FLShutdownFn)(void);

static FLCallFn fl_call = NULL;
static FLFreeFn fl_free = NULL;

static char *utf8_path(const wchar_t *value) {
    int size = WideCharToMultiByte(
        CP_UTF8,
        WC_ERR_INVALID_CHARS,
        value,
        -1,
        NULL,
        0,
        NULL,
        NULL
    );

    if (size <= 0) {
        return NULL;
    }

    char *result = malloc((size_t)size);

    if (result == NULL) {
        return NULL;
    }

    if (!WideCharToMultiByte(
            CP_UTF8,
            WC_ERR_INVALID_CHARS,
            value,
            -1,
            result,
            size,
            NULL,
            NULL
        )) {
        free(result);
        return NULL;
    }

    return result;
}

static char *call_json(const char *request) {
    uint8_t *response = NULL;
    size_t length = 0;

    int32_t status = fl_call(
        (uint8_t *)request,
        strlen(request),
        &response,
        &length
    );

    if (status != 0 ||
        response == NULL ||
        length == 0 ||
        length > 4u * 1024u * 1024u) {
        if (response != NULL) {
            fl_free(response);
        }

        return NULL;
    }

    char *copy = malloc(length + 1);

    if (copy == NULL) {
        fl_free(response);
        return NULL;
    }

    memcpy(copy, response, length);
    copy[length] = '\0';

    fl_free(response);

    return copy;
}

static int expect_json(
    const char *request,
    const char *expected
) {
    char *response = call_json(request);

    if (response == NULL) {
        return 0;
    }

    int passed = strstr(response, expected) != NULL;

    if (!passed) {
        fprintf(
            stderr,
            "Expected response marker was missing.\n"
        );
    }

    free(response);

    return passed;
}

static DWORD WINAPI concurrent_calls(void *parameter) {
    (void)parameter;

    char request[256];

    for (unsigned int i = 0; i < 100; i++) {
        snprintf(
            request,
            sizeof(request),
            "{\"version\":1,"
            "\"request_id\":\"thread-%lu-%u\","
            "\"action\":\"api.describe\","
            "\"params\":{}}",
            (unsigned long)GetCurrentThreadId(),
            i
        );

        char *response = call_json(request);

        if (response == NULL) {
            return 1;
        }

        int accepted =
            strstr(response, "\"ok\":true") != NULL ||
            strstr(response, "\"code\":\"closed\"") != NULL ||
            strstr(response, "\"code\":\"unavailable\"") != NULL;

        free(response);

        if (!accepted) {
            return 2;
        }
    }

    return 0;
}

int wmain(int argc, wchar_t **argv) {
    if (argc != 3) {
        fprintf(
            stderr,
            "Usage: ffi-smoke.exe DLL_PATH TEST_DATA_DIR\n"
        );

        return 1;
    }

    HMODULE library = LoadLibraryW(argv[1]);

    if (library == NULL) {
        fprintf(stderr, "DLL load failed.\n");
        return 2;
    }

    FLVersionFn version =
        (FLVersionFn)GetProcAddress(
            library,
            "FLVersion"
        );

    FLInitializeWindowsFn initialize =
        (FLInitializeWindowsFn)GetProcAddress(
            library,
            "FLInitializeWindows"
        );

    fl_call =
        (FLCallFn)GetProcAddress(
            library,
            "FLCall"
        );

    fl_free =
        (FLFreeFn)GetProcAddress(
            library,
            "FLFree"
        );

    FLCancelFn cancel =
        (FLCancelFn)GetProcAddress(
            library,
            "FLCancel"
        );

    FLShutdownFn shutdown =
        (FLShutdownFn)GetProcAddress(
            library,
            "FLShutdown"
        );

    if (!version ||
        !initialize ||
        !fl_call ||
        !fl_free ||
        !cancel ||
        !shutdown) {
        fprintf(stderr, "Required exports missing.\n");
        return 3;
    }

    if (version() != 1) {
        return 4;
    }

    printf("NATIVE_EXPORTS=PASS\n");

    const char *describe =
        "{\"version\":1,"
        "\"request_id\":\"describe\","
        "\"action\":\"api.describe\","
        "\"params\":{}}";

    if (!expect_json(
            describe,
            "\"code\":\"unavailable\""
        )) {
        return 5;
    }

    char *directory = utf8_path(argv[2]);

    if (directory == NULL) {
        return 6;
    }

    if (initialize(
            (uint8_t *)directory,
            strlen(directory)
        ) != 0) {
        free(directory);
        return 7;
    }

    if (initialize(
            (uint8_t *)directory,
            strlen(directory)
        ) != 0) {
        shutdown();
        free(directory);
        return 8;
    }

    printf("NATIVE_INITIALIZATION=PASS\n");
    printf("REPEATED_INITIALIZATION=PASS\n");

    if (!expect_json(
            describe,
            "\"protocol_version\":1"
        )) {
        shutdown();
        free(directory);
        return 9;
    }

    if (!expect_json(
            describe,
            "\"capture.analyze\""
        )) {
        shutdown();
        free(directory);
        return 10;
    }

    if (!expect_json(
            "{",
            "\"code\":\"invalid_argument\""
        )) {
        shutdown();
        free(directory);
        return 11;
    }

    printf("NATIVE_JSON_DISPATCH=PASS\n");
    printf("NATIVE_INVALID_JSON=PASS\n");

    uint8_t *oversized_response = NULL;
    size_t oversized_length = 0;
    uint8_t unused = 0;

    if (fl_call(
            &unused,
            1024u * 1024u + 1u,
            &oversized_response,
            &oversized_length
        ) != 0 ||
        oversized_response == NULL ||
        oversized_length == 0) {
        shutdown();
        free(directory);
        return 12;
    }

    fl_free(oversized_response);

    for (int i = 0; i < 1000; i++) {
        if (!expect_json(
                describe,
                "\"ok\":true"
            )) {
            shutdown();
            free(directory);
            return 13;
        }
    }

    fl_free(NULL);

    printf("NATIVE_BUFFER_LIFECYCLE=PASS iterations=1000\n");

    const char *create =
        "{\"version\":1,"
        "\"request_id\":\"capture-create\","
        "\"action\":\"capture.create\","
        "\"params\":{"
        "\"raw_text\":\"Native FFI persistence sample\","
        "\"source\":\"manual\""
        "}}";

    if (!expect_json(
            create,
            "\"ok\":true"
        )) {
        shutdown();
        free(directory);
        return 14;
    }

    if (cancel(
            (uint8_t *)"missing-request",
            strlen("missing-request")
        ) != 0) {
        shutdown();
        free(directory);
        return 15;
    }

    HANDLE threads[4];
    unsigned int created_threads = 0;

    for (unsigned int i = 0; i < 4; i++) {
        threads[i] = CreateThread(
            NULL,
            0,
            concurrent_calls,
            NULL,
            0,
            NULL
        );

        if (threads[i] == NULL) {
            break;
        }

        created_threads++;
    }

    int32_t shutdown_status = shutdown();
    int threads_passed = created_threads == 4;

    for (unsigned int i = 0; i < created_threads; i++) {
        if (WaitForSingleObject(
                threads[i],
                INFINITE
            ) != WAIT_OBJECT_0) {
            threads_passed = 0;
        }

        DWORD thread_result = 0;

        if (!GetExitCodeThread(
                threads[i],
                &thread_result
            ) ||
            thread_result != 0) {
            threads_passed = 0;
        }

        CloseHandle(threads[i]);
    }

    if (!threads_passed ||
        shutdown_status != 0) {
        free(directory);
        return 16;
    }

    printf("NATIVE_CONCURRENT_SHUTDOWN=PASS\n");

    if (!expect_json(
            describe,
            "\"code\":\"unavailable\""
        )) {
        free(directory);
        return 17;
    }

    if (initialize(
            (uint8_t *)directory,
            strlen(directory)
        ) != 0) {
        free(directory);
        return 18;
    }

    if (!expect_json(
            "{\"version\":1,"
            "\"request_id\":\"capture-list\","
            "\"action\":\"capture.list\","
            "\"params\":{\"limit\":20}}",
            "Native FFI persistence sample"
        )) {
        shutdown();
        free(directory);
        return 19;
    }

    printf("NATIVE_PERSISTENCE_AFTER_REOPEN=PASS\n");

    if (shutdown() != 0 ||
        shutdown() != 0) {
        free(directory);
        return 20;
    }

    free(directory);

    printf("NATIVE_REPEATED_SHUTDOWN=PASS\n");
    printf("WINDOWS_NATIVE_ACCEPTANCE=PASS\n");

    /*
     * Do not unload the Go shared library explicitly.
     * The test process exits after orderly runtime shutdown.
     */
    return 0;
}
