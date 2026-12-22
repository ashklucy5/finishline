
package com.finishline.runtime;

import android.content.Context;

import androidx.work.BackoffPolicy;
import androidx.work.ExistingPeriodicWorkPolicy;
import androidx.work.ExistingWorkPolicy;
import androidx.work.OneTimeWorkRequest;
import androidx.work.PeriodicWorkRequest;
import androidx.work.WorkManager;

import java.util.concurrent.TimeUnit;

/** Schedules durable Android background recurrence checks. */
public final class RecurrenceWorkScheduler {

    private static final String PERIODIC_WORK_NAME =
            "finishline-recurrence-periodic-v1";

    private static final String IMMEDIATE_WORK_NAME =
            "finishline-recurrence-immediate-v1";

    private static final long PERIODIC_INTERVAL_MINUTES = 15;

    private RecurrenceWorkScheduler() {
    }

    /** Registers the persistent periodic request. Safe on every process start. */
    public static void schedulePeriodic(Context context) {
        if (context == null) {
            throw new IllegalArgumentException("Android context is required");
        }

        WorkManager workManager = WorkManager.getInstance(
                context.getApplicationContext()
        );

        PeriodicWorkRequest periodicRequest =
                new PeriodicWorkRequest.Builder(
                        RecurrenceWorker.class,
                        PERIODIC_INTERVAL_MINUTES,
                        TimeUnit.MINUTES
                )
                        .setBackoffCriteria(
                                BackoffPolicy.EXPONENTIAL,
                                30,
                                TimeUnit.SECONDS
                        )
                        .build();

        workManager.enqueueUniquePeriodicWork(
                PERIODIC_WORK_NAME,
                ExistingPeriodicWorkPolicy.KEEP,
                periodicRequest
        );
    }

    /** Requests an immediate catch-up pass when the user opens FINISHLINE. */
    public static void enqueueImmediate(Context context) {
        if (context == null) {
            throw new IllegalArgumentException("Android context is required");
        }

        WorkManager workManager = WorkManager.getInstance(
                context.getApplicationContext()
        );

        OneTimeWorkRequest immediateRequest =
                new OneTimeWorkRequest.Builder(RecurrenceWorker.class)
                        .setBackoffCriteria(
                                BackoffPolicy.EXPONENTIAL,
                                30,
                                TimeUnit.SECONDS
                        )
                        .build();

        workManager.enqueueUniqueWork(
                IMMEDIATE_WORK_NAME,
                ExistingWorkPolicy.KEEP,
                immediateRequest
        );
    }
}
