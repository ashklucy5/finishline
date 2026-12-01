
package com.finishline.runtime.security;

import android.content.Context;

import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.security.GeneralSecurityException;
import java.util.Arrays;

public final class AndroidVaultRestoreSmokeTest {

    private static final String TEST_PROFILE_ID =
            "android-restore-smoke-v1";

    private AndroidVaultRestoreSmokeTest() {
    }

    public static String run(Context context) throws Exception {

        byte[] masterKey = createTestKey(0x41);
        byte[] databaseKey = createTestKey(0x52);
        byte[] wrongMasterKey = masterKey.clone();

        wrongMasterKey[0] ^= 0x01;

        try {

            File profileDirectory = new File(
                    context.getNoBackupFilesDir(),
                    "finishline/restore-smoke/" + TEST_PROFILE_ID
            );

            prepareFixture(profileDirectory);

            // First installation or safe idempotent retry.
            try (
                    AndroidVaultRestoreImporter.RestoredKeys restored =
                            AndroidVaultRestoreImporter.installAndLoad(
                                    context,
                                    profileDirectory,
                                    TEST_PROFILE_ID,
                                    masterKey,
                                    databaseKey
                            )
            ) {

                requireEqual(
                        masterKey,
                        restored.masterKey(),
                        "Installed master key mismatch"
                );

                requireEqual(
                        databaseKey,
                        restored.databaseKey(),
                        "Installed database key mismatch"
                );
            }

            // Verify persistent reopening without creating replacement keys.
            try (
                    AndroidVaultRestoreImporter.RestoredKeys reopened =
                            AndroidVaultRestoreImporter.loadExisting(
                                    context,
                                    profileDirectory,
                                    TEST_PROFILE_ID
                            )
            ) {

                requireEqual(
                        masterKey,
                        reopened.masterKey(),
                        "Reopened master key mismatch"
                );

                requireEqual(
                        databaseKey,
                        reopened.databaseKey(),
                        "Reopened database key mismatch"
                );
            }

            // Verify that a different master key cannot replace
            // the protected key belonging to this profile.
            boolean overwriteRejected = false;

            try (
                    AndroidVaultRestoreImporter.RestoredKeys ignored =
                            AndroidVaultRestoreImporter.installAndLoad(
                                    context,
                                    profileDirectory,
                                    TEST_PROFILE_ID,
                                    wrongMasterKey,
                                    databaseKey
                            )
            ) {

                throw new GeneralSecurityException(
                        "Different master key was accepted"
                );

            } catch (
                    AndroidVaultRestoreImporter.KeyConflictException expected
            ) {
                overwriteRejected = true;
            }

            if (!overwriteRejected) {
                throw new GeneralSecurityException(
                        "Profile key overwrite protection failed"
                );
            }

            // Verify that protected blob files do not contain
            // either recovered key in plaintext.
            File masterBlob =
                    AndroidKeyStoreBlobStore.storageFileForTesting(
                            context,
                            AndroidVaultRestoreImporter.masterKeyId(
                                    TEST_PROFILE_ID
                            )
                    );

            File databaseBlob =
                    AndroidKeyStoreBlobStore.storageFileForTesting(
                            context,
                            AndroidVaultRestoreImporter.databaseKeyId(
                                    TEST_PROFILE_ID
                            )
                    );

            byte[] masterContents = readFile(masterBlob);
            byte[] databaseContents = readFile(databaseBlob);

            try {

                if (contains(masterContents, masterKey)) {
                    throw new GeneralSecurityException(
                            "Plaintext master key found in protected storage"
                    );
                }

                if (contains(databaseContents, databaseKey)) {
                    throw new GeneralSecurityException(
                            "Plaintext database key found in protected storage"
                    );
                }

            } finally {
                Arrays.fill(masterContents, (byte) 0);
                Arrays.fill(databaseContents, (byte) 0);
            }

            return
                    "ANDROID RESTORE KEY IMPORT\n\n" +
                    "Profile-specific key installation: PASS\n" +
                    "Persistent master-key reopening: PASS\n" +
                    "Persistent database-key reopening: PASS\n" +
                    "No-overwrite protection: PASS\n" +
                    "No plaintext key storage: PASS\n\n" +
                    "RESULT: PASS";

        } finally {

            Arrays.fill(masterKey, (byte) 0);
            Arrays.fill(databaseKey, (byte) 0);
            Arrays.fill(wrongMasterKey, (byte) 0);
        }
    }

    private static byte[] createTestKey(int seed) {

        byte[] key = new byte[32];

        for (int i = 0; i < key.length; i++) {
            key[i] = (byte) (seed + i);
        }

        return key;
    }

    private static void prepareFixture(File profileDirectory)
            throws IOException {

        File vaultDirectory = new File(
                profileDirectory,
                "vault"
        );

        if (!vaultDirectory.exists() &&
                !vaultDirectory.mkdirs()) {

            throw new IOException(
                    "Cannot create restore smoke-test vault directory"
            );
        }

        File database = new File(
                profileDirectory,
                "finishline.db"
        );

        File metadata = new File(
                vaultDirectory,
                "vault.metadata.json"
        );

        if (!database.exists()) {
            writeFile(
                    database,
                    "RESTORE DATABASE FIXTURE".getBytes()
            );
        }

        if (!metadata.exists()) {
            writeFile(
                    metadata,
                    "{}".getBytes()
            );
        }
    }

    private static void writeFile(
            File file,
            byte[] contents
    ) throws IOException {

        try (FileOutputStream output = new FileOutputStream(file)) {
            output.write(contents);
            output.flush();
            output.getFD().sync();
        }
    }

    private static byte[] readFile(File file) throws IOException {

        if (!file.isFile() || file.length() > 4096) {
            throw new IOException(
                    "Invalid protected-key test file"
            );
        }

        byte[] contents = new byte[(int) file.length()];

        try (FileInputStream input = new FileInputStream(file)) {

            int offset = 0;

            while (offset < contents.length) {

                int count = input.read(
                        contents,
                        offset,
                        contents.length - offset
                );

                if (count < 0) {
                    throw new IOException(
                            "Unexpected end of protected-key test file"
                    );
                }

                offset += count;
            }
        }

        return contents;
    }

    private static void requireEqual(
            byte[] expected,
            byte[] actual,
            String message
    ) throws GeneralSecurityException {

        if (!java.security.MessageDigest.isEqual(expected, actual)) {
            throw new GeneralSecurityException(message);
        }
    }

    private static boolean contains(
            byte[] source,
            byte[] target
    ) {

        if (target.length == 0 || target.length > source.length) {
            return false;
        }

        for (int i = 0; i <= source.length - target.length; i++) {

            boolean match = true;

            for (int j = 0; j < target.length; j++) {

                if (source[i + j] != target[j]) {
                    match = false;
                    break;
                }
            }

            if (match) {
                return true;
            }
        }

        return false;
    }
}
