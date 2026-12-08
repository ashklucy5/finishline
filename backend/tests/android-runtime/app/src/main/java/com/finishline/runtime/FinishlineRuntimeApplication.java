
package com.finishline.runtime;

import android.app.Application;
import android.util.Log;

/**
 * Registers durable background recurrence scheduling.
 *
 * WorkManager owns Android background recurrence.
 * Immediate catch-up is requested by the foreground application
 * and after portable profile restoration.
 */
public final class FinishlineRuntimeApplication extends Application {

    private static final String TAG = "FinishlineRuntime";

    @Override
    public void onCreate() {
        super.onCreate();

        try {
            RecurrenceWorkScheduler.schedulePeriodic(this);

            Log.i(
                    TAG,
                    "ANDROID_RECURRENCE_WORKMANAGER_SCHEDULED=PASS"
            );

        } catch (RuntimeException error) {
            Log.e(
                    TAG,
                    "Could not register recurrence background work",
                    error
            );
        }
    }
}
