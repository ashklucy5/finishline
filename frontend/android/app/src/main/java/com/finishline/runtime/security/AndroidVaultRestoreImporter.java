package com.finishline.runtime.security;

import android.content.Context;

import java.io.File;
import java.io.IOException;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.util.Arrays;

public final class AndroidVaultRestoreImporter {

    private static final int KEY_SIZE = 32;

    private static final String MASTER_PREFIX =
            "vault-master:profile:";

    private static final String DATABASE_PREFIX =
            "database:profile:";

    private AndroidVaultRestoreImporter() {
    }

    public static final class RestoredKeys implements AutoCloseable {

        private final String dataDirectory;
        private final String profileId;
        private final byte[] masterKey;
        private final byte[] databaseKey;

        private RestoredKeys(
                String dataDirectory,
                String profileId,
                byte[] masterKey,
                byte[] databaseKey
        ) {
            this.dataDirectory = dataDirectory;
            this.profileId = profileId;
            this.masterKey = masterKey;
            this.databaseKey = databaseKey;
        }

        public String dataDirectory() {
            return dataDirectory;
        }

        public String profileId() {
            return profileId;
        }

        public byte[] masterKey() {
            return masterKey;
        }

        public byte[] databaseKey() {
            return databaseKey;
        }

        @Override
        public void close() {
            Arrays.fill(masterKey, (byte) 0);
            Arrays.fill(databaseKey, (byte) 0);
        }
    }

    public static final class KeyConflictException
            extends GeneralSecurityException {

        public KeyConflictException(String message) {
            super(message);
        }
    }

    /**
     * Installs keys recovered from a successfully verified Go backup restore.
     *
     * The profile directory must already contain:
     * - finishline.db
     * - vault/vault.metadata.json
     *
     * Installation is idempotent: retrying with the same keys succeeds,
     * while different keys cannot overwrite an existing profile.
     */
    public static RestoredKeys installAndLoad(
            Context context,
            File profileDirectory,
            String profileId,
            byte[] masterKey,
            byte[] databaseKey
    ) throws GeneralSecurityException, IOException {

        validateInputs(
                context,
                profileDirectory,
                profileId,
                masterKey,
                databaseKey
        );

        validateRestoredProfile(profileDirectory);

        byte[] masterCopy = masterKey.clone();
        byte[] databaseCopy = databaseKey.clone();

        try {

            installOrVerify(
                    context,
                    masterKeyId(profileId),
                    masterCopy
            );

            installOrVerify(
                    context,
                    databaseKeyId(profileId),
                    databaseCopy
            );

            return loadExisting(
                    context,
                    profileDirectory,
                    profileId
            );

        } finally {
            Arrays.fill(masterCopy, (byte) 0);
            Arrays.fill(databaseCopy, (byte) 0);
        }
    }

    /**
     * Loads previously installed keys for an existing restored profile.
     * Never creates replacement keys.
     */
    public static RestoredKeys loadExisting(
            Context context,
            File profileDirectory,
            String profileId
    ) throws GeneralSecurityException, IOException {

        if (context == null) {
            throw new IllegalArgumentException(
                    "Android context is required"
            );
        }

        validateProfileId(profileId);
        validateRestoredProfile(profileDirectory);

        File canonicalDirectory =
                profileDirectory.getCanonicalFile();

        byte[] masterKey = AndroidKeyStoreBlobStore.load(
                context,
                masterKeyId(profileId)
        );

        if (masterKey == null) {
            throw new GeneralSecurityException(
                    "Restored profile master key is missing"
            );
        }

        try {

            validateKey(masterKey);

            byte[] databaseKey = AndroidKeyStoreBlobStore.load(
                    context,
                    databaseKeyId(profileId)
            );

            if (databaseKey == null) {
                throw new GeneralSecurityException(
                        "Restored profile database key is missing"
                );
            }

            try {

                validateKey(databaseKey);

                return new RestoredKeys(
                        canonicalDirectory.getAbsolutePath(),
                        profileId,
                        masterKey,
                        databaseKey
                );

            } catch (
                    GeneralSecurityException |
                    RuntimeException error
            ) {
                Arrays.fill(databaseKey, (byte) 0);
                throw error;
            }

        } catch (
                GeneralSecurityException |
                IOException |
                RuntimeException error
        ) {
            Arrays.fill(masterKey, (byte) 0);
            throw error;
        }
    }

