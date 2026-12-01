
package com.finishline.runtime.security;

import android.content.Context;

import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.security.GeneralSecurityException;
import java.security.SecureRandom;
import java.security.MessageDigest;
import java.util.Arrays;

public final class AndroidKeyStoreBlobStoreSmokeTest {

    private static final String TEST_KEY_ID =
            "finishline.android.runtime.keystore.smoke.v1";

    private AndroidKeyStoreBlobStoreSmokeTest() {
    }

    public static String run(Context context) throws Exception {

        byte[] masterKey = null;
        byte[] loadedKey = null;
        byte[] replacementKey = new byte[32];

        SecureRandom random = new SecureRandom();

        try {

            // Load an existing test key or initialize it once.
            masterKey = AndroidKeyStoreBlobStore.load(
                    context,
                    TEST_KEY_ID
            );

            if (masterKey == null) {

                masterKey = new byte[32];
                random.nextBytes(masterKey);

                AndroidKeyStoreBlobStore.create(
                        context,
                        TEST_KEY_ID,
                        masterKey
                );
            }

            if (masterKey.length != 32) {
                throw new GeneralSecurityException(
                        "Invalid loaded master key length"
                );
            }

            // Verify persistent reopening.
            loadedKey = AndroidKeyStoreBlobStore.load(
                    context,
                    TEST_KEY_ID
            );

            if (loadedKey == null ||
                    !MessageDigest.isEqual(masterKey, loadedKey)) {

                throw new GeneralSecurityException(
                        "Android Keystore round trip failed"
                );
            }

            // Verify that an existing key cannot be overwritten.
            random.nextBytes(replacementKey);

            boolean overwriteRejected = false;

            try {
                AndroidKeyStoreBlobStore.create(
                        context,
                        TEST_KEY_ID,
                        replacementKey
                );

            } catch (
                    AndroidKeyStoreBlobStore.AlreadyExistsException expected
            ) {
                overwriteRejected = true;
            }

            if (!overwriteRejected) {
                throw new GeneralSecurityException(
                        "Existing master key was overwritten"
                );
            }

            // Verify that the protected file does not contain
            // the plaintext master key.
            File protectedFile =
                    AndroidKeyStoreBlobStore.storageFileForTesting(
                            context,
                            TEST_KEY_ID
                    );

            byte[] fileContents = readFile(protectedFile);

            try {
                if (contains(fileContents, masterKey)) {
                    throw new GeneralSecurityException(
                            "Plaintext master key found in storage"
                    );
                }
            } finally {
                Arrays.fill(fileContents, (byte) 0);
            }

            // Verify that modified ciphertext is rejected.
            byte[] originalFile = readFile(protectedFile);

            try {

                byte[] corruptedFile = originalFile.clone();

                corruptedFile[corruptedFile.length - 1] ^= 0x01;

                writeFile(protectedFile, corruptedFile);

                boolean tamperingRejected = false;

                try {
                    byte[] result = AndroidKeyStoreBlobStore.load(
                            context,
                            TEST_KEY_ID
                    );

                    if (result != null) {
                        Arrays.fill(result, (byte) 0);
                    }

                } catch (
                        GeneralSecurityException |
                        IOException expected
                ) {
                    tamperingRejected = true;
                }

                if (!tamperingRejected) {
                    throw new GeneralSecurityException(
                            "Tampered protected key was accepted"
                    );
                }

            } finally {

                // Restore the original test data even if the
                // tampering test fails.
                writeFile(protectedFile, originalFile);

                Arrays.fill(originalFile, (byte) 0);
            }

            // Verify the original key still loads.
            byte[] finalKey = AndroidKeyStoreBlobStore.load(
                    context,
                    TEST_KEY_ID
            );

            try {
                if (finalKey == null ||
                        !MessageDigest.isEqual(masterKey, finalKey)) {

                    throw new GeneralSecurityException(
                            "Original key failed after tampering test"
                    );
                }
            } finally {
                if (finalKey != null) {
                    Arrays.fill(finalKey, (byte) 0);
                }
            }

            return
                    "ANDROID KEYSTORE RUNTIME TEST\n\n" +
                    "Keystore key creation/loading: PASS\n" +
                    "Persistent key reopening: PASS\n" +
                    "No-overwrite protection: PASS\n" +
                    "No plaintext master-key storage: PASS\n" +
                    "Ciphertext tampering rejection: PASS\n" +
                    "Original key preservation: PASS\n\n" +
                    "RESULT: PASS";

        } finally {

            if (masterKey != null) {
                Arrays.fill(masterKey, (byte) 0);
            }

            if (loadedKey != null) {
                Arrays.fill(loadedKey, (byte) 0);
            }

            Arrays.fill(replacementKey, (byte) 0);
        }
    }

    private static byte[] readFile(File file) throws IOException {

        try (FileInputStream input = new FileInputStream(file)) {

            byte[] contents = new byte[(int) file.length()];

            int offset = 0;

            while (offset < contents.length) {
                int count = input.read(
                        contents,
                        offset,
                        contents.length - offset
                );

                if (count < 0) {
                    throw new IOException(
                            "Unexpected end of test file"
                    );
                }

                offset += count;
            }

            return contents;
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
