package com.finishline.runtime;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.text.Editable;
import android.text.InputType;
import android.util.Log;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import com.finishline.runtime.FinishlineRuntimeLock;
import com.finishline.runtime.RecurrenceWorkScheduler;
import com.finishline.runtime.security.AndroidPortableRestoreCoordinator;
import com.finishline.runtime.security.AndroidVaultBootstrap;
import com.finishline.runtime.security.AndroidVaultRestoreSmokeTest;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.ByteBuffer;
import java.nio.CharBuffer;
import java.nio.charset.CharacterCodingException;
import java.nio.charset.StandardCharsets;
import java.util.Arrays;
import java.util.concurrent.atomic.AtomicBoolean;

public final class MainActivity extends Activity {

        private static final String TAG = "FinishlineRuntime";

        private static final int REQUEST_SELECT_BACKUP = 4102;

        // Maximum accepted archive size: 1 TiB.
        private static final long MAX_ARCHIVE_BYTES = 1L << 40;

        private static boolean nativeLoaded = false;
        private static String loadError = "";

        private final AtomicBoolean restoreInProgress = new AtomicBoolean(false);

        private volatile boolean nativeInitialized = false;

        private TextView output;
        private Button restoreButton;

        static {
                try {
                        System.loadLibrary("finishline_jni");
                        nativeLoaded = true;

                } catch (Throwable error) {
                        loadError = Log.getStackTraceString(error);
                        Log.e(TAG, "Native loading failed", error);
                }
        }

        // ---------------------------------------------------------
        // Native functions
        // ---------------------------------------------------------

        private static native int nativeVersion();

        private static native int nativeAdd(int a, int b);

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

        // ---------------------------------------------------------
        // Activity lifecycle
        // ---------------------------------------------------------

        @Override
        protected void onCreate(Bundle savedInstanceState) {
                super.onCreate(savedInstanceState);

                createInterface();

                if (!nativeLoaded) {
                        output.setText(
                                        "FINISHLINE NATIVE LOADING FAILED\n\n"
                                                        + loadError);
                        return;
                }

                final int version;
                final int addition;

                try {
                        version = nativeVersion();
                        addition = nativeAdd(19, 23);

                        if (version != 1 || addition != 42) {
                                throw new IllegalStateException(
                                                "Native protocol verification failed");
                        }

                } catch (Throwable error) {
                        output.setText(
                                        "FINISHLINE NATIVE TEST FAILED\n\n"
                                                        + Log.getStackTraceString(error));
                        return;
                }

                output.setText(
                                "FINISHLINE ANDROID INTEGRATION\n\n"
                                                + "Native library: PASS\n"
                                                + "Protocol version: " + version + "\n"
                                                + "Native function: " + addition + "\n\n"
                                                + "Go SQLCipher initialization: RUNNING");

                new Thread(
                                this::runIntegration,
                                "FinishlineAndroidIntegration").start();
        }

        private void createInterface() {

                LinearLayout root = new LinearLayout(this);
                root.setOrientation(LinearLayout.VERTICAL);
                root.setPadding(24, 24, 24, 24);

                output = new TextView(this);
                output.setTextSize(15);
                output.setPadding(12, 16, 12, 16);

                ScrollView scrollView = new ScrollView(this);
                scrollView.addView(output);

                restoreButton = new Button(this);
                restoreButton.setText("Restore Portable Backup");
                restoreButton.setEnabled(false);
                restoreButton.setOnClickListener(
                                view -> openBackupPicker());

                root.addView(
                                scrollView,
                                new LinearLayout.LayoutParams(
                                                LinearLayout.LayoutParams.MATCH_PARENT,
                                                0,
                                                1));

                root.addView(
                                restoreButton,
                                new LinearLayout.LayoutParams(
                                                LinearLayout.LayoutParams.MATCH_PARENT,
                                                LinearLayout.LayoutParams.WRAP_CONTENT));

                setContentView(root);
        }

