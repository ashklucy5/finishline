
package com.finishline.runtime.security;

import android.content.Context;
import android.os.Build;
import android.security.KeyPairGeneratorSpec;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.system.ErrnoException;
import android.system.Os;
import android.system.OsConstants;
import java.io.RandomAccessFile;
import java.nio.channels.FileChannel;
import java.nio.channels.FileLock;
import java.io.File;
import java.io.FileDescriptor;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.math.BigInteger;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.Key;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.security.KeyStore;
import java.security.MessageDigest;
import java.security.PrivateKey;
import java.security.cert.Certificate;
import java.security.spec.MGF1ParameterSpec;
import java.util.Arrays;
import java.util.Date;

import javax.crypto.Cipher;
import javax.crypto.spec.OAEPParameterSpec;
import javax.crypto.spec.PSource;
import javax.security.auth.x500.X500Principal;

public final class AndroidKeyStoreBlobStore {

        private static final Object LOCK = new Object();

        private static final String ANDROID_KEYSTORE = "AndroidKeyStore";

        private static final String CIPHER_TRANSFORMATION = "RSA/ECB/OAEPPadding";

        private static final int MASTER_KEY_SIZE = 32;
        private static final int RSA_KEY_SIZE = 2048;
        private static final int RSA_CIPHERTEXT_SIZE = 256;

        private static final int FILE_VERSION = 1;

        private static final byte[] FILE_MAGIC = "FLKSB001".getBytes(StandardCharsets.US_ASCII);

        private static final byte[] PAYLOAD_MAGIC = "FLKSP001".getBytes(StandardCharsets.US_ASCII);

        private static final int FILE_SIZE = FILE_MAGIC.length + 4 + RSA_CIPHERTEXT_SIZE;

        private static final OAEPParameterSpec OAEP_PARAMETERS = new OAEPParameterSpec(
                        "SHA-1",
                        "MGF1",
                        MGF1ParameterSpec.SHA1,
                        PSource.PSpecified.DEFAULT);

        private AndroidKeyStoreBlobStore() {
        }

        public static final class AlreadyExistsException
                        extends IOException {

                public AlreadyExistsException() {
                        super("Protected key already exists");
                }
        }

        /**
         * Loads a protected key.
         *
         * Returns null only when the protected-key file does not exist.
         * Corruption and missing Keystore entries are errors.
         */
        public static byte[] load(
                        Context context,
                        String keyId) throws GeneralSecurityException, IOException {

                validateArguments(context, keyId);

                synchronized (LOCK) {

                        File file = fileForKeyId(context, keyId);

                        if (!file.exists()) {
                                return null;
                        }

                        byte[] envelope = readEnvelope(file);

                        try {

                                ByteBuffer buffer = ByteBuffer.wrap(envelope)
                                                .order(ByteOrder.BIG_ENDIAN);

                                byte[] magic = new byte[FILE_MAGIC.length];
                                buffer.get(magic);

                                if (!MessageDigest.isEqual(magic, FILE_MAGIC)) {
                                        throw new IOException(
                                                        "Invalid Android protected-key header");
                                }

                                int version = buffer.getInt();

                                if (version != FILE_VERSION) {
                                        throw new IOException(
                                                        "Unsupported Android protected-key version");
                                }

                                byte[] ciphertext = new byte[buffer.remaining()];
                                buffer.get(ciphertext);

                                try {

                                        KeyStore keyStore = loadKeyStore();

                                        String alias = aliasForKeyId(context, keyId);

                                        Key storedKey = keyStore.getKey(alias, null);

                                        if (!(storedKey instanceof PrivateKey)) {
                                                throw new GeneralSecurityException(
                                                                "Android Keystore private key is unavailable");
                                        }

                                        Cipher cipher = Cipher.getInstance(
                                                        CIPHER_TRANSFORMATION);

                                        cipher.init(
                                                        Cipher.DECRYPT_MODE,
                                                        (PrivateKey) storedKey,
                                                        OAEP_PARAMETERS);

                                        byte[] plaintext = cipher.doFinal(ciphertext);

                                        try {
                                                return validateAndExtractPayload(
                                                                plaintext,
                                                                keyId);
                                        } finally {
                                                Arrays.fill(plaintext, (byte) 0);
                                        }

                                } finally {
                                        Arrays.fill(ciphertext, (byte) 0);
                                }

                        } finally {
                                Arrays.fill(envelope, (byte) 0);
                        }
                }
        }

