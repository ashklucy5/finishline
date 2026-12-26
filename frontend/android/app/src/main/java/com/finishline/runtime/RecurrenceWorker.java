package com.finishline.runtime;

import android.content.Context;
import android.util.Log;

import androidx.annotation.NonNull;
import androidx.work.Worker;
import androidx.work.WorkerParameters;

import com.finishline.runtime.security.AndroidVaultBootstrap;

/**
 * Acquires a bounded local runtime lease, processes recurrence,
 * maintenance and reminder delivery, then releases the lease.
 */
public final class RecurrenceWorker extends Worker {

    private static final String TAG =
            "FinishlineRecurrenceWorker";

    public RecurrenceWorker(
            @NonNull Context context,
            @NonNull WorkerParameters parameters
    ) {
        super(context, parameters);
    }

    @NonNull
    @Override
    public Result doWork() {
        synchronized (FinishlineRuntimeLock.LOCK) {
            boolean initialized = false;

            Result result = Result.retry();

            try (
                    AndroidVaultBootstrap.Keys keys =
                            AndroidVaultBootstrap.loadOrCreate(
                                    getApplicationContext()
                            )
            ) {
                int initializeStatus =
                        FinishlineNative.initializeForWorker(
                                keys.dataDirectory(),
                                keys.masterKey(),
                                keys.databaseKey()
                        );

                if (initializeStatus != 0) {
                    Log.e(
                            TAG,
                            "Worker Go initialization failed: "
                                    + initializeStatus
                    );

                    return Result.retry();
                }

                initialized = true;

                int generatedCount =
                        FinishlineNative.runRecurrenceOnce();

                if (generatedCount >= 0) {
                    Log.i(
                            TAG,
                            "ANDROID_RECURRENCE_WORKER=PASS generated="
                                    + generatedCount
                    );

                    int maintenanceStatus =
                            FinishlineNative.runMaintenanceOnce();

                    if (maintenanceStatus == 0) {
                        Log.i(
                                TAG,
                                "ANDROID_MAINTENANCE_WORKER=PASS"
                        );

                        ReminderDelivery.run(
                                getApplicationContext()
                        );

                        Log.i(
                                TAG,
                                "ANDROID_REMINDER_WORKER=PASS"
                        );

                        result = Result.success();

                    } else {
                        Log.e(
                                TAG,
                                "Native maintenance failed: "
                                        + maintenanceStatus
                        );

                        result = Result.retry();
                    }

                } else {
                    Log.e(
                            TAG,
                            "Recurrence scheduling pass failed: "
                                    + generatedCount
                    );

                    result = Result.retry();
                }

            } catch (Exception | LinkageError error) {
                Log.e(
                        TAG,
                        "Local background worker execution failed"
                );

                result = Result.retry();

            } finally {
                if (initialized) {
                    int shutdownStatus =
                            FinishlineNative.shutdownForWorker();

                    if (shutdownStatus != 0) {
                        Log.e(
                                TAG,
                                "Worker Go shutdown failed: "
                                        + shutdownStatus
                        );

                        result = Result.retry();
                    }
                }
            }

            return result;
        }
    }
}
