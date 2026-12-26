#include <jni.h>
#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>
#include <dlfcn.h>
#include <android/log.h>

#define TAG "FinishlineJNI"

#define MAX_REQUEST_BYTES (1024u * 1024u)
#define MAX_RESPONSE_BYTES (4u * 1024u * 1024u)

typedef uint32_t (*FLVersionFn)(void);

typedef int32_t (*FLAddFn)(int32_t, int32_t);

typedef int32_t (*FLInitializeFn)(
    char *,
    uint8_t *,
    size_t,
    uint8_t *,
    size_t
);

typedef int32_t (*FLShutdownFn)(void);

typedef int32_t (*FLRestorePortableFn)(
    char *,
    char *,
    uint8_t,
    uint8_t *,
    size_t,
    uint8_t *,
    uint8_t *
);

typedef int32_t (*FLDispatchCallFn)(
    uint8_t *,
    size_t,
    uint8_t **,
    size_t *
);

typedef void (*FLDispatchFreeFn)(uint8_t *);

static void *g_finishline_handle = NULL;

static FLVersionFn g_version = NULL;
static FLAddFn g_add = NULL;
static FLInitializeFn g_initialize = NULL;
static FLShutdownFn g_shutdown = NULL;
static FLRestorePortableFn g_restore_portable = NULL;
static FLDispatchCallFn g_dispatch_call = NULL;
static FLDispatchFreeFn g_dispatch_free = NULL;

static void secure_zero(void *memory, size_t length) {
    volatile uint8_t *pointer =
        (volatile uint8_t *)memory;

    while (length-- > 0) {
        *pointer++ = 0;
    }
}

static void *resolve_symbol(const char *name) {
    dlerror();

    void *symbol = dlsym(
        g_finishline_handle,
        name
    );

    const char *error = dlerror();

    if (error != NULL || symbol == NULL) {
        __android_log_print(
            ANDROID_LOG_ERROR,
            TAG,
            "%s lookup failed: %s",
            name,
            error ? error : "symbol missing"
        );

        return NULL;
    }

    return symbol;
}

JNIEXPORT jint JNICALL JNI_OnLoad(
    JavaVM *vm,
    void *reserved
) {
    (void)vm;
    (void)reserved;

    if (g_finishline_handle == NULL) {
        g_finishline_handle = dlopen(
            "libfinishline.so",
            RTLD_NOW | RTLD_LOCAL
        );
    }

    if (g_finishline_handle == NULL) {
        const char *error = dlerror();

        __android_log_print(
            ANDROID_LOG_ERROR,
            TAG,
            "Go library loading failed: %s",
            error ? error : "unknown error"
        );

        return JNI_ERR;
    }

    g_version =
        (FLVersionFn)resolve_symbol("FLVersion");

    g_add =
        (FLAddFn)resolve_symbol("FLAdd");

    g_initialize =
        (FLInitializeFn)resolve_symbol("FLInitialize");

    g_shutdown =
        (FLShutdownFn)resolve_symbol("FLShutdown");

    g_restore_portable =
        (FLRestorePortableFn)
            resolve_symbol("FLRestorePortable");

    g_dispatch_call =
        (FLDispatchCallFn)resolve_symbol("FLCall");

    g_dispatch_free =
        (FLDispatchFreeFn)resolve_symbol("FLFree");

    if (g_version == NULL ||
        g_add == NULL ||
        g_initialize == NULL ||
        g_shutdown == NULL ||
        g_restore_portable == NULL ||
        g_dispatch_call == NULL ||
        g_dispatch_free == NULL) {

        /*
         * Keep the Go shared library loaded for the
         * lifetime of the process.
         */

        g_version = NULL;
        g_add = NULL;
        g_initialize = NULL;
        g_shutdown = NULL;
        g_restore_portable = NULL;
        g_dispatch_call = NULL;
        g_dispatch_free = NULL;

        return JNI_ERR;
    }

    __android_log_print(
        ANDROID_LOG_INFO,
        TAG,
        "Go library loaded; all seven exports resolved."
    );

    return JNI_VERSION_1_6;
}

JNIEXPORT jint JNICALL
Java_com_finishline_runtime_MainActivity_nativeVersion(
    JNIEnv *env,
    jclass clazz
) {
    (void)env;
    (void)clazz;

    if (g_version == NULL) {
        return -1;
    }

    return (jint)g_version();
}