        /**
         * Creates a protected key without replacing an existing key.
         *
         * The private RSA key never leaves Android Keystore.
         */
        public static void create(
                        Context context,
                        String keyId,
                        byte[] masterKey) throws GeneralSecurityException, IOException {

                validateArguments(context, keyId);

                if (masterKey == null ||
                                masterKey.length != MASTER_KEY_SIZE) {

                        throw new IllegalArgumentException(
                                        "Master key must contain exactly 32 bytes");
                }

                synchronized (LOCK) {

                        File destination = fileForKeyId(context, keyId);

                        if (destination.exists()) {
                                throw new AlreadyExistsException();
                        }

                        File directory = destination.getParentFile();

                        if (!directory.exists() && !directory.mkdirs()) {
                                throw new IOException(
                                                "Cannot create protected-key directory");
                        }

                        String alias = aliasForKeyId(context, keyId);

                        KeyPair keyPair = loadOrCreateKeyPair(
                                        context,
                                        alias);

                        byte[] payload = createPayload(keyId, masterKey);

                        byte[] ciphertext = null;
                        byte[] envelope = null;

                        try {

                                Cipher cipher = Cipher.getInstance(
                                                CIPHER_TRANSFORMATION);

                                cipher.init(
                                                Cipher.ENCRYPT_MODE,
                                                keyPair.getPublic(),
                                                OAEP_PARAMETERS);

                                ciphertext = cipher.doFinal(payload);

                                if (ciphertext.length != RSA_CIPHERTEXT_SIZE) {
                                        throw new GeneralSecurityException(
                                                        "Unexpected RSA ciphertext size");
                                }

                                envelope = ByteBuffer.allocate(FILE_SIZE)
                                                .order(ByteOrder.BIG_ENDIAN)
                                                .put(FILE_MAGIC)
                                                .putInt(FILE_VERSION)
                                                .put(ciphertext)
                                                .array();

                                publishAtomically(
                                                directory,
                                                destination,
                                                envelope);

                        } finally {

                                Arrays.fill(payload, (byte) 0);

                                if (ciphertext != null) {
                                        Arrays.fill(ciphertext, (byte) 0);
                                }

                                if (envelope != null) {
                                        Arrays.fill(envelope, (byte) 0);
                                }
                        }
                }
        }

        private static KeyPair loadOrCreateKeyPair(
                        Context context,
                        String alias) throws GeneralSecurityException, IOException {

                KeyStore keyStore = loadKeyStore();

                if (keyStore.containsAlias(alias)) {
                        return readKeyPair(keyStore, alias);
                }

                if (Build.VERSION.SDK_INT >= 23) {
                        generateModernKeyPair(alias);
                } else {
                        generateLegacyKeyPair(context, alias);
                }

                return readKeyPair(loadKeyStore(), alias);
        }

        private static void generateLegacyKeyPair(
                        Context context,
                        String alias) throws GeneralSecurityException {

                long now = System.currentTimeMillis();

                KeyPairGenerator generator = KeyPairGenerator.getInstance(
                                "RSA",
                                ANDROID_KEYSTORE);

                generator.initialize(
                                new KeyPairGeneratorSpec.Builder(context)
                                                .setAlias(alias)
                                                .setSubject(
                                                                new X500Principal(
                                                                                "CN=FINISHLINE Vault"))
                                                .setSerialNumber(BigInteger.ONE)
                                                .setStartDate(new Date(now - 60_000L))
                                                .setEndDate(
                                                                new Date(
                                                                                now + 25L * 365 * 24 * 60 * 60 * 1000))
                                                .setKeySize(RSA_KEY_SIZE)
                                                .build());

                generator.generateKeyPair();
        }

        private static void generateModernKeyPair(
                        String alias) throws GeneralSecurityException {

                long now = System.currentTimeMillis();

                KeyGenParameterSpec.Builder builder = new KeyGenParameterSpec.Builder(
                                alias,
                                KeyProperties.PURPOSE_ENCRYPT |
                                                KeyProperties.PURPOSE_DECRYPT)
                                .setKeySize(RSA_KEY_SIZE)
                                .setDigests(KeyProperties.DIGEST_SHA1)
                                .setEncryptionPaddings(
                                                KeyProperties.ENCRYPTION_PADDING_RSA_OAEP)
                                .setCertificateSubject(
                                                new X500Principal(
                                                                "CN=FINISHLINE Vault"))
                                .setCertificateSerialNumber(BigInteger.ONE)
                                .setCertificateNotBefore(new Date(now - 60_000L))
                                .setCertificateNotAfter(
                                                new Date(
                                                                now + 25L * 365 * 24 * 60 * 60 * 1000))
                                .setUserAuthenticationRequired(false);

                // Configure the OAEP MGF1 digest where the API supports it.
                if (Build.VERSION.SDK_INT >= 35) {
                        try {
                                builder.getClass()
                                                .getMethod(
                                                                "setMgf1Digests",
                                                                String[].class)
                                                .invoke(
                                                                builder,
                                                                (Object) new String[] {
                                                                                KeyProperties.DIGEST_SHA1
                                                                });

                        } catch (ReflectiveOperationException error) {
                                throw new GeneralSecurityException(
                                                "Cannot configure RSA-OAEP MGF1 digest",
                                                error);
                        }
                }

                KeyPairGenerator generator = KeyPairGenerator.getInstance(
                                "RSA",
                                ANDROID_KEYSTORE);

                generator.initialize(builder.build());
                generator.generateKeyPair();
        }

