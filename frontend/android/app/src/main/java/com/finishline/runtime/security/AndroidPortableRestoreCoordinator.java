package com.finishline.runtime.security;

import android.content.Context;

import java.io.File;
import java.io.IOException;
import java.security.GeneralSecurityException;
import java.util.Arrays;
import java.util.UUID;

public final class AndroidPortableRestoreCoordinator {

    public static final int CREDENTIAL_PASSWORD = 1;
    public static final int CREDENTIAL_RECOVERY_KEY = 2;

    private static final int KEY_SIZE = 32;

    private AndroidPortableRestoreCoordinator() {
    }

    /**
     * Native operations supplied by MainActivity.
     */
    public interface NativeBridge {

        int restorePortable(
                String archivePath,
                String targetDirectory,
                int credentialKind,
                byte[] credential,
                byte[] masterKeyOut,
                byte[] databaseKeyOut
        );

        int shutdown();

        int initialize(
                String dataDirectory,
                byte[] masterKey,
                byte[] databaseKey
        );
    }

    public static final class RestoreResult {

        private final String profileId;
        private final String dataDirectory;

        private RestoreResult(
                String profileId,
                String dataDirectory
        ) {
            this.profileId = profileId;
            this.dataDirectory = dataDirectory;
        }

        public String profileId() {
            return profileId;
        }

        public String dataDirectory() {
            return dataDirectory;
        }
    }