    private static void installOrVerify(
            Context context,
            String keyId,
            byte[] candidate
    ) throws GeneralSecurityException, IOException {

        byte[] existing = AndroidKeyStoreBlobStore.load(
                context,
                keyId
        );

        if (existing != null) {
            try {
                requireSameKey(existing, candidate, keyId);
                return;
            } finally {
                Arrays.fill(existing, (byte) 0);
            }
        }

        try {

            AndroidKeyStoreBlobStore.create(
                    context,
                    keyId,
                    candidate
            );

        } catch (
                AndroidKeyStoreBlobStore.AlreadyExistsException race
        ) {

            // Another process may have installed the same key.
            byte[] winner = AndroidKeyStoreBlobStore.load(
                    context,
                    keyId
            );

            if (winner == null) {
                throw new IOException(
                        "Protected key installation race could not be resolved",
                        race
                );
            }

            try {
                requireSameKey(winner, candidate, keyId);
            } finally {
                Arrays.fill(winner, (byte) 0);
            }
        }

        // Independently verify the published key.
        byte[] verified = AndroidKeyStoreBlobStore.load(
                context,
                keyId
        );

        if (verified == null) {
            throw new GeneralSecurityException(
                    "Installed Android Keystore key cannot be reopened"
            );
        }

        try {
            requireSameKey(verified, candidate, keyId);
        } finally {
            Arrays.fill(verified, (byte) 0);
        }
    }

    private static void requireSameKey(
            byte[] existing,
            byte[] expected,
            String keyId
    ) throws GeneralSecurityException {

        if (!MessageDigest.isEqual(existing, expected)) {
            throw new KeyConflictException(
                    "A different protected key already exists for "
                            + keyId
            );
        }
    }

    private static void validateInputs(
            Context context,
            File profileDirectory,
            String profileId,
            byte[] masterKey,
            byte[] databaseKey
    ) throws GeneralSecurityException {

        if (context == null) {
            throw new IllegalArgumentException(
                    "Android context is required"
            );
        }

        validateProfileId(profileId);

        if (profileDirectory == null) {
            throw new IllegalArgumentException(
                    "Restored profile directory is required"
            );
        }

        if (masterKey == null || masterKey.length != KEY_SIZE) {
            throw new GeneralSecurityException(
                    "Restored master key must contain exactly 32 bytes"
            );
        }

        if (databaseKey == null || databaseKey.length != KEY_SIZE) {
            throw new GeneralSecurityException(
                    "Restored database key must contain exactly 32 bytes"
            );
        }
    }

    private static void validateProfileId(String profileId) {

        if (profileId == null ||
                !profileId.matches("[A-Za-z0-9_-]{1,64}")) {

            throw new IllegalArgumentException(
                    "Invalid FINISHLINE profile ID"
            );
        }
    }

    private static void validateKey(byte[] key)
            throws GeneralSecurityException {

        if (key.length != KEY_SIZE) {
            throw new GeneralSecurityException(
                    "Invalid protected profile key length"
            );
        }
    }

    private static void validateRestoredProfile(
            File profileDirectory
    ) throws IOException {

        if (profileDirectory == null ||
                !profileDirectory.isDirectory()) {

            throw new IOException(
                    "Restored profile directory does not exist"
            );
        }

        File database = new File(
                profileDirectory,
                "finishline.db"
        );

        File metadata = new File(
                profileDirectory,
                "vault/vault.metadata.json"
        );

        if (!database.isFile() || !metadata.isFile()) {
            throw new IOException(
                    "Restored database or vault metadata is missing"
            );
        }
    }

    static String masterKeyId(String profileId) {
        return MASTER_PREFIX + profileId;
    }

    static String databaseKeyId(String profileId) {
        return DATABASE_PREFIX + profileId;
    }
}