JNIEXPORT jint JNICALL
Java_com_finishline_runtime_MainActivity_nativeAdd(
    JNIEnv *env,
    jclass clazz,
    jint a,
    jint b
) {
    (void)env;
    (void)clazz;

    if (g_add == NULL) {
        return -1;
    }

    return (jint)g_add(
        (int32_t)a,
        (int32_t)b
    );
}

JNIEXPORT jint JNICALL
Java_com_finishline_runtime_MainActivity_nativeInitialize(
    JNIEnv *env,
    jclass clazz,
    jstring dataDirectory,
    jbyteArray masterKey,
    jbyteArray databaseKey
) {
    (void)clazz;

    if (g_initialize == NULL ||
        dataDirectory == NULL ||
        masterKey == NULL ||
        databaseKey == NULL) {
        return -1;
    }

    jsize masterLength =
        (*env)->GetArrayLength(env, masterKey);

    jsize databaseLength =
        (*env)->GetArrayLength(env, databaseKey);

    if (masterLength != 32 ||
        databaseLength != 32) {
        return -1;
    }

    const char *directory =
        (*env)->GetStringUTFChars(
            env,
            dataDirectory,
            NULL
        );

    if (directory == NULL) {
        return -1;
    }

    uint8_t masterBytes[32] = {0};
    uint8_t databaseBytes[32] = {0};

    int32_t result = -1;

    (*env)->GetByteArrayRegion(
        env,
        masterKey,
        0,
        32,
        (jbyte *)masterBytes
    );

    if (!(*env)->ExceptionCheck(env)) {
        (*env)->GetByteArrayRegion(
            env,
            databaseKey,
            0,
            32,
            (jbyte *)databaseBytes
        );
    }

    if (!(*env)->ExceptionCheck(env)) {
        result = g_initialize(
            (char *)directory,
            masterBytes,
            sizeof(masterBytes),
            databaseBytes,
            sizeof(databaseBytes)
        );
    }

    secure_zero(
        masterBytes,
        sizeof(masterBytes)
    );

    secure_zero(
        databaseBytes,
        sizeof(databaseBytes)
    );

    (*env)->ReleaseStringUTFChars(
        env,
        dataDirectory,
        directory
    );

    return (jint)result;
}

JNIEXPORT jint JNICALL
Java_com_finishline_runtime_MainActivity_nativeShutdown(
    JNIEnv *env,
    jclass clazz
) {
    (void)env;
    (void)clazz;

    if (g_shutdown == NULL) {
        return -1;
    }

    return (jint)g_shutdown();
}

/*
 * Restores an FLBKUP02 archive through the Go backup service.
 *
 * credentialKind:
 * 1 = password
 * 2 = recovery key
 *
 * Both output arrays must contain exactly 32 bytes.
 */