        // ---------------------------------------------------------
        // Existing Android / Go integration tests
        // ---------------------------------------------------------

        private void runIntegration() {

                String report;

                try (
                                AndroidVaultBootstrap.Keys keys = AndroidVaultBootstrap.loadOrCreate(
                                                getApplicationContext())) {

                        synchronized (FinishlineRuntimeLock.LOCK) {

                                // STEP 1: Initialize Go and SQLCipher.
                                int initializeStatus = nativeInitialize(
                                                keys.dataDirectory(),
                                                keys.masterKey(),
                                                keys.databaseKey());

                                if (initializeStatus != 0) {
                                        throw new IllegalStateException(
                                                        "Go initialization failed with status "
                                                                        + initializeStatus);
                                }



                                nativeInitialized = true;
                                NativeDispatchSmoke.verifyActive();

                                Log.i(
                                                TAG,
                                                "ANDROID_GO_SQLCIPHER_INITIALIZATION=PASS");

                                // STEP 2: Shutdown.
                                int shutdownStatus = nativeShutdown();

                                nativeInitialized = false;

                                if (shutdownStatus != 0) {
                                        throw new IllegalStateException(
                                                        "Go shutdown failed with status "
                                                                        + shutdownStatus);
                                }

                                NativeDispatchSmoke.verifyUnavailable();

                                Log.i(
                                                TAG,
                                                "ANDROID_GO_SQLCIPHER_SHUTDOWN=PASS");

                                // STEP 3: Reopen the same database.
                                int reopenStatus = nativeInitialize(
                                                keys.dataDirectory(),
                                                keys.masterKey(),
                                                keys.databaseKey());

                                if (reopenStatus != 0) {
                                        throw new IllegalStateException(
                                                        "Go database reopening failed with status "
                                                                        + reopenStatus);
                                }

                                nativeInitialized = true;

                                Log.i(
                                                TAG,
                                                "ANDROID_GO_SQLCIPHER_REOPEN=PASS");
                        }

                        // STEP 4: Android Keystore restoration smoke test.
                        String restoreKeyReport = AndroidVaultRestoreSmokeTest.run(
                                        getApplicationContext());

                        Log.i(TAG, restoreKeyReport);

                        // STEP 5: Java -> JNI -> Go boundary test.
                        testPortableRestoreJNI();

                        report = "FINISHLINE ANDROID INTEGRATION\n\n"
                                        + "Native library: PASS\n"
                                        + "Protocol version: " + nativeVersion() + "\n"
                                        + "Native function: " + nativeAdd(19, 23) + "\n\n"
                                        + "Android Keystore key loading: PASS\n"
                                        + "Go application initialization: PASS\n"
                                        + "SQLCipher database opening: PASS\n"
                                        + "Database shutdown: PASS\n"
                                        + "Database reopening: PASS\n"
                                        + "Atlas initialization: PASS\n\n"
                                        + restoreKeyReport
                                        + "\n\n"
                                        + "Portable restore JNI boundary: PASS\n\n"
                                        + "OVERALL RESULT: PASS";

                } catch (Throwable error) {

                        synchronized (FinishlineRuntimeLock.LOCK) {

                                if (nativeInitialized && nativeLoaded) {
                                        int status = nativeShutdown();

                                        Log.i(
                                                        TAG,
                                                        "Cleanup shutdown status: " + status);

                                        nativeInitialized = false;
                                }
                        }

                        report = "FINISHLINE ANDROID INTEGRATION FAILED\n\n"
                                        + Log.getStackTraceString(error);

                        Log.e(TAG, report);
                }

                final String displayReport = report;

                runOnUiThread(() -> {
                        output.setText(displayReport);
                        restoreButton.setEnabled(
                                        nativeInitialized && nativeLoaded);
                });

                Log.i(TAG, displayReport);
        }

        // ---------------------------------------------------------
        // JNI boundary test
        // ---------------------------------------------------------

