package com.finishline.runtime;

/** Native entry points used by bounded local background workers. */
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

    public static native int runMaintenanceOnce();

    public static native byte[] call(byte[] request);

    public static native int shutdownForWorker();
}