JNIEXPORT jint JNICALL
Java_com_finishline_runtime_MainActivity_nativeRestorePortable(
    JNIEnv *env,
    jclass clazz,
    jstring archivePath,
    jstring targetDirectory,
    jint credentialKind,
    jbyteArray credential,
    jbyteArray masterKeyOut,
    jbyteArray databaseKeyOut
) {
    (void)clazz;

    if (g_restore_portable == NULL ||
        archivePath == NULL ||
        targetDirectory == NULL ||
        credential == NULL ||
        masterKeyOut == NULL ||
        databaseKeyOut == NULL) {
        return -1;
    }

    if (credentialKind != 1 &&
        credentialKind != 2) {
        return -1;
    }

    jsize credentialLength =
        (*env)->GetArrayLength(env, credential);

    jsize masterLength =
        (*env)->GetArrayLength(env, masterKeyOut);

    jsize databaseLength =
        (*env)->GetArrayLength(env, databaseKeyOut);

    if (credentialLength <= 0 ||
        credentialLength > 1024 ||
        masterLength != 32 ||
        databaseLength != 32) {
        return -1;
    }

    if ((*env)->GetStringUTFLength(
            env,
            archivePath
        ) > 4096 ||
        (*env)->GetStringUTFLength(
            env,
            targetDirectory
        ) > 4096) {
        return -1;
    }

    const char *archive = NULL;
    const char *target = NULL;

    jbyte *credentialBytes = NULL;
    jbyte *masterBytes = NULL;
    jbyte *databaseBytes = NULL;

    int32_t result = -1;
    int restoreAttempted = 0;

    archive = (*env)->GetStringUTFChars(
        env,
        archivePath,
        NULL
    );

    if (archive == NULL) {
        goto cleanup;
    }

    target = (*env)->GetStringUTFChars(
        env,
        targetDirectory,
        NULL
    );

    if (target == NULL) {
        goto cleanup;
    }

    credentialBytes = (*env)->GetByteArrayElements(
        env,
        credential,
        NULL
    );

    if (credentialBytes == NULL) {
        goto cleanup;
    }

    masterBytes = (*env)->GetByteArrayElements(
        env,
        masterKeyOut,
        NULL
    );

    if (masterBytes == NULL) {
        goto cleanup;
    }

    databaseBytes = (*env)->GetByteArrayElements(
        env,
        databaseKeyOut,
        NULL
    );

    if (databaseBytes == NULL) {
        goto cleanup;
    }

    secure_zero(masterBytes, 32);
    secure_zero(databaseBytes, 32);

    restoreAttempted = 1;

    result = g_restore_portable(
        (char *)archive,
        (char *)target,
        (uint8_t)credentialKind,
        (uint8_t *)credentialBytes,
        (size_t)credentialLength,
        (uint8_t *)masterBytes,
        (uint8_t *)databaseBytes
    );

    secure_zero(
        credentialBytes,
        (size_t)credentialLength
    );

    if (result != 0) {
        secure_zero(masterBytes, 32);
        secure_zero(databaseBytes, 32);

        __android_log_print(
            ANDROID_LOG_ERROR,
            TAG,
            "Portable restore failed with status %d",
            result
        );
    }

cleanup:

    if (credentialBytes != NULL) {
        (*env)->ReleaseByteArrayElements(
            env,
            credential,
            credentialBytes,
            restoreAttempted ? 0 : JNI_ABORT
        );
    }

    if (masterBytes != NULL) {
        (*env)->ReleaseByteArrayElements(
            env,
            masterKeyOut,
            masterBytes,
            restoreAttempted ? 0 : JNI_ABORT
        );
    }

    if (databaseBytes != NULL) {
        (*env)->ReleaseByteArrayElements(
            env,
            databaseKeyOut,
            databaseBytes,
            restoreAttempted ? 0 : JNI_ABORT
        );
    }

    if (archive != NULL) {
        (*env)->ReleaseStringUTFChars(
            env,
            archivePath,
            archive
        );
    }

    if (target != NULL) {
        (*env)->ReleaseStringUTFChars(
            env,
            targetDirectory,
            target
        );
    }

    return (jint)result;
}

/*
 * Shared JSON dispatcher boundary.
 *
 * Go owns the response allocation. Java receives
 * a separate byte array. FLFree releases the
 * native allocation exactly once.
 */
static jbyteArray dispatch_request(
    JNIEnv *env,
    jbyteArray request
) {
    if (request == NULL ||
        g_dispatch_call == NULL ||
        g_dispatch_free == NULL) {
        return NULL;
    }

    jsize length =
        (*env)->GetArrayLength(env, request);

    if (length <= 0 ||
        (size_t)length > MAX_REQUEST_BYTES) {
        return NULL;
    }

    jbyte *input = (*env)->GetByteArrayElements(
        env,
        request,
        NULL
    );

    if (input == NULL) {
        return NULL;
    }

    uint8_t *output = NULL;
    size_t output_length = 0;

    int32_t status = g_dispatch_call(
        (uint8_t *)input,
        (size_t)length,
        &output,
        &output_length
    );

    (*env)->ReleaseByteArrayElements(
        env,
        request,
        input,
        JNI_ABORT
    );

    if (status != 0 ||
        output == NULL ||
        output_length == 0 ||
        output_length > MAX_RESPONSE_BYTES) {

        if (output != NULL) {
            g_dispatch_free(output);
        }

        return NULL;
    }

    jbyteArray result = (*env)->NewByteArray(
        env,
        (jsize)output_length
    );

    if (result != NULL) {
        (*env)->SetByteArrayRegion(
            env,
            result,
            0,
            (jsize)output_length,
            (const jbyte *)output
        );
    }

    g_dispatch_free(output);

    if ((*env)->ExceptionCheck(env)) {
        return NULL;
    }

    return result;
}

JNIEXPORT jbyteArray JNICALL
Java_com_finishline_runtime_NativeDispatchSmoke_nativeCall(
    JNIEnv *env,
    jclass clazz,
    jbyteArray request
) {
    (void)clazz;

    return dispatch_request(env, request);
}

JNIEXPORT jbyteArray JNICALL
Java_com_finishline_runtime_FinishlineNative_call(
    JNIEnv *env,
    jclass clazz,
    jbyteArray request
) {
    (void)clazz;

    return dispatch_request(env, request);
}