        private void testPortableRestoreJNI() {

                byte[] credential = "FINISHLINE-JNI-Probe-Password".getBytes(
                                StandardCharsets.UTF_8);

                byte[] masterOutput = new byte[32];
                byte[] databaseOutput = new byte[32];

                Arrays.fill(masterOutput, (byte) 0x5A);
                Arrays.fill(databaseOutput, (byte) 0x5A);

                try {

                        File missingArchive = new File(
                                        getCacheDir(),
                                        "jni-probe-" + System.nanoTime() + ".flbackup");

                        File target = new File(
                                        getCacheDir(),
                                        "jni-restore-probe-" + System.nanoTime());

                        int status = nativeRestorePortable(
                                        missingArchive.getAbsolutePath(),
                                        target.getAbsolutePath(),
                                        AndroidPortableRestoreCoordinator.CREDENTIAL_PASSWORD,
                                        credential,
                                        masterOutput,
                                        databaseOutput);

                        // -3 means the Go restore function was reached,
                        // but the intentionally missing archive was rejected.
                        if (status != -3) {
                                throw new IllegalStateException(
                                                "Unexpected JNI restore status: " + status);
                        }

                        for (byte value : masterOutput) {
                                if (value != 0) {
                                        throw new IllegalStateException(
                                                        "Master output was not cleared");
                                }
                        }

                        for (byte value : databaseOutput) {
                                if (value != 0) {
                                        throw new IllegalStateException(
                                                        "Database output was not cleared");
                                }
                        }

                        Log.i(
                                        TAG,
                                        "ANDROID_PORTABLE_RESTORE_JNI_BOUNDARY=PASS");

                } finally {
                        Arrays.fill(credential, (byte) 0);
                        Arrays.fill(masterOutput, (byte) 0);
                        Arrays.fill(databaseOutput, (byte) 0);
                }
        }

        // ---------------------------------------------------------
        // Backup document picker
        // ---------------------------------------------------------

        private void openBackupPicker() {

                if (!nativeInitialized) {
                        showError("FINISHLINE is not initialized.");
                        return;
                }

                if (!restoreInProgress.compareAndSet(false, true)) {
                        return;
                }

                restoreButton.setEnabled(false);

                output.setText(
                                "FINISHLINE PORTABLE RESTORE\n\n"
                                                + "Select your .flbackup archive.");

                Intent intent = new Intent(
                                Intent.ACTION_OPEN_DOCUMENT);

                intent.addCategory(Intent.CATEGORY_OPENABLE);
                intent.setType("*/*");

                intent.putExtra(
                                Intent.EXTRA_MIME_TYPES,
                                new String[] {
                                                "application/octet-stream",
                                                "application/x-finishline-backup"
                                });

                try {
                        startActivityForResult(
                                        intent,
                                        REQUEST_SELECT_BACKUP);

                } catch (Exception error) {
                        finishRestoreAttempt(null);
                        showError(
                                        "Cannot open backup picker: "
                                                        + error.getMessage());
                }
        }

        @Override
        protected void onActivityResult(
                        int requestCode,
                        int resultCode,
                        Intent data) {
                super.onActivityResult(
                                requestCode,
                                resultCode,
                                data);

                if (requestCode != REQUEST_SELECT_BACKUP) {
                        return;
                }

                if (resultCode != RESULT_OK ||
                                data == null ||
                                data.getData() == null) {

                        finishRestoreAttempt(null);

                        output.setText(
                                        "Portable backup selection cancelled.");

                        return;
                }

                Uri archiveUri = data.getData();

                output.setText(
                                "FINISHLINE PORTABLE RESTORE\n\n"
                                                + "Copying selected backup...");

                new Thread(() -> {

                        File archive = null;

                        try {
                                archive = copyArchiveToCache(archiveUri);

                                File selectedArchive = archive;

                                runOnUiThread(
                                                () -> showCredentialTypeDialog(
                                                                selectedArchive));

                        } catch (Throwable error) {

                                Log.e(
                                                TAG,
                                                "Backup archive import failed",
                                                error);

                                if (archive != null) {
                                        archive.delete();
                                }

                                finishRestoreAttempt(null);

                                runOnUiThread(() -> showError(
                                                "Cannot import backup archive: "
                                                                + error.getMessage()));
                        }

                }, "FinishlineBackupImport").start();
        }

