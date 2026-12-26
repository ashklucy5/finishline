package com.finishline.runtime;

import android.Manifest;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Build;
import android.service.notification.StatusBarNotification;

import org.json.JSONArray;
import org.json.JSONObject;

import java.nio.charset.StandardCharsets;
import java.util.UUID;

public final class ReminderDelivery {

    private static final String CHANNEL_ID =
            "finishline_execution_reminders";

    private static final String TAG_PREFIX =
            "finishline-reminder-";

    private static final int NOTIFICATION_ID = 1;

    private static final int CLAIM_LIMIT = 20;

    private static final int REQUEST_TIMEOUT_MS = 30000;

    private ReminderDelivery() {
    }

    private static NotificationManager manager(Context context) {
        return (NotificationManager) context.getSystemService(
                Context.NOTIFICATION_SERVICE
        );
    }

    private static void ensureChannel(Context context) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
            return;
        }

        NotificationManager manager = manager(context);

        if (manager == null) {
            return;
        }

        NotificationChannel channel = new NotificationChannel(
                CHANNEL_ID,
                "FINISHLINE reminders",
                NotificationManager.IMPORTANCE_DEFAULT
        );

        channel.setDescription(
                "Local task and commitment reminders"
        );

        channel.setLockscreenVisibility(
                Notification.VISIBILITY_SECRET
        );

        manager.createNotificationChannel(channel);
    }

    public static boolean isEnabled(Context context) {
        ensureChannel(context);

        NotificationManager manager = manager(context);

        if (manager == null) {
            return false;
        }

        if (Build.VERSION.SDK_INT >= 33 &&
                context.checkSelfPermission(
                        Manifest.permission.POST_NOTIFICATIONS
                ) != PackageManager.PERMISSION_GRANTED) {
            return false;
        }

        if (Build.VERSION.SDK_INT >= 24 &&
                !manager.areNotificationsEnabled()) {
            return false;
        }

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationChannel channel =
                    manager.getNotificationChannel(CHANNEL_ID);

            return channel != null &&
                    channel.getImportance() !=
                            NotificationManager.IMPORTANCE_NONE;
        }

        return true;
    }

    private static Object request(
            String action,
            JSONObject params
    ) throws Exception {
        String requestId = UUID.randomUUID().toString();

        JSONObject envelope = new JSONObject();

        envelope.put("version", 1);
        envelope.put("request_id", requestId);
        envelope.put("action", action);
        envelope.put("timeout_ms", REQUEST_TIMEOUT_MS);
        envelope.put("params", params);

        byte[] response = FinishlineNative.call(
                envelope.toString().getBytes(
                        StandardCharsets.UTF_8
                )
        );

        if (response == null || response.length == 0) {
            throw new IllegalStateException(
                    "Native reminder response unavailable"
            );
        }

        JSONObject decoded = new JSONObject(
                new String(response, StandardCharsets.UTF_8)
        );

        if (decoded.getInt("version") != 1 ||
                !requestId.equals(
                        decoded.getString("request_id")
                )) {
            throw new IllegalStateException(
                    "Invalid native reminder response"
            );
        }

        if (!decoded.getBoolean("ok")) {
            JSONObject failure =
                    decoded.optJSONObject("error");

            if ("reminder.get".equals(action) &&
                    failure != null &&
                    "not_found".equals(
                            failure.optString("code")
                    )) {
                return JSONObject.NULL;
            }

            throw new IllegalStateException(
                    "Native reminder operation failed: " + action
            );
        }

        return decoded.get("result");
    }

    private static String tag(JSONObject reminder)
            throws Exception {
        return TAG_PREFIX + UUID.fromString(
                reminder.getString("id")
        ).toString();
    }

    private static JSONObject deliveryParams(
            JSONObject reminder,
            String action
    ) throws Exception {
        JSONObject params = new JSONObject();

        params.put("id", reminder.getString("id"));
        params.put("revision", reminder.getLong("revision"));
        params.put("token", reminder.getString("lease_token"));
        params.put("action", action);

        return params;
    }

    private static Notification notification(Context context) {
        Intent intent = new Intent(
                context,
                MainActivity.class
        );

        intent.addFlags(
                Intent.FLAG_ACTIVITY_CLEAR_TOP |
                        Intent.FLAG_ACTIVITY_SINGLE_TOP
        );

        PendingIntent pending = PendingIntent.getActivity(
                context,
                0,
                intent,
                PendingIntent.FLAG_UPDATE_CURRENT |
                        PendingIntent.FLAG_IMMUTABLE
        );

        Notification.Builder builder;

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            builder = new Notification.Builder(
                    context,
                    CHANNEL_ID
            );
        } else {
            builder = new Notification.Builder(context);
        }

        return builder
                .setSmallIcon(
                        android.R.drawable.ic_dialog_info
                )
                .setContentTitle("FINISHLINE reminder")
                .setContentText(
                        "Open FINISHLINE to review your reminder."
                )
                .setContentIntent(pending)
                .setVisibility(Notification.VISIBILITY_SECRET)
                .setOnlyAlertOnce(true)
                .setAutoCancel(true)
                .build();
    }

    private static void reconcileNotifications(
            Context context
    ) throws Exception {
        NotificationManager manager = manager(context);

        if (manager == null ||
                Build.VERSION.SDK_INT < 23) {
            return;
        }

        for (StatusBarNotification active :
                manager.getActiveNotifications()) {

            String tag = active.getTag();

            if (tag == null ||
                    !tag.startsWith(TAG_PREFIX)) {
                continue;
            }

            String id = tag.substring(TAG_PREFIX.length());

            try {
                UUID.fromString(id);
            } catch (IllegalArgumentException invalidId) {
                continue;
            }

            JSONObject params = new JSONObject();

            params.put("id", id);

            Object record = request(
                    "reminder.get",
                    params
            );

            if (record == JSONObject.NULL) {
                manager.cancel(
                        tag,
                        NOTIFICATION_ID
                );

                continue;
            }

            JSONObject reminder = (JSONObject) record;

            if (!"delivered".equals(
                    reminder.getString("status")
            )) {
                manager.cancel(
                        tag,
                        NOTIFICATION_ID
                );
            }
        }
    }

    private static void deliver(
            Context context,
            JSONObject reminder
    ) throws Exception {
        NotificationManager manager = manager(context);

        String tag = tag(reminder);

        if (!isEnabled(context) || manager == null) {
            request(
                    "reminder.delivery",
                    deliveryParams(
                            reminder,
                            "retry"
                    )
            );

            return;
        }

        try {
            manager.notify(
                    tag,
                    NOTIFICATION_ID,
                    notification(context)
            );
        } catch (RuntimeException error) {
            request(
                    "reminder.delivery",
                    deliveryParams(
                            reminder,
                            "retry"
                    )
            );

            return;
        }

        try {
            request(
                    "reminder.delivery",
                    deliveryParams(
                            reminder,
                            "delivered"
                    )
            );
        } catch (Exception error) {
            /*
             * A failed transport response may have followed
             * a committed delivery. Check native state
             * before removing the platform notification.
             */
            boolean recorded = false;

            try {
                JSONObject parameters = new JSONObject();

                parameters.put(
                        "id",
                        reminder.getString("id")
                );

                Object current = request(
                        "reminder.get",
                        parameters
                );

                if (current instanceof JSONObject) {
                    recorded = "delivered".equals(
                            ((JSONObject) current)
                                    .optString("status")
                    );
                }
            } catch (Exception ignored) {
                // Delivery remains unverified.
            }

            if (!recorded) {
                manager.cancel(
                        tag,
                        NOTIFICATION_ID
                );

                throw error;
            }
        }
    }

    public static void run(Context context)
            throws Exception {
        reconcileNotifications(context);

        /*
         * Do not consume delivery attempts while
         * notifications are disabled.
         */
        if (!isEnabled(context)) {
            return;
        }

        JSONObject params = new JSONObject();

        params.put("limit", CLAIM_LIMIT);

        JSONArray due = (JSONArray) request(
                "reminder.claim",
                params
        );

        for (int index = 0; index < due.length(); index++) {
            deliver(
                    context,
                    due.getJSONObject(index)
            );
        }
    }
}