        private static KeyPair readKeyPair(
                        KeyStore keyStore,
                        String alias) throws GeneralSecurityException {

                Certificate certificate = keyStore.getCertificate(alias);
                Key privateKey = keyStore.getKey(alias, null);

                if (certificate == null ||
                                !(privateKey instanceof PrivateKey)) {

                        throw new GeneralSecurityException(
                                        "Android Keystore key pair is incomplete");
                }

                return new KeyPair(
                                certificate.getPublicKey(),
                                (PrivateKey) privateKey);
        }

        private static KeyStore loadKeyStore()
                        throws GeneralSecurityException, IOException {

                KeyStore keyStore = KeyStore.getInstance(
                                ANDROID_KEYSTORE);

                keyStore.load(null);

                return keyStore;
        }

        private static byte[] createPayload(
                        String keyId,
                        byte[] masterKey) throws GeneralSecurityException {

                byte[] keyIdHash = sha256(
                                keyId.getBytes(StandardCharsets.UTF_8));

                try {
                        return ByteBuffer.allocate(
                                        PAYLOAD_MAGIC.length +
                                                        keyIdHash.length +
                                                        MASTER_KEY_SIZE)
                                        .put(PAYLOAD_MAGIC)
                                        .put(keyIdHash)
                                        .put(masterKey)
                                        .array();

                } finally {
                        Arrays.fill(keyIdHash, (byte) 0);
                }
        }

        private static byte[] validateAndExtractPayload(
                        byte[] plaintext,
                        String keyId) throws GeneralSecurityException {

                int expectedSize = PAYLOAD_MAGIC.length + 32 + MASTER_KEY_SIZE;

                if (plaintext.length != expectedSize) {
                        throw new GeneralSecurityException(
                                        "Invalid decrypted master-key payload");
                }

                byte[] expectedHash = sha256(
                                keyId.getBytes(StandardCharsets.UTF_8));

                try {

                        byte[] actualMagic = Arrays.copyOfRange(
                                        plaintext,
                                        0,
                                        PAYLOAD_MAGIC.length);

                        byte[] actualHash = Arrays.copyOfRange(
                                        plaintext,
                                        PAYLOAD_MAGIC.length,
                                        PAYLOAD_MAGIC.length + 32);

                        try {

                                if (!MessageDigest.isEqual(
                                                actualMagic,
                                                PAYLOAD_MAGIC)) {
                                        throw new GeneralSecurityException(
                                                        "Invalid decrypted payload header");
                                }

                                if (!MessageDigest.isEqual(
                                                actualHash,
                                                expectedHash)) {
                                        throw new GeneralSecurityException(
                                                        "Protected key identity mismatch");
                                }

                                return Arrays.copyOfRange(
                                                plaintext,
                                                PAYLOAD_MAGIC.length + 32,
                                                plaintext.length);

                        } finally {
                                Arrays.fill(actualMagic, (byte) 0);
                                Arrays.fill(actualHash, (byte) 0);
                        }

                } finally {
                        Arrays.fill(expectedHash, (byte) 0);
                }
        }

        private static byte[] readEnvelope(
                        File file) throws IOException {

                if (!file.isFile() || file.length() != FILE_SIZE) {
                        throw new IOException(
                                        "Invalid protected-key file size");
                }

                byte[] contents = new byte[FILE_SIZE];

                try (FileInputStream input = new FileInputStream(file)) {

                        int offset = 0;

                        while (offset < contents.length) {

                                int count = input.read(
                                                contents,
                                                offset,
                                                contents.length - offset);

                                if (count < 0) {
                                        throw new IOException(
                                                        "Unexpected end of protected-key file");
                                }

                                offset += count;
                        }

                        if (input.read() != -1) {
                                throw new IOException(
                                                "Unexpected trailing protected-key data");
                        }

                        return contents;

                } catch (IOException error) {

                        Arrays.fill(contents, (byte) 0);
                        throw error;
                }
        }