        private File copyArchiveToCache(Uri uri)
                        throws IOException {

                File destination = File.createTempFile(
                                "finishline-portable-",
                                ".flbackup",
                                getCacheDir());

                boolean completed = false;

                byte[] buffer = new byte[64 * 1024];

                try (
                                InputStream input = getContentResolver().openInputStream(uri);

                                FileOutputStream output = new FileOutputStream(destination)) {

                        if (input == null) {
                                throw new IOException(
                                                "Cannot open selected backup");
                        }

                        long total = 0;

                        while (true) {

                                int count = input.read(buffer);

                                if (count < 0) {
                                        break;
                                }

                                total += count;

                                if (total > MAX_ARCHIVE_BYTES) {
                                        throw new IOException(
                                                        "Backup exceeds the supported archive size");
                                }

                                output.write(buffer, 0, count);
                        }

                        output.flush();
                        output.getFD().sync();

                        if (total == 0) {
                                throw new IOException(
                                                "Selected backup archive is empty");
                        }

                        completed = true;
                        return destination;

                } finally {

                        Arrays.fill(buffer, (byte) 0);

                        if (!completed) {
                                destination.delete();
                        }
                }
        }

        // ---------------------------------------------------------
        // Recovery credential selection
        // ---------------------------------------------------------
        private void showCredentialTypeDialog(File archive) {

                if (isFinishing()) {
                        finishRestoreAttempt(archive);
                        return;
                }

                output.setText(
                                "FINISHLINE PORTABLE RESTORE\n\n"
                                                + "Backup copied successfully.\n"
                                                + "Choose your recovery credential.");

                new AlertDialog.Builder(this)
                                .setTitle("Portable Backup Recovery")
                                .setMessage(
                                                "Choose the credential used when this backup was created.")
                                .setPositiveButton(
                                                "Recovery password",
                                                (dialog, which) -> {
                                                        showCredentialEntryDialog(
                                                                        archive,
                                                                        AndroidPortableRestoreCoordinator.CREDENTIAL_PASSWORD);
                                                })
                                .setNegativeButton(
                                                "Recovery key",
                                                (dialog, which) -> {
                                                        showCredentialEntryDialog(
                                                                        archive,
                                                                        AndroidPortableRestoreCoordinator.CREDENTIAL_RECOVERY_KEY);
                                                })
                                .setNeutralButton(
                                                "Cancel",
                                                (dialog, which) -> finishRestoreAttempt(archive))
                                .setOnCancelListener(
                                                dialog -> finishRestoreAttempt(archive))
                                .show();
        }

        private void showCredentialEntryDialog(
                        File archive,
                        int credentialKind) {

                EditText input = new EditText(this);

                input.setSingleLine(true);

                input.setInputType(
                                InputType.TYPE_CLASS_TEXT
                                                | InputType.TYPE_TEXT_VARIATION_PASSWORD
                                                | InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS);

                input.setHint(
                                credentialKind == AndroidPortableRestoreCoordinator.CREDENTIAL_PASSWORD
                                                ? "Enter recovery password"
                                                : "Enter FLR1 recovery key");

                AlertDialog dialog = new AlertDialog.Builder(this)
                                .setTitle("Unlock Portable Backup")
                                .setMessage(
                                                "Your recovery credential is never written to the backup archive.")
                                .setView(input)
                                .setNegativeButton("Cancel", null)
                                .setPositiveButton("Restore", null)
                                .create();

                dialog.setOnCancelListener(
                                ignored -> finishRestoreAttempt(archive));

                dialog.setOnShowListener(ignored -> {

                        Button restore = dialog.getButton(
                                        AlertDialog.BUTTON_POSITIVE);

                        restore.setOnClickListener(view -> {

                                byte[] credential;

                                try {
                                        credential = extractCredential(input);

                                } catch (CharacterCodingException error) {
                                        input.setError(
                                                        "Invalid recovery credential encoding");
                                        return;
                                }

                                if (credential.length == 0) {
                                        Arrays.fill(credential, (byte) 0);
                                        input.setError(
                                                        "Recovery credential is required");
                                        return;
                                }

                                dialog.dismiss();

                                startPortableRestore(
                                                archive,
                                                credentialKind,
                                                credential);
                        });
                });

                dialog.show();
        }