    /**
     * Restores an FLBKUP02 archive, imports its keys into Android
     * Keystore, initializes Go with the restored profile, and only
     * then changes the persistent active-profile marker.
     *
     * IMPORTANT:
     * Call this method from a background worker thread.
     *
     * The credential array is consumed and cleared by this method.
     */
    public static RestoreResult restoreAndActivate(
            Context context,
            File archiveFile,
            int credentialKind,
            byte[] credential,
            NativeBridge bridge
    ) throws IOException, GeneralSecurityException {

        validateArguments(
                context,
                archiveFile,
                credentialKind,
                credential,
                bridge
        );

        File canonicalArchive = archiveFile.getCanonicalFile();

        if (!canonicalArchive.isFile()) {
            throw new IOException(
                    "Portable backup archive does not exist"
            );
        }

        // Preserve the currently active profile for rollback.
        try (
                AndroidVaultBootstrap.Keys previous =
                        AndroidVaultBootstrap.loadOrCreate(context)
        ) {

            String profileId = UUID.randomUUID()
                    .toString()
                    .replace("-", "");

            File targetDirectory =
                    AndroidActiveProfileStore.profileDirectory(
                            context,
                            profileId
                    ).getCanonicalFile();

            File profilesDirectory = targetDirectory.getParentFile();

            if (profilesDirectory == null) {
                throw new IOException(
                        "Invalid restored profile directory"
                );
            }

            if (!profilesDirectory.exists() &&
                    !profilesDirectory.mkdirs()) {

                throw new IOException(
                        "Cannot create restored profiles directory"
                );
            }

            if (targetDirectory.exists()) {
                throw new IOException(
                        "Restored profile destination already exists"
                );
            }

            byte[] masterKey = new byte[KEY_SIZE];
            byte[] databaseKey = new byte[KEY_SIZE];

            try {

                // STEP 1: Ask Go to decrypt, verify and publish
                // the portable backup into the new profile directory.
                int restoreStatus = bridge.restorePortable(
                        canonicalArchive.getAbsolutePath(),
                        targetDirectory.getAbsolutePath(),
                        credentialKind,
                        credential,
                        masterKey,
                        databaseKey
                );

                if (restoreStatus != 0) {
                    throw new IOException(
                            "Go portable restoration failed with status "
                                    + restoreStatus
                    );
                }

                if (!targetDirectory.isDirectory()) {
                    throw new IOException(
                            "Go reported success but restored profile is missing"
                    );
                }

                // STEP 2: Install recovered keys into Android Keystore.
                try (
                        AndroidVaultRestoreImporter.RestoredKeys restored =
                                AndroidVaultRestoreImporter.installAndLoad(
                                        context,
                                        targetDirectory,
                                        profileId,
                                        masterKey,
                                        databaseKey
                                )
                ) {

                    // STEP 3: Stop the currently running profile.
                    int shutdownStatus = bridge.shutdown();

                    if (shutdownStatus != 0) {

                        int rollbackStatus = bridge.initialize(
                                previous.dataDirectory(),
                                previous.masterKey(),
                                previous.databaseKey()
                        );

                        throw new IOException(
                                "Cannot shut down previous Go runtime. "
                                        + "Rollback status: "
                                        + rollbackStatus
                                        + ", shutdown status: "
                                        + shutdownStatus
                        );
                    }

                    // STEP 4: Initialize Go using the restored profile.
                    int initializeStatus = bridge.initialize(
                            restored.dataDirectory(),
                            restored.masterKey(),
                            restored.databaseKey()
                    );

                    if (initializeStatus != 0) {

                        int rollbackStatus = bridge.initialize(
                                previous.dataDirectory(),
                                previous.masterKey(),
                                previous.databaseKey()
                        );

                        if (rollbackStatus != 0) {
                            throw new IOException(
                                    "Restored profile initialization failed "
                                            + initializeStatus
                                            + "; previous profile rollback "
                                            + "also failed: "
                                            + rollbackStatus
                            );
                        }

                        throw new IOException(
                                "Restored Go profile initialization failed: "
                                        + initializeStatus
                                        + ". Previous profile was recovered."
                        );
                    }

                    // STEP 5: Only after Go successfully opens the
                    // restored database do we switch active profiles.
                    try {

                        AndroidActiveProfileStore.activate(
                                context,
                                profileId
                        );

                    } catch (IOException activationError) {

                        // The old active-profile marker remains unchanged.
                        // Shut down the restored profile and recover the old one.
                        int rollbackShutdown = bridge.shutdown();

                        int rollbackInitialize = bridge.initialize(
                                previous.dataDirectory(),
                                previous.masterKey(),
                                previous.databaseKey()
                        );

                        IOException failure = new IOException(
                                "Cannot activate restored profile. "
                                        + "Rollback shutdown status: "
                                        + rollbackShutdown
                                        + ", rollback initialization status: "
                                        + rollbackInitialize,
                                activationError
                        );

                        if (rollbackInitialize != 0) {
                            failure.addSuppressed(
                                    new IOException(
                                            "Previous profile could not be reopened"
                                    )
                            );
                        }

                        throw failure;
                    }
                }

                return new RestoreResult(
                        profileId,
                        targetDirectory.getAbsolutePath()
                );

            } finally {

                // JNI may also clear the credential array.
                // Clear all Java-side recovery material regardless.
                Arrays.fill(credential, (byte) 0);
                Arrays.fill(masterKey, (byte) 0);
                Arrays.fill(databaseKey, (byte) 0);
            }
        }
    }

    private static void validateArguments(
            Context context,
            File archiveFile,
            int credentialKind,
            byte[] credential,
            NativeBridge bridge
    ) {

        if (context == null) {
            throw new IllegalArgumentException(
                    "Android context is required"
            );
        }

        if (archiveFile == null) {
            throw new IllegalArgumentException(
                    "Portable backup archive is required"
            );
        }

        if (credentialKind != CREDENTIAL_PASSWORD &&
                credentialKind != CREDENTIAL_RECOVERY_KEY) {

            throw new IllegalArgumentException(
                    "Unsupported recovery credential type"
            );
        }

        if (credential == null ||
                credential.length == 0 ||
                credential.length > 1024) {

            throw new IllegalArgumentException(
                    "Invalid recovery credential length"
            );
        }

        if (bridge == null) {
            throw new IllegalArgumentException(
                    "Native Go bridge is required"
            );
        }
    }
}
