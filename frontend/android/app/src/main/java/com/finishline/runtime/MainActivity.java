package com.finishline.runtime;

import android.Manifest;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.provider.Settings;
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

    private static final String CHANNEL = "com.finishline.app/native_runtime";

    private static final int NOTIFICATION_PERMISSION_REQUEST = 4701;

    private static final ExecutorService EXECUTOR = Executors.newSingleThreadExecutor();

    private static final AtomicLong OWNERS = new AtomicLong();

    private static volatile long foregroundOwner = 0;

    private final long ownerId = OWNERS.incrementAndGet();

    private final Handler mainHandler = new Handler(Looper.getMainLooper());

    private MethodChannel channel;

    private MethodChannel.Result pendingNotificationPermission;

    private boolean notificationPermissionRequested;

    private static native int nativeVersion();

    private static native int nativeInitialize(
            String dataDirectory,
            byte[] masterKey,
            byte[] databaseKey);

    private static native int nativeShutdown();

    private static native int nativeRestorePortable(
            String archivePath,
            String targetDirectory,
            int credentialKind,
            byte[] credential,
            byte[] masterKeyOut,
            byte[] databaseKeyOut);

    private static com.finishline.runtime.security.AndroidPortableRestoreCoordinator.NativeBridge recoveryBridge() {

        return new com.finishline.runtime.security.AndroidPortableRestoreCoordinator.NativeBridge() {

            @Override
            public int restorePortable(
                    String archivePath,
                    String targetDirectory,
                    int credentialKind,
                    byte[] credential,
                    byte[] masterKeyOut,
                    byte[] databaseKeyOut) {
                System.loadLibrary("finishline_jni");

                return nativeRestorePortable(
                        archivePath,
                        targetDirectory,
                        credentialKind,
                        credential,
                        masterKeyOut,
                        databaseKeyOut);
            }

            @Override
            public int initialize(
                    String dataDirectory,
                    byte[] masterKey,
                    byte[] databaseKey) {
                System.loadLibrary("finishline_jni");

                return nativeInitialize(
                        dataDirectory,
                        masterKey,
                        databaseKey);
            }

            @Override
            public int shutdown() {
                System.loadLibrary("finishline_jni");

                return nativeShutdown();
            }
        };
    }

    @Override
    public void configureFlutterEngine(
            @NonNull FlutterEngine flutterEngine) {
        super.configureFlutterEngine(flutterEngine);

        flutterEngine.getPlugins().add(
                new RecoveryPlugin(
                        recoveryBridge(),
                        () -> foregroundOwner == 0));

        channel = new MethodChannel(
                flutterEngine.getDartExecutor().getBinaryMessenger(),
                CHANNEL);

        channel.setMethodCallHandler((call, result) -> {
            switch (call.method) {
                case "initialize":
                    EXECUTOR.execute(
                            () -> initializeRuntime(result));
                    break;

                case "shutdown":
                    EXECUTOR.execute(
                            () -> shutdownRuntime(result));
                    break;

                case "notifications.status":
                    notificationStatus(result);
                    break;

                case "notifications.request":
                    requestNotificationPermission(result);
                    break;

                case "notifications.check":
                    enqueueNotificationCheck(result);
                    break;

                default:
                    result.notImplemented();
                    break;
            }
        });
    }

    private void notificationStatus(
            MethodChannel.Result result) {
        try {
            result.success(
                    ReminderDelivery.isEnabled(
                            getApplicationContext()));
        } catch (RuntimeException error) {
            result.error(
                    "notification_status_failed",
                    "Could not inspect notification settings.",
                    null);
        }
    }

    private void openNotificationSettings() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Intent settings = new Intent(
                    Settings.ACTION_APP_NOTIFICATION_SETTINGS);

            settings.putExtra(
                    Settings.EXTRA_APP_PACKAGE,
                    getPackageName());

            startActivity(settings);

        } else {
            Intent settings = new Intent(
                    Settings.ACTION_APPLICATION_DETAILS_SETTINGS,
                    Uri.parse("package:" + getPackageName()));

            startActivity(settings);
        }
    }

    private void requestNotificationPermission(
            MethodChannel.Result result) {
        if (pendingNotificationPermission != null) {
            result.error(
                    "permission_request_in_progress",
                    "A notification permission request is already active.",
                    null);

            return;
        }

        try {
            if (ReminderDelivery.isEnabled(
                    getApplicationContext())) {
                result.success(true);

                return;
            }

            if (Build.VERSION.SDK_INT >= 33 &&
                    checkSelfPermission(
                            Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {

                if (notificationPermissionRequested &&
                        !shouldShowRequestPermissionRationale(
                                Manifest.permission.POST_NOTIFICATIONS)) {
                    openNotificationSettings();

                    result.success(false);

                    return;
                }

                pendingNotificationPermission = result;

                notificationPermissionRequested = true;

                requestPermissions(
                        new String[] {
                                Manifest.permission.POST_NOTIFICATIONS
                        },
                        NOTIFICATION_PERMISSION_REQUEST);

                return;
            }

            openNotificationSettings();

            result.success(false);

        } catch (RuntimeException error) {
            pendingNotificationPermission = null;

            result.error(
                    "notification_permission_failed",
                    "Could not open notification permissions.",
                    null);
        }
    }

    @Override
    public void onRequestPermissionsResult(
            int requestCode,
            @NonNull String[] permissions,
            @NonNull int[] grantResults) {
        super.onRequestPermissionsResult(
                requestCode,
                permissions,
                grantResults);

        if (requestCode != NOTIFICATION_PERMISSION_REQUEST) {
            return;
        }

        MethodChannel.Result result = pendingNotificationPermission;

        pendingNotificationPermission = null;

        if (result == null) {
            return;
        }

        notificationStatus(result);
    }

    private void enqueueNotificationCheck(
            MethodChannel.Result result) {
        try {
            RecurrenceWorkScheduler.enqueueImmediate(
                    getApplicationContext());

            result.success(null);

        } catch (RuntimeException error) {
            result.error(
                    "notification_check_failed",
                    "Could not schedule a reminder check.",
                    null);
        }
    }

    private void initializeRuntime(
            MethodChannel.Result result) {
        try {
            final int status;

            synchronized (FinishlineRuntimeLock.LOCK) {
                System.loadLibrary("finishline_jni");

                if (nativeVersion() != 1) {
                    mainHandler.post(() -> result.error(
                            "unsupported_version",
                            "Unsupported native protocol.",
                            null));

                    return;
                }

                if (foregroundOwner == ownerId) {
                    mainHandler.post(
                            () -> result.success(0));

                    return;
                }

                try (
                        AndroidVaultBootstrap.Keys keys = AndroidVaultBootstrap.loadOrCreate(
                                getApplicationContext())) {
                    status = nativeInitialize(
                            keys.dataDirectory(),
                            keys.masterKey(),
                            keys.databaseKey());
                }

                if (status == 0) {
                    foregroundOwner = ownerId;
                }
            }

            if (status == 0) {
                try {
                    RecurrenceWorkScheduler.schedulePeriodic(
                            getApplicationContext());

                    RecurrenceWorkScheduler.enqueueImmediate(
                            getApplicationContext());

                } catch (RuntimeException error) {
                    Log.e(
                            TAG,
                            "Background scheduling registration failed.");
                }
            }

            mainHandler.post(
                    () -> result.success(status));

        } catch (Exception | LinkageError error) {
            Log.e(
                    TAG,
                    "Native runtime initialization failed.");

            mainHandler.post(() -> result.error(
                    "native_initialization_failed",
                    "Could not initialize the local runtime.",
                    null));
        }
    }

    private int releaseRuntime() {
        synchronized (FinishlineRuntimeLock.LOCK) {
            if (foregroundOwner != ownerId) {
                return 0;
            }

            int status = nativeShutdown();

            if (status == 0) {
                foregroundOwner = 0;
            }

            return status;
        }
    }

    private void shutdownRuntime(
            MethodChannel.Result result) {
        try {
            final int status = releaseRuntime();

            mainHandler.post(
                    () -> result.success(status));

        } catch (Exception | LinkageError error) {
            Log.e(
                    TAG,
                    "Native runtime shutdown failed.");

            mainHandler.post(() -> result.error(
                    "native_shutdown_failed",
                    "Could not shut down the local runtime.",
                    null));
        }
    }

    @Override
    public void cleanUpFlutterEngine(
            @NonNull FlutterEngine flutterEngine) {
        if (pendingNotificationPermission != null) {
            pendingNotificationPermission.error(
                    "permission_request_cancelled",
                    "Notification permission request was interrupted.",
                    null);

            pendingNotificationPermission = null;
        }

        if (channel != null) {
            channel.setMethodCallHandler(null);

            channel = null;
        }

        EXECUTOR.execute(() -> {
            try {
                int status = releaseRuntime();

                if (status != 0) {
                    Log.e(
                            TAG,
                            "Native runtime cleanup failed: "
                                    + status);
                }

            } catch (Exception | LinkageError error) {
                Log.e(
                        TAG,
                        "Native runtime cleanup failed.");
            }
        });

        super.cleanUpFlutterEngine(flutterEngine);
    }
}