        private byte[] extractCredential(EditText input)
                        throws CharacterCodingException {

                Editable editable = input.getText();

                char[] characters = new char[editable.length()];

                for (int i = 0; i < editable.length(); i++) {
                        characters[i] = editable.charAt(i);
                }

                try {

                        ByteBuffer encoded = StandardCharsets.UTF_8
                                        .newEncoder()
                                        .encode(CharBuffer.wrap(characters));

                        byte[] result = new byte[encoded.remaining()];

                        encoded.get(result);

                        if (encoded.hasArray()) {
                                Arrays.fill(encoded.array(), (byte) 0);
                        }

                        return result;

                } finally {

                        Arrays.fill(characters, '\0');
                        editable.clear();
                }
        }

        // ---------------------------------------------------------
        // Actual portable restoration
        // ---------------------------------------------------------

        private void startPortableRestore(
                        File archive,
                        int credentialKind,
                        byte[] credential) {

                output.setText(
                                "FINISHLINE PORTABLE RESTORE\n\n"
                                                + "Decrypting and verifying archive...\n"
                                                + "Installing protected keys...\n"
                                                + "Initializing restored profile...");

                new Thread(() -> {

                        try {

                                AndroidPortableRestoreCoordinator.RestoreResult result = restorePortableBackup(
                                                archive,
                                                credentialKind,
                                                credential);

                                Log.i(
                                                TAG,
                                                "ANDROID_PORTABLE_PROFILE_RESTORATION=PASS");

                                Log.i(
                                                TAG,
                                                "ANDROID_PORTABLE_PROFILE_ACTIVATION=PASS");

                                runOnUiThread(() -> {

                                        output.setText(
                                                        "FINISHLINE PORTABLE RESTORE\n\n"
                                                                        + "Archive decryption: PASS\n"
                                                                        + "Database restoration: PASS\n"
                                                                        + "Attachment restoration: PASS\n"
                                                                        + "Android Keystore installation: PASS\n"
                                                                        + "Go initialization: PASS\n"
                                                                        + "Active profile activation: PASS\n\n"
                                                                        + "Profile ID:\n"
                                                                        + result.profileId()
                                                                        + "\n\n"
                                                                        + "RESULT: PASS");

                                        new AlertDialog.Builder(this)
                                                        .setTitle("Restoration Successful")
                                                        .setMessage(
                                                                        "Your FINISHLINE profile has been restored and activated.")
                                                        .setPositiveButton("OK", null)
                                                        .show();
                                });

                        } catch (Throwable error) {

                                Log.e(
                                                TAG,
                                                "Portable backup restoration failed",
                                                error);

                                runOnUiThread(() -> {

                                        output.setText(
                                                        "FINISHLINE PORTABLE RESTORE FAILED\n\n"
                                                                        + Log.getStackTraceString(error));

                                        showError(
                                                        "Portable restoration failed: "
                                                                        + error.getMessage());
                                });

                        } finally {

                                Arrays.fill(credential, (byte) 0);

                                finishRestoreAttempt(archive);
                        }

                }, "FinishlinePortableRestore").start();
        }

