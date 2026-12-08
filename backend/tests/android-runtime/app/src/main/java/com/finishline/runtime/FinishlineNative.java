
package com.finishline.runtime;

/** JNI entry points used by a bounded Android WorkManager execution. */
public final class FinishlineNative {

    static {
        System.loadLibrary("finishline_jni");
    }

    private FinishlineNative() {
    }

    public static native int initializeForWorker(
            String dataDirectory,
            byte[] masterKey,
            byte[] databaseKey
    );

    public static native int runRecurrenceOnce();

    public static native int shutdownForWorker();
}
