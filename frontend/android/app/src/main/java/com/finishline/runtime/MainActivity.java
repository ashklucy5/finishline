package com.finishline.runtime;

import android.os.Handler;
import android.os.Looper;
import android.util.Log;

import androidx.annotation.NonNull;

import com.finishline.runtime.security.AndroidVaultBootstrap;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicLong;

import io.flutter.embedding.android.FlutterActivity;
import io.flutter.embedding.engine.FlutterEngine;
import io.flutter.plugin.common.MethodChannel;

public final class MainActivity extends FlutterActivity {

    private static final String TAG = "FinishlineRuntime";

    private static final String CHANNEL =
            "com.finishline.app/native_runtime";

    private static final ExecutorService EXECUTOR =
            Executors.newSingleThreadExecutor();

    private static final AtomicLong OWNERS =
            new AtomicLong();

    private static long foregroundOwner = 0;

    private final long ownerId = OWNERS.incrementAndGet();

    private final Handler mainHandler =
            new Handler(Looper.getMainLooper());

    private MethodChannel channel;

    private static native int nativeVersion();

    private static native int nativeInitialize(
            String dataDirectory,
            byte[] masterKey,
            byte[] databaseKey
    );

    private static native int nativeShutdown();

    @Override
    public void configureFlutterEngine(
            @NonNull FlutterEngine flutterEngine
    ) {
        super.configureFlutterEngine(flutterEngine);

        channel = new MethodChannel(
                flutterEngine.getDartExecutor().getBinaryMessenger(),
                CHANNEL
        );

        channel.setMethodCallHandler((call, result) -> {
            switch (call.method) {
                case "initialize":
                    EXECUTOR.execute(() -> initializeRuntime(result));
                    break;

                case "shutdown":
                    EXECUTOR.execute(() -> shutdownRuntime(result));
                    break;

                default:
                    result.notImplemented();
                    break;
            }
        });
    }

    private void initializeRuntime(MethodChannel.Result result) {
        try {
            final int status;

            synchronized (FinishlineRuntimeLock.LOCK) {
                System.loadLibrary("finishline_jni");

                if (nativeVersion() != 1) {
                    mainHandler.post(() -> result.error(
                            "unsupported_version",
                            "Unsupported native protocol.",
                            null
                    ));
                    return;
                }

                if (foregroundOwner == ownerId) {
                    mainHandler.post(() -> result.success(0));
                    return;
                }

                try (
                        AndroidVaultBootstrap.Keys keys =
                                AndroidVaultBootstrap.loadOrCreate(
                                        getApplicationContext()
                                )
                ) {
                    status = nativeInitialize(
                            keys.dataDirectory(),
                            keys.masterKey(),
                            keys.databaseKey()
                    );
                }

                if (status == 0) {
                    foregroundOwner = ownerId;
                }
            }

            if (status == 0) {
                try {
                    RecurrenceWorkScheduler.schedulePeriodic(
                            getApplicationContext()
                    );

                    RecurrenceWorkScheduler.enqueueImmediate(
                            getApplicationContext()
                    );
                } catch (RuntimeException error) {
                    Log.e(TAG, "Background scheduling registration failed.");
                }
            }

            mainHandler.post(() -> result.success(status));

        } catch (Exception | LinkageError error) {
            Log.e(TAG, "Native runtime initialization failed.");

            mainHandler.post(() -> result.error(
                    "native_initialization_failed",
                    "Could not initialize the local runtime.",
                    null
            ));
        }
    }

    private int releaseRuntime() {
        synchronized (FinishlineRuntimeLock.LOCK) {
            if (foregroundOwner != ownerId) {
                return 0;
            }

            int status = nativeShutdown();

            foregroundOwner = 0;

            return status;
        }
    }

    private void shutdownRuntime(MethodChannel.Result result) {
        try {
            final int status = releaseRuntime();

            mainHandler.post(() -> result.success(status));

        } catch (Exception | LinkageError error) {
            mainHandler.post(() -> result.error(
                    "native_shutdown_failed",
                    "Could not shut down the local runtime.",
                    null
            ));
        }
    }

    @Override
    public void cleanUpFlutterEngine(
            @NonNull FlutterEngine flutterEngine
    ) {
        if (channel != null) {
            channel.setMethodCallHandler(null);
            channel = null;
        }

        EXECUTOR.execute(() -> {
            try {
                int status = releaseRuntime();

                if (status != 0) {
                    Log.e(TAG, "Native runtime cleanup failed: " + status);
                }
            } catch (Exception | LinkageError error) {
                Log.e(TAG, "Native runtime cleanup failed.");
            }
        });

        super.cleanUpFlutterEngine(flutterEngine);
    }
}