        /**
         * Connects the Go portable restore function to the Android
         * Keystore importer and active-profile coordinator.
         *
         * Call only from a background worker thread.
         */
        public AndroidPortableRestoreCoordinator.RestoreResult restorePortableBackup(
                        File archiveFile,
                        int credentialKind,
                        byte[] credential) throws IOException, java.security.GeneralSecurityException {

                if (!nativeLoaded) {
                        throw new IOException(
                                        "FINISHLINE native library is not loaded");
                }

                AndroidPortableRestoreCoordinator.NativeBridge bridge = new AndroidPortableRestoreCoordinator.NativeBridge() {

                        @Override
                        public int restorePortable(
                                        String archivePath,
                                        String targetDirectory,
                                        int kind,
                                        byte[] recoveryCredential,
                                        byte[] masterKeyOut,
                                        byte[] databaseKeyOut) {

                                return nativeRestorePortable(
                                                archivePath,
                                                targetDirectory,
                                                kind,
                                                recoveryCredential,
                                                masterKeyOut,
                                                databaseKeyOut);
                        }

                        @Override
                        public int shutdown() {

                                synchronized (FinishlineRuntimeLock.LOCK) {

                                        int status = nativeShutdown();

                                        nativeInitialized = false;

                                        return status;
                                }
                        }

                        @Override
                        public int initialize(
                                        String dataDirectory,
                                        byte[] masterKey,
                                        byte[] databaseKey) {

                                synchronized (FinishlineRuntimeLock.LOCK) {

                                        int status = nativeInitialize(
                                                        dataDirectory,
                                                        masterKey,
                                                        databaseKey);

                                        nativeInitialized = status == 0;

                                        return status;
                                }
                        }
                };

                AndroidPortableRestoreCoordinator.RestoreResult result;

                synchronized (FinishlineRuntimeLock.LOCK) {
                        result = AndroidPortableRestoreCoordinator.restoreAndActivate(
                                        getApplicationContext(),
                                        archiveFile,
                                        credentialKind,
                                        credential,
                                        bridge);
                }

                // The restored profile may contain overdue recurrence series.
                // Queue a catch-up pass after the restored profile is active.
                RecurrenceWorkScheduler.enqueueImmediate(getApplicationContext());

                Log.i(
                                TAG,
                                "ANDROID_RECURRENCE_RESTORE_CATCHUP_ENQUEUED=PASS");

                return result;
        }

        // ---------------------------------------------------------
        // Restore cleanup and UI helpers
        // ---------------------------------------------------------

        private void finishRestoreAttempt(File archive) {

                if (archive != null && archive.exists()) {
                        if (!archive.delete()) {
                                Log.w(
                                                TAG,
                                                "Could not remove temporary imported archive");
                        }
                }

                restoreInProgress.set(false);

                runOnUiThread(() -> {
                        if (restoreButton != null) {
                                restoreButton.setEnabled(
                                                nativeInitialized && nativeLoaded);
                        }
                });
        }

        private void showError(String message) {

                if (isFinishing()) {
                        return;
                }

                new AlertDialog.Builder(this)
                                .setTitle("FINISHLINE")
                                .setMessage(message)
                                .setPositiveButton("OK", null)
                                .show();
        }

        // ---------------------------------------------------------
        // Activity shutdown
        // ---------------------------------------------------------

        @Override
        protected void onDestroy() {

                // Do not interfere with a restore operation currently
                // switching between the previous and restored profiles.
                if (!restoreInProgress.get()) {

                        synchronized (FinishlineRuntimeLock.LOCK) {

                                if (nativeInitialized && nativeLoaded) {

                                        int status = nativeShutdown();

                                        if (status != 0) {
                                                Log.e(
                                                                TAG,
                                                                "Native shutdown failed: " + status);
                                        }

                                        nativeInitialized = false;
                                }
                        }
                }

                super.onDestroy();
        }
}
