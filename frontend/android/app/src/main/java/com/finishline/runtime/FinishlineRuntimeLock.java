package com.finishline.runtime;

/**
 * Serializes foreground JNI lifecycle operations with WorkManager
 * initialization, execution and shutdown in the same Android process.
 */
public final class FinishlineRuntimeLock {

    public static final Object LOCK = new Object();

    private FinishlineRuntimeLock() {
    }
}
