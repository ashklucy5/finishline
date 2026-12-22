
#include <jni.h>
#include <stdint.h>
#include <stddef.h>
#include <dlfcn.h>
#include <android/log.h>

#define TAG "FinishlineRecurrenceJNI"
#define KEY_LENGTH 32

typedef int32_t (*FLInitializeForWorkerFn)(
    char *,
    uint8_t *,
    size_t,
    uint8_t *,
    size_t
);

typedef int32_t (*FLRunRecurrenceOnceFn)(void);
typedef int32_t (*FLShutdownForWorkerFn)(void);

static void *g_recurrence_handle = NULL;
static FLInitializeForWorkerFn g_initialize_for_worker = NULL;
static FLRunRecurrenceOnceFn g_run_recurrence_once = NULL;
static FLShutdownForWorkerFn g_shutdown_for_worker = NULL;

static void secure_zero(void *memory, size_t length) {
    volatile uint8_t *pointer = (volatile uint8_t *)memory;

    while (length-- > 0) {
        *pointer++ = 0;
    }
}

static void *resolve_recurrence_symbol(const char *name) {
    dlerror();

    void *symbol = dlsym(g_recurrence_handle, name);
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

static int ensure_recurrence_exports(void) {
    if (g_recurrence_handle != NULL &&
        g_initialize_for_worker != NULL &&
        g_run_recurrence_once != NULL &&
        g_shutdown_for_worker != NULL) {
        return 1;
    }

    g_recurrence_handle = dlopen(
        "libfinishline.so",
        RTLD_NOW | RTLD_LOCAL
    );

    if (g_recurrence_handle == NULL) {
        __android_log_print(
            ANDROID_LOG_ERROR,
            TAG,
            "Go library loading failed: %s",
            dlerror()
        );
        return 0;
    }

    g_initialize_for_worker = (FLInitializeForWorkerFn)
        resolve_recurrence_symbol("FLInitializeForWorker");

    g_run_recurrence_once = (FLRunRecurrenceOnceFn)
        resolve_recurrence_symbol("FLRunRecurrenceOnce");

    g_shutdown_for_worker = (FLShutdownForWorkerFn)
        resolve_recurrence_symbol("FLShutdownForWorker");

    if (g_initialize_for_worker == NULL ||
        g_run_recurrence_once == NULL ||
        g_shutdown_for_worker == NULL) {

        dlclose(g_recurrence_handle);
        g_recurrence_handle = NULL;

        g_initialize_for_worker = NULL;
        g_run_recurrence_once = NULL;
        g_shutdown_for_worker = NULL;

        return 0;
    }

    __android_log_print(
        ANDROID_LOG_INFO,
        TAG,
        "Recurrence worker Go exports resolved."
    );

    return 1;
}

JNIEXPORT jint JNICALL
Java_com_finishline_runtime_FinishlineNative_initializeForWorker(
    JNIEnv *env,
    jclass clazz,
    jstring dataDirectory,
    jbyteArray masterKey,
    jbyteArray databaseKey
) {
    (void)clazz;

    if (!ensure_recurrence_exports() ||
        dataDirectory == NULL ||
        masterKey == NULL ||
        databaseKey == NULL) {
        return -1;
    }

    jsize masterLength = (*env)->GetArrayLength(env, masterKey);
    jsize databaseLength = (*env)->GetArrayLength(env, databaseKey);

    if (masterLength != KEY_LENGTH ||
        databaseLength != KEY_LENGTH) {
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

    uint8_t masterBytes[KEY_LENGTH] = {0};
    uint8_t databaseBytes[KEY_LENGTH] = {0};

    (*env)->GetByteArrayRegion(
        env,
        masterKey,
        0,
        KEY_LENGTH,
        (jbyte *)masterBytes
    );

    (*env)->GetByteArrayRegion(
        env,
        databaseKey,
        0,
        KEY_LENGTH,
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

    int32_t result = g_initialize_for_worker(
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
Java_com_finishline_runtime_FinishlineNative_runRecurrenceOnce(
    JNIEnv *env,
    jclass clazz
) {
    (void)env;
    (void)clazz;

    if (!ensure_recurrence_exports()) {
        return -1;
    }

    return (jint)g_run_recurrence_once();
}

JNIEXPORT jint JNICALL
Java_com_finishline_runtime_FinishlineNative_shutdownForWorker(
    JNIEnv *env,
    jclass clazz
) {
    (void)env;
    (void)clazz;

    if (!ensure_recurrence_exports()) {
        return -1;
    }

    return (jint)g_shutdown_for_worker();
}

typedef int32_t (*FLRunMaintenanceOnceFn)(void);

JNIEXPORT jint JNICALL
Java_com_finishline_runtime_FinishlineNative_runMaintenanceOnce(
    JNIEnv *env,
    jclass clazz
) {
    (void)env;
    (void)clazz;

    if (!ensure_recurrence_exports()) {
        return -1;
    }

    FLRunMaintenanceOnceFn run_maintenance =
        (FLRunMaintenanceOnceFn)
            resolve_recurrence_symbol("FLRunMaintenanceOnce");

    if (run_maintenance == NULL) {
        return -1;
    }

    return (jint)run_maintenance();
}
