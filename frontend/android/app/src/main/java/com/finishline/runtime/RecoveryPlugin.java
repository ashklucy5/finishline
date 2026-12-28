package com.finishline.runtime;

import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.net.Uri;
import android.os.Handler;
import android.os.Looper;
import android.provider.DocumentsContract;

import androidx.annotation.NonNull;

import com.finishline.runtime.security.AndroidActiveProfileStore;
import com.finishline.runtime.security.AndroidPortableRestoreCoordinator;
import com.finishline.runtime.security.AndroidVaultBootstrap;
import com.finishline.runtime.security.AndroidVaultRestoreImporter;

import java.io.File;
import java.io.FileInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.security.MessageDigest;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import io.flutter.embedding.engine.plugins.FlutterPlugin;
import io.flutter.embedding.engine.plugins.activity.ActivityAware;
import io.flutter.embedding.engine.plugins.activity.ActivityPluginBinding;
import io.flutter.plugin.common.MethodCall;
import io.flutter.plugin.common.MethodChannel;
import io.flutter.plugin.common.PluginRegistry;

public final class RecoveryPlugin
        implements FlutterPlugin,
        ActivityAware,
        MethodChannel.MethodCallHandler,
        PluginRegistry.ActivityResultListener {

    private static final String CHANNEL =
            "com.finishline.app/recovery";

    private static final int SAVE_REQUEST = 4702;

    private static final int COPY_BUFFER_SIZE = 64 * 1024;

    private static final ExecutorService EXECUTOR =
            Executors.newSingleThreadExecutor();

    public interface ForegroundState {
        boolean isStopped();
    }

    private final AndroidPortableRestoreCoordinator.NativeBridge bridge;

    private final ForegroundState foreground;

    private final Handler main =
            new Handler(Looper.getMainLooper());

    private Context context;

    private MethodChannel channel;

    private ActivityPluginBinding activityBinding;

    private Activity activity;

    private MethodChannel.Result pendingSave;

    private File pendingSource;

    public RecoveryPlugin(
            AndroidPortableRestoreCoordinator.NativeBridge bridge,
            ForegroundState foreground
    ) {
        this.bridge = bridge;
        this.foreground = foreground;
    }

    @Override
    public void onAttachedToEngine(
            @NonNull FlutterPluginBinding binding
    ) {
        context = binding.getApplicationContext();

        channel = new MethodChannel(
                binding.getBinaryMessenger(),
                CHANNEL
        );

        channel.setMethodCallHandler(this);
    }

    @Override
    public void onDetachedFromEngine(
            @NonNull FlutterPluginBinding binding
    ) {
        if (channel != null) {
            channel.setMethodCallHandler(null);
            channel = null;
        }

        cancelPendingSave();
    }

    @Override
    public void onAttachedToActivity(
            @NonNull ActivityPluginBinding binding
    ) {
        activityBinding = binding;
        activity = binding.getActivity();

        binding.addActivityResultListener(this);
    }

    @Override
    public void onDetachedFromActivityForConfigChanges() {
        detachActivity();
    }

    @Override
    public void onReattachedToActivityForConfigChanges(
            @NonNull ActivityPluginBinding binding
    ) {
        onAttachedToActivity(binding);
    }

    @Override
    public void onDetachedFromActivity() {
        detachActivity();
        cancelPendingSave();
    }

    private void detachActivity() {
        if (activityBinding != null) {
            activityBinding.removeActivityResultListener(this);
        }

        activityBinding = null;
        activity = null;
    }

    private void cancelPendingSave() {
        if (pendingSave != null) {
            pendingSave.error(
                    "save_interrupted",
                    "The document selection was interrupted.",
                    null
            );
        }

        pendingSave = null;
        pendingSource = null;
    }

    @Override
    public void onMethodCall(
            @NonNull MethodCall call,
            @NonNull MethodChannel.Result result
    ) {
        switch (call.method) {
            case "archive.cache":
                result.success(
                        context.getCacheDir().getAbsolutePath()
                );
                break;

            case "archive.save":
                selectArchiveDestination(
                        call.argument("path"),
                        result
                );
                break;

            case "profiles.list":
                EXECUTOR.execute(() -> {
                    try {
                        Map<String, Object> profiles = listProfiles();

                        main.post(() -> result.success(profiles));
                    } catch (Exception error) {
                        fail(result, "profile_list_failed");
                    }
                });
                break;

            case "profiles.restore":
                changeProfile(call, result, true);
                break;

            case "profiles.activate":
                changeProfile(call, result, false);
                break;

            default:
                result.notImplemented();
        }
    }

    private void fail(
            MethodChannel.Result result,
            String code
    ) {
        main.post(() -> result.error(
                code,
                "The local recovery operation could not be completed.",
                null
        ));
    }

    private boolean profileExists(File directory) {
        return new File(directory, "finishline.db").isFile()
                && new File(
                        directory,
                        "vault/vault.metadata.json"
                ).isFile();
    }

    private Map<String, Object> listProfiles() throws IOException {
        List<String> profiles = new ArrayList<>();

        if (profileExists(context.getNoBackupFilesDir())) {
            profiles.add("default");
        }

        File root = new File(
                context.getNoBackupFilesDir(),
                "finishline/profiles"
        );

        File[] entries = root.listFiles();

        if (entries != null) {
            for (File entry : entries) {
                String name = entry.getName();

                if (name.matches("[0-9a-f]{32}") &&
                        entry.isDirectory() &&
                        profileExists(entry)) {

                    profiles.add(name);
                }
            }
        }

        Collections.sort(profiles);

        String active = AndroidActiveProfileStore.load(context);

        Map<String, Object> response = new HashMap<>();

        response.put(
                "active",
                active == null ? "default" : active
        );

        response.put("profiles", profiles);

        return response;
    }

    private void changeProfile(
            MethodCall call,
            MethodChannel.Result result,
            boolean restoring
    ) {
        if (!Boolean.TRUE.equals(call.argument("confirmed"))) {
            fail(result, "confirmation_required");
            return;
        }

        byte[] supplied = call.argument("credential");

        final byte[] credential = supplied == null
                ? new byte[0]
                : supplied.clone();

        if (supplied != null) {
            Arrays.fill(supplied, (byte) 0);
        }

        final String selected = call.argument("profile_id");
        final String archive = call.argument("archive");

        final Integer kind = call.argument("credential_kind");

        EXECUTOR.execute(() -> {
            try {
                synchronized (FinishlineRuntimeLock.LOCK) {
                    if (!foreground.isStopped()) {
                        throw new IOException(
                                "Foreground runtime remains active"
                        );
                    }

                    System.loadLibrary("finishline_jni");

                    String profile = selected;

                    if (restoring) {
                        if (kind == null ||
                                (kind != 1 && kind != 2) ||
                                credential.length == 0 ||
                                credential.length > 1024) {

                            throw new IOException(
                                    "Invalid recovery credential"
                            );
                        }

                        profile = restoreProfile(
                                archive,
                                kind,
                                credential
                        );
                    } else {
                        verifyExistingProfile(profile);
                    }

                    AndroidActiveProfileStore.activate(
                            context,
                            profile
                    );
                }

                main.post(() -> result.success(true));

            } catch (Exception | LinkageError failure) {
                fail(result, "profile_change_failed");
            } finally {
                Arrays.fill(credential, (byte) 0);
            }
        });
    }

    private String restoreProfile(
            String archivePath,
            int kind,
            byte[] credential
    ) throws Exception {
        if (archivePath == null) {
            throw new IOException("Archive is required");
        }

        File archive = new File(archivePath).getCanonicalFile();

        String cachePrefix =
                context.getCacheDir().getCanonicalPath()
                        + File.separator;

        if (!archive.isFile() ||
                !archive.getPath().startsWith(cachePrefix) ||
                !"incoming.flbackup".equals(archive.getName())) {

            throw new IOException("Invalid staged archive");
        }

        String profileID = UUID.randomUUID()
                .toString()
                .replace("-", "");

        File target = AndroidActiveProfileStore
                .profileDirectory(context, profileID)
                .getCanonicalFile();

        File parent = target.getParentFile();

        if (parent == null ||
                (!parent.isDirectory() && !parent.mkdirs()) ||
                target.exists()) {

            throw new IOException("Invalid recovery destination");
        }

        byte[] master = new byte[32];
        byte[] database = new byte[32];

        try {
            int status = bridge.restorePortable(
                    archive.getAbsolutePath(),
                    target.getAbsolutePath(),
                    kind,
                    credential,
                    master,
                    database
            );

            if (status != 0) {
                throw new IOException("Archive verification failed");
            }

            try (
                    AndroidVaultRestoreImporter.RestoredKeys keys =
                            AndroidVaultRestoreImporter.installAndLoad(
                                    context,
                                    target,
                                    profileID,
                                    master,
                                    database
                            )
            ) {
                verifyNativeRuntime(
                        keys.dataDirectory(),
                        keys.masterKey(),
                        keys.databaseKey()
                );
            }

            return profileID;

        } finally {
            Arrays.fill(master, (byte) 0);
            Arrays.fill(database, (byte) 0);
        }
    }

    private void verifyExistingProfile(
            String profileID
    ) throws Exception {
        if ("default".equals(profileID)) {
            if (!profileExists(context.getNoBackupFilesDir())) {
                throw new IOException("Default profile is unavailable");
            }

            try (
                    AndroidVaultBootstrap.Keys keys =
                            AndroidVaultBootstrap.loadDefault(context)
            ) {
                verifyNativeRuntime(
                        keys.dataDirectory(),
                        keys.masterKey(),
                        keys.databaseKey()
                );
            }

            return;
        }

        if (profileID == null ||
                !profileID.matches("[0-9a-f]{32}")) {
            throw new IOException("Invalid profile identifier");
        }

        try (
                AndroidVaultRestoreImporter.RestoredKeys keys =
                        AndroidVaultRestoreImporter.loadExisting(
                                context,
                                AndroidActiveProfileStore.profileDirectory(
                                        context,
                                        profileID
                                ),
                                profileID
                        )
        ) {
            verifyNativeRuntime(
                    keys.dataDirectory(),
                    keys.masterKey(),
                    keys.databaseKey()
            );
        }
    }

    private void verifyNativeRuntime(
            String directory,
            byte[] masterKey,
            byte[] databaseKey
    ) throws IOException {
        int status;
        int shutdownStatus;

        try {
            status = bridge.initialize(
                    directory,
                    masterKey,
                    databaseKey
            );
        } finally {
            shutdownStatus = bridge.shutdown();
        }

        if (status != 0 || shutdownStatus != 0) {
            throw new IOException(
                    "Recovered runtime verification failed"
            );
        }
    }

    private void selectArchiveDestination(
            String sourcePath,
            MethodChannel.Result result
    ) {
        if (activity == null ||
                pendingSave != null ||
                sourcePath == null) {

            fail(result, "save_unavailable");
            return;
        }

        try {
            File source = new File(sourcePath).getCanonicalFile();

            String root =
                    context.getNoBackupFilesDir().getCanonicalPath()
                            + File.separator;

            File parent = source.getParentFile();

            if (!source.isFile() ||
                    !source.getPath().startsWith(root) ||
                    !"portable.flbackup".equals(source.getName()) ||
                    parent == null ||
                    parent.getParentFile() == null ||
                    !"portable-outbound".equals(
                            parent.getParentFile().getName()
                    )) {

                throw new IOException("Invalid portable export");
            }

            pendingSave = result;
            pendingSource = source;

            Intent intent = new Intent(
                    Intent.ACTION_CREATE_DOCUMENT
            );

            intent.addCategory(Intent.CATEGORY_OPENABLE);

            intent.setType("application/octet-stream");

            intent.putExtra(
                    Intent.EXTRA_TITLE,
                    "FINISHLINE.flbackup"
            );

            activity.startActivityForResult(
                    intent,
                    SAVE_REQUEST
            );

        } catch (Exception failure) {
            pendingSave = null;
            pendingSource = null;

            fail(result, "save_selection_failed");
        }
    }

    @Override
    public boolean onActivityResult(
            int requestCode,
            int resultCode,
            Intent data
    ) {
        if (requestCode != SAVE_REQUEST) {
            return false;
        }

        MethodChannel.Result result = pendingSave;
        File source = pendingSource;

        pendingSave = null;
        pendingSource = null;

        if (result == null || source == null) {
            return true;
        }

        if (resultCode != Activity.RESULT_OK ||
                data == null ||
                data.getData() == null) {

            result.success(false);
            return true;
        }

        Uri destination = data.getData();

        EXECUTOR.execute(() -> {
            try {
                copyAndVerify(source, destination);

                main.post(() -> result.success(true));

            } catch (Exception error) {
                try {
                    DocumentsContract.deleteDocument(
                            context.getContentResolver(),
                            destination
                    );
                } catch (Exception ignored) {
                    // A document provider may refuse deletion.
                    // No successful export is reported in this case.
                }

                fail(result, "archive_write_failed");
            }
        });

        return true;
    }

    private void copyAndVerify(
            File source,
            Uri destination
    ) throws Exception {
        MessageDigest sourceHash =
                MessageDigest.getInstance("SHA-256");

        MessageDigest destinationHash =
                MessageDigest.getInstance("SHA-256");

        byte[] buffer = new byte[COPY_BUFFER_SIZE];

        long written = 0;

        try (
                InputStream input = new FileInputStream(source);
                OutputStream output =
                        context.getContentResolver()
                                .openOutputStream(destination, "w")
        ) {
            if (output == null) {
                throw new IOException("Cannot open destination");
            }

            int count;

            while ((count = input.read(buffer)) != -1) {
                output.write(buffer, 0, count);

                sourceHash.update(buffer, 0, count);

                written += count;
            }

            output.flush();
        }

        if (written != source.length()) {
            throw new IOException("Incomplete archive copy");
        }

        long read = 0;

        try (
                InputStream input =
                        context.getContentResolver()
                                .openInputStream(destination)
        ) {
            if (input == null) {
                throw new IOException(
                        "Cannot verify exported document"
                );
            }

            int count;

            while ((count = input.read(buffer)) != -1) {
                destinationHash.update(buffer, 0, count);

                read += count;
            }
        }

        if (read != written ||
                !MessageDigest.isEqual(
                        sourceHash.digest(),
                        destinationHash.digest()
                )) {

            throw new IOException("Export verification failed");
        }
    }
}
