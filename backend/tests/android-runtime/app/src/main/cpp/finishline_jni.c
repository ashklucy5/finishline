
#include <jni.h>
#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>
#include <dlfcn.h>
#include <android/log.h>

#define TAG "FinishlineJNI"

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

static void *g_finishline_handle = NULL;

static FLVersionFn g_version = NULL;
static FLAddFn g_add = NULL;
static FLInitializeFn g_initialize = NULL;
static FLShutdownFn g_shutdown = NULL;
static FLRestorePortableFn g_restore_portable = NULL;

static void secure_zero(void *memory, size_t length) {
    volatile uint8_t *pointer = (volatile uint8_t *)memory;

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

    g_finishline_handle = dlopen(
        "libfinishline.so",
        RTLD_NOW | RTLD_LOCAL
    );

    if (g_finishline_handle == NULL) {

        __android_log_print(
            ANDROID_LOG_ERROR,
            TAG,
            "Go library loading failed: %s",
            dlerror()
        );

        return JNI_ERR;
    }

    g_version = (FLVersionFn)resolve_symbol("FLVersion");
    g_add = (FLAddFn)resolve_symbol("FLAdd");
    g_initialize = (FLInitializeFn)resolve_symbol("FLInitialize");
    g_shutdown = (FLShutdownFn)resolve_symbol("FLShutdown");

    g_restore_portable =
        (FLRestorePortableFn)resolve_symbol("FLRestorePortable");

    if (g_version == NULL ||
        g_add == NULL ||
        g_initialize == NULL ||
        g_shutdown == NULL ||
        g_restore_portable == NULL) {

        dlclose(g_finishline_handle);
        g_finishline_handle = NULL;

        g_version = NULL;
        g_add = NULL;
        g_initialize = NULL;
        g_shutdown = NULL;
        g_restore_portable = NULL;

        return JNI_ERR;
    }

    __android_log_print(
        ANDROID_LOG_INFO,
        TAG,
        "Go library loaded; all five exports resolved."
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

    return (jint)g_add((int32_t)a, (int32_t)b);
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

    jsize masterLength = (*env)->GetArrayLength(
        env,
        masterKey
    );

    jsize databaseLength = (*env)->GetArrayLength(
        env,
        databaseKey
    );

    if (masterLength != 32 || databaseLength != 32) {
        return -1;
    }

    const char *directory = (*env)->GetStringUTFChars(
        env,
        dataDirectory,
        NULL
    );

    if (directory == NULL) {
        return -1;
    }

    uint8_t masterBytes[32] = {0};
    uint8_t databaseBytes[32] = {0};

    (*env)->GetByteArrayRegion(
        env,
        masterKey,
        0,
        32,
        (jbyte *)masterBytes
    );

    (*env)->GetByteArrayRegion(
        env,
        databaseKey,
        0,
        32,
        (jbyte *)databaseBytes
    );

    if ((*env)->ExceptionCheck(env)) {

        secure_zero(masterBytes, sizeof(masterBytes));
        secure_zero(databaseBytes, sizeof(databaseBytes));

        (*env)->ReleaseStringUTFChars(
            env,
            dataDirectory,
            directory
        );

        return -1;
    }

    int32_t result = g_initialize(
        (char *)directory,
        masterBytes,
        sizeof(masterBytes),
        databaseBytes,
        sizeof(databaseBytes)
    );

    secure_zero(masterBytes, sizeof(masterBytes));
    secure_zero(databaseBytes, sizeof(databaseBytes));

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

// Restores an FLBKUP02 archive through the Go backup service.
//
// credentialKind:
// 1 = password
// 2 = recovery key
//
// The two output arrays must each contain exactly 32 bytes.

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

    if (credentialKind != 1 && credentialKind != 2) {
        return -1;
    }

    jsize credentialLength = (*env)->GetArrayLength(
        env,
        credential
    );

    jsize masterLength = (*env)->GetArrayLength(
        env,
        masterKeyOut
    );

    jsize databaseLength = (*env)->GetArrayLength(
        env,
        databaseKeyOut
    );

    if (credentialLength <= 0 ||
        credentialLength > 1024 ||
        masterLength != 32 ||
        databaseLength != 32) {
        return -1;
    }

    if ((*env)->GetStringUTFLength(env, archivePath) > 4096 ||
        (*env)->GetStringUTFLength(env, targetDirectory) > 4096) {
        return -1;
    }

    const char *archive = (*env)->GetStringUTFChars(
        env,
        archivePath,
        NULL
    );

    if (archive == NULL) {
        return -1;
    }

    const char *target = (*env)->GetStringUTFChars(
        env,
        targetDirectory,
        NULL
    );

    if (target == NULL) {
        (*env)->ReleaseStringUTFChars(
            env,
            archivePath,
            archive
        );

        return -1;
    }

    jbyte *credentialBytes = (*env)->GetByteArrayElements(
        env,
        credential,
        NULL
    );

    if (credentialBytes == NULL) {
        (*env)->ReleaseStringUTFChars(
            env,
            archivePath,
            archive
        );

        (*env)->ReleaseStringUTFChars(
            env,
            targetDirectory,
            target
        );

        return -1;
    }

    jbyte *masterBytes = (*env)->GetByteArrayElements(
        env,
        masterKeyOut,
        NULL
    );

    if (masterBytes == NULL) {
        (*env)->ReleaseByteArrayElements(
            env,
            credential,
            credentialBytes,
            JNI_ABORT
        );

        (*env)->ReleaseStringUTFChars(
            env,
            archivePath,
            archive
        );

        (*env)->ReleaseStringUTFChars(
            env,
            targetDirectory,
            target
        );

        return -1;
    }

    jbyte *databaseBytes = (*env)->GetByteArrayElements(
        env,
        databaseKeyOut,
        NULL
    );

    if (databaseBytes == NULL) {
        (*env)->ReleaseByteArrayElements(
            env,
            credential,
            credentialBytes,
            JNI_ABORT
        );

        (*env)->ReleaseByteArrayElements(
            env,
            masterKeyOut,
            masterBytes,
            JNI_ABORT
        );

        (*env)->ReleaseStringUTFChars(
            env,
            archivePath,
            archive
        );

        (*env)->ReleaseStringUTFChars(
            env,
            targetDirectory,
            target
        );

        return -1;
    }

    secure_zero(masterBytes, 32);
    secure_zero(databaseBytes, 32);

    int32_t result = g_restore_portable(
        (char *)archive,
        (char *)target,
        (uint8_t)credentialKind,
        (uint8_t *)credentialBytes,
        (size_t)credentialLength,
        (uint8_t *)masterBytes,
        (uint8_t *)databaseBytes
    );

    // Do not retain the recovery credential in the Java byte array.
    secure_zero(credentialBytes, (size_t)credentialLength);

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

    (*env)->ReleaseByteArrayElements(
        env,
        credential,
        credentialBytes,
        0
    );

    (*env)->ReleaseByteArrayElements(
        env,
        masterKeyOut,
        masterBytes,
        0
    );

    (*env)->ReleaseByteArrayElements(
        env,
        databaseKeyOut,
        databaseBytes,
        0
    );

    (*env)->ReleaseStringUTFChars(
        env,
        archivePath,
        archive
    );

    (*env)->ReleaseStringUTFChars(
        env,
        targetDirectory,
        target
    );

    return (jint)result;
}
