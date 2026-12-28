package com.finishline.runtime.security;

import android.content.Context;

import java.io.File;
import java.io.IOException;
import java.security.GeneralSecurityException;
import java.security.SecureRandom;
import java.util.Arrays;

public final class AndroidVaultBootstrap {

    private static final String MASTER_KEY_ID = "vault-master:default";

    private static final String DATABASE_KEY_ID = "database:default";

    private static final int KEY_SIZE = 32;

    private static final SecureRandom RANDOM = new SecureRandom();

    private AndroidVaultBootstrap() {
    }

    public static final class Keys implements AutoCloseable {

        private final String dataDirectory;
        private final byte[] masterKey;
        private final byte[] databaseKey;

        private Keys(
                String dataDirectory,
                byte[] masterKey,
                byte[] databaseKey) {
            this.dataDirectory = dataDirectory;
            this.masterKey = masterKey;
            this.databaseKey = databaseKey;
        }

        public String dataDirectory() {
            return dataDirectory;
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

    public static Keys loadOrCreate(Context context)
            throws GeneralSecurityException, IOException {

        if (context == null) {
            throw new IllegalArgumentException(
                    "Android context is required");
        }

        // Prefer an explicitly activated restored profile.
        // If no restored profile is active, preserve the existing
        // default-profile initialization behavior.
        String activeProfileId = AndroidActiveProfileStore.load(context);

        if (activeProfileId != null &&
                !"default".equals(activeProfileId)) {

            File restoredDirectory = AndroidActiveProfileStore.profileDirectory(
                    context,
                    activeProfileId);

            try (
                    AndroidVaultRestoreImporter.RestoredKeys restored = AndroidVaultRestoreImporter.loadExisting(
                            context,
                            restoredDirectory,
                            activeProfileId)) {

                return new Keys(
                        restored.dataDirectory(),
                        restored.masterKey().clone(),
                        restored.databaseKey().clone());
            }
        }

        return loadDefault(context);
    }

    public static Keys loadDefault(Context context)
            throws GeneralSecurityException, IOException {

        if (context == null) {
            throw new IllegalArgumentException(
                    "Android context is required");
        }

        File dataDirectory = context.getNoBackupFilesDir();

        File databaseFile = new File(
                dataDirectory,
                "finishline.db");

        File metadataFile = new File(
                dataDirectory,
                "vault/vault.metadata.json");

        boolean databaseExists = databaseStateExists(databaseFile);
        boolean metadataExists = metadataFile.exists();

        if (databaseExists && !metadataExists) {
            throw new GeneralSecurityException(
                    "Database exists but vault metadata is missing. "
                            + "Refusing to initialize a replacement vault.");
        }

        byte[] masterKey = null;
        byte[] databaseKey = null;

        try {

            masterKey = loadOrCreateKey(
                    context,
                    MASTER_KEY_ID,
                    !metadataExists && !databaseExists);

            databaseKey = loadOrCreateKey(
                    context,
                    DATABASE_KEY_ID,
                    !databaseExists);

            return new Keys(
                    dataDirectory.getAbsolutePath(),
                    masterKey,
                    databaseKey);

        } catch (
                GeneralSecurityException | IOException | RuntimeException error) {

            if (masterKey != null) {
                Arrays.fill(masterKey, (byte) 0);
            }

            if (databaseKey != null) {
                Arrays.fill(databaseKey, (byte) 0);
            }

            throw error;
        }
    }

    private static byte[] loadOrCreateKey(
            Context context,
            String keyId,
            boolean allowCreate) throws GeneralSecurityException, IOException {

        byte[] existing = AndroidKeyStoreBlobStore.load(
                context,
                keyId);

        if (existing != null) {
            validateKey(existing);
            return existing;
        }

        if (!allowCreate) {
            throw new GeneralSecurityException(
                    "Protected key is missing: " + keyId
                            + ". Refusing to generate a replacement.");
        }

        byte[] candidate = new byte[KEY_SIZE];

        RANDOM.nextBytes(candidate);

        try {

            try {

                AndroidKeyStoreBlobStore.create(
                        context,
                        keyId,
                        candidate);

                return candidate.clone();

            } catch (AndroidKeyStoreBlobStore.AlreadyExistsException race) {

                // Another process initialized the key first.
                byte[] winner = AndroidKeyStoreBlobStore.load(
                        context,
                        keyId);

                if (winner == null) {
                    throw new IOException(
                            "Protected key creation race could not be resolved",
                            race);
                }

                validateKey(winner);
                return winner;
            }

        } finally {
            Arrays.fill(candidate, (byte) 0);
        }
    }

    private static void validateKey(byte[] key)
            throws GeneralSecurityException {

        if (key.length != KEY_SIZE) {
            Arrays.fill(key, (byte) 0);

            throw new GeneralSecurityException(
                    "Invalid protected key length");
        }
    }

    private static boolean databaseStateExists(File databaseFile) {

        File wal = new File(
                databaseFile.getAbsolutePath() + "-wal");

        File shm = new File(
                databaseFile.getAbsolutePath() + "-shm");

        return databaseFile.exists()
                || wal.exists()
                || shm.exists();
    }
}
