package com.finishline.runtime;

import android.util.Log;

import org.json.JSONArray;
import org.json.JSONObject;

import java.nio.charset.StandardCharsets;

public final class NativeDispatchSmoke {

    private static final String TAG = "FinishlineNativeSmoke";

    private NativeDispatchSmoke() {
    }

    private static native byte[] nativeCall(byte[] request);

    private static JSONObject call(String request)
            throws Exception {

        byte[] response = nativeCall(
                request.getBytes(StandardCharsets.UTF_8)
        );

        if (response == null || response.length == 0) {
            throw new IllegalStateException(
                    "Native response was unavailable"
            );
        }

        return new JSONObject(
                new String(
                        response,
                        StandardCharsets.UTF_8
                )
        );
    }

    private static String describeRequest() {
        return "{\"version\":1,"
                + "\"request_id\":\"android-describe\","
                + "\"action\":\"api.describe\","
                + "\"params\":{}}";
    }

    public static void verifyActive() throws Exception {

        JSONObject response = call(describeRequest());

        if (!response.getBoolean("ok")) {
            throw new IllegalStateException(
                    "Native dispatcher rejected capabilities request"
            );
        }

        JSONObject result = response.getJSONObject("result");

        if (result.getInt("protocol_version") != 1) {
            throw new IllegalStateException(
                    "Unexpected protocol version"
            );
        }

        JSONArray actions = result.getJSONArray("actions");

        boolean intelligenceAvailable = false;

        for (int i = 0; i < actions.length(); i++) {
            if ("capture.analyze".equals(
                    actions.getString(i)
            )) {
                intelligenceAvailable = true;
                break;
            }
        }

        if (!intelligenceAvailable) {
            throw new IllegalStateException(
                    "Native intelligence action missing"
            );
        }

        JSONObject malformed = call("{");

        if (malformed.getBoolean("ok") ||
                !"invalid_argument".equals(
                        malformed.getJSONObject("error")
                                .getString("code")
                )) {
            throw new IllegalStateException(
                    "Malformed native request was accepted"
            );
        }

        for (int i = 0; i < 100; i++) {
            JSONObject repeated = call(describeRequest());

            if (!repeated.getBoolean("ok")) {
                throw new IllegalStateException(
                        "Repeated native request failed"
                );
            }
        }

        Log.i(TAG, "ANDROID_JSON_DISPATCH=PASS");
        Log.i(TAG, "ANDROID_INVALID_JSON=PASS");
        Log.i(TAG, "ANDROID_BUFFER_LIFECYCLE=PASS iterations=100");
    }

    public static void verifyUnavailable() throws Exception {

        JSONObject result = call(describeRequest());

        if (result.getBoolean("ok") ||
                !"unavailable".equals(
                        result.getJSONObject("error")
                                .getString("code")
                )) {
            throw new IllegalStateException(
                    "Foreground dispatcher remained accessible"
            );
        }

        Log.i(TAG, "ANDROID_DISPATCHER_SHUTDOWN=PASS");
    }
}