        private static void publishAtomically(File directory,
                        File destination,
                        byte[] contents) throws IOException {

                File lockPath = new File(
                                directory,
                                ".finishline-key-store.lock");

                try (
                                RandomAccessFile lockFile = new RandomAccessFile(lockPath, "rw");

                                FileChannel channel = lockFile.getChannel();

                                FileLock processLock = channel.lock()) {

                        if (!processLock.isValid()) {
                                throw new IOException(
                                                "Cannot acquire protected-key storage lock");
                        }

                        try {
                                Os.chmod(
                                                lockPath.getAbsolutePath(),
                                                0600);
                        } catch (ErrnoException error) {
                                throw new IOException(
                                                "Cannot secure protected-key lock file",
                                                error);
                        }

                        if (destination.exists()) {
                                throw new AlreadyExistsException();
                        }

                        File temporary = File.createTempFile(
                                        ".flk-",
                                        ".tmp",
                                        directory);

                        try {

                                try {
                                        Os.chmod(
                                                        temporary.getAbsolutePath(),
                                                        0600);
                                } catch (ErrnoException error) {
                                        throw new IOException(
                                                        "Cannot secure temporary protected key",
                                                        error);
                                }

                                try (FileOutputStream output = new FileOutputStream(temporary)) {

                                        output.write(contents);
                                        output.flush();
                                        output.getFD().sync();
                                }

                                try {
                                        Os.rename(
                                                        temporary.getAbsolutePath(),
                                                        destination.getAbsolutePath());
                                } catch (ErrnoException error) {
                                        throw new IOException(
                                                        "Cannot atomically publish protected key",
                                                        error);
                                }

                                try {
                                        syncDirectory(directory);
                                } catch (ErrnoException error) {
                                        throw new IOException(
                                                        "Cannot synchronize protected-key directory",
                                                        error);
                                }

                        } finally {

                                if (temporary.exists() && !temporary.delete()) {
                                        temporary.deleteOnExit();
                                }
                        }
                }
        }

        private static void syncDirectory(
                        File directory) throws ErrnoException {

                // O_DIRECTORY is intentionally omitted because it is
                // unavailable in the current Android compile SDK.
                // Opening the directory read-only still allows fsync.
                FileDescriptor descriptor = Os.open(
                                directory.getAbsolutePath(),
                                OsConstants.O_RDONLY,
                                0);

                try {
                        Os.fsync(descriptor);
                } finally {
                        Os.close(descriptor);
                }
        }

        private static File fileForKeyId(
                        Context context,
                        String keyId) throws GeneralSecurityException {

                byte[] hash = sha256(
                                keyId.getBytes(StandardCharsets.UTF_8));

                try {

                        File directory = new File(
                                        context.getNoBackupFilesDir(),
                                        "finishline/keystore-blobs");

                        return new File(
                                        directory,
                                        hex(hash) + ".blob");

                } finally {
                        Arrays.fill(hash, (byte) 0);
                }
        }

        private static String aliasForKeyId(
                        Context context,
                        String keyId) throws GeneralSecurityException {

                byte[] hash = sha256(
                                keyId.getBytes(StandardCharsets.UTF_8));

                try {

                        return context.getPackageName() +
                                        ".finishline.blob.v1." +
                                        hex(hash);

                } finally {
                        Arrays.fill(hash, (byte) 0);
                }
        }

        private static byte[] sha256(byte[] input)
                        throws GeneralSecurityException {

                return MessageDigest.getInstance("SHA-256")
                                .digest(input);
        }

        private static String hex(byte[] input) {

                StringBuilder result = new StringBuilder(
                                input.length * 2);

                for (byte value : input) {
                        result.append(
                                        String.format("%02x", value & 0xff));
                }

                return result.toString();
        }

        private static void validateArguments(
                        Context context,
                        String keyId) {

                if (context == null) {
                        throw new IllegalArgumentException(
                                        "Android context is required");
                }

                if (keyId == null ||
                                keyId.trim().isEmpty() ||
                                keyId.length() > 256) {

                        throw new IllegalArgumentException(
                                        "Invalid protected-key identifier");
                }
        }

        // Package-private path accessor for the runtime test harness.
        static File storageFileForTesting(
                        Context context,
                        String keyId) throws GeneralSecurityException {

                return fileForKeyId(context, keyId);
        }
}
