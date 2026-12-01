
package com.finishline.runtime.security;

import android.content.Context;
import android.util.AtomicFile;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;

public final class AndroidActiveProfileStore {

    private static final String ACTIVE_PROFILE_FILENAME =
            "active-profile";

    private AndroidActiveProfileStore() {
    }

    public static File profileDirectory(
            Context context,
            String profileId
    ) {
        if (context == null) {
            throw new IllegalArgumentException(
                    "Android context is required"
            );
        }

        validateProfileId(profileId);

        return new File(
                new File(
                        context.getNoBackupFilesDir(),
                        "finishline/profiles"
                ),
                profileId
        );
    }

    public static String load(Context context)
            throws IOException {

        AtomicFile file = activeProfileFile(context);

        if (!file.getBaseFile().exists()) {
            return null;
        }

        try (
                FileInputStream input = file.openRead();
                ByteArrayOutputStream output =
                        new ByteArrayOutputStream()
        ) {

            byte[] buffer = new byte[64];
            int total = 0;

            while (true) {

                int count = input.read(buffer);

                if (count < 0) {
                    break;
                }

                total += count;

                if (total > 64) {
                    throw new IOException(
                            "Active profile identifier is too large"
                    );
                }

                output.write(buffer, 0, count);
            }

            String profileId = new String(
                    output.toByteArray(),
                    StandardCharsets.US_ASCII
            );

            try {
                validateProfileId(profileId);
            } catch (IllegalArgumentException error) {
                throw new IOException(
                        "Active profile identifier is invalid",
                        error
                );
            }

            return profileId;
        }
    }

    /**
     * Activates a restored profile only after its protected keys
     * can be reopened and its database and metadata exist.
     */
    public static void activate(
            Context context,
            String profileId
    ) throws IOException {

        validateProfileId(profileId);

        File profileDirectory = profileDirectory(
                context,
                profileId
        );

        try (
                AndroidVaultRestoreImporter.RestoredKeys ignored =
                        AndroidVaultRestoreImporter.loadExisting(
                                context,
                                profileDirectory,
                                profileId
                        )
        ) {
            // Successful loading confirms the profile is available.
        } catch (java.security.GeneralSecurityException error) {
            throw new IOException(
                    "Cannot activate profile with unavailable protected keys",
                    error
            );
        }

        AtomicFile file = activeProfileFile(context);

        FileOutputStream output = null;

        try {

            output = file.startWrite();

            byte[] contents = profileId.getBytes(
                    StandardCharsets.US_ASCII
            );

            try {
                output.write(contents);
                output.flush();
                output.getFD().sync();
            } finally {
                java.util.Arrays.fill(contents, (byte) 0);
            }

            file.finishWrite(output);
            output = null;

        } catch (IOException error) {

            if (output != null) {
                file.failWrite(output);
            }

            throw new IOException(
                    "Cannot persist active FINISHLINE profile",
                    error
            );
        }
    }

    private static AtomicFile activeProfileFile(
            Context context
    ) throws IOException {

        if (context == null) {
            throw new IllegalArgumentException(
                    "Android context is required"
            );
        }

        File directory = new File(
                context.getNoBackupFilesDir(),
                "finishline/profiles"
        );

        if (!directory.exists() && !directory.mkdirs()) {
            throw new IOException(
                    "Cannot create FINISHLINE profile directory"
            );
        }

        return new AtomicFile(
                new File(
                        directory,
                        ACTIVE_PROFILE_FILENAME
                )
        );
    }

    private static void validateProfileId(String profileId) {

        if (profileId == null ||
                !profileId.matches("[A-Za-z0-9_-]{1,64}")) {

            throw new IllegalArgumentException(
                    "Invalid FINISHLINE profile ID"
            );
        }
    }
}
