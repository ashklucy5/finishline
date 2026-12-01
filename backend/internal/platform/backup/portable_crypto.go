package backup

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/hkdf"
)

const (
	CredentialPassword    CredentialKind = 1
	CredentialRecoveryKey CredentialKind = 2

	portableArchiveVersion uint16 = 2
	portableHeaderSize     int    = 40
	portableSaltSize       int    = 16

	portableArgonMemoryKiB  uint32 = 64 * 1024
	portableArgonIterations uint32 = 3
	portableArgonThreads    uint8  = 2

	minimumPasswordBytes int = 12
	maximumPasswordBytes int = 1024
)

const portableArchiveMagic = "FLBKUP02"

type CredentialKind uint8

// RecoveryCredential is an independent credential for portable backups.
// Secret must contain UTF-8 password bytes or a decoded 32-byte recovery key.
type RecoveryCredential struct {
	Kind   CredentialKind
	Secret []byte
}

var (
	ErrInvalidRecoveryCredential = errors.New(
		"invalid portable backup recovery credential",
	)

	ErrRecoveryCredentialMismatch = errors.New(
		"backup recovery credential type does not match archive",
	)
)

// NewPasswordCredential creates a password-based portable credential.
// The returned credential owns a private copy of the supplied bytes.
func NewPasswordCredential(password []byte) (RecoveryCredential, error) {
	if len(password) < minimumPasswordBytes ||
		len(password) > maximumPasswordBytes ||
		!utf8.Valid(password) {
		return RecoveryCredential{}, fmt.Errorf(
			"%w: password must contain 12 to 1024 valid UTF-8 bytes",
			ErrInvalidRecoveryCredential,
		)
	}

	return RecoveryCredential{
		Kind:   CredentialPassword,
		Secret: append([]byte(nil), password...),
	}, nil
}

// NewRecoveryKeyCredential parses a FINISHLINE recovery key.
func NewRecoveryKeyCredential(
	encoded string,
) (RecoveryCredential, error) {
	secret, err := ParseRecoveryKey(encoded)
	if err != nil {
		return RecoveryCredential{}, err
	}

	return RecoveryCredential{
		Kind:   CredentialRecoveryKey,
		Secret: secret,
	}, nil
}

// Close clears the credential's secret bytes.
func (c *RecoveryCredential) Close() {
	if c == nil {
		return
	}

	clear(c.Secret)
	c.Secret = nil
}

// GenerateRecoveryKey creates a cryptographically random 256-bit
// recovery key with a four-byte checksum.
//
// The returned text is intended to be displayed to the user once
// and stored separately from the backup archive.
func GenerateRecoveryKey() (string, error) {
	payload := make([]byte, 36)
	defer clear(payload)

	if _, err := rand.Read(payload[:32]); err != nil {
		return "", fmt.Errorf(
			"generate portable recovery key: %w",
			err,
		)
	}

	checksum := sha256.Sum256(payload[:32])
	copy(payload[32:], checksum[:4])

	encoded := base32.StdEncoding.
		WithPadding(base32.NoPadding).
		EncodeToString(payload)

	return formatRecoveryKey(encoded), nil
}

// ParseRecoveryKey validates the prefix, Base32 encoding and checksum.
func ParseRecoveryKey(encoded string) ([]byte, error) {
	normalized := strings.ToUpper(strings.Map(
		func(r rune) rune {
			switch r {
			case '-', ' ', '\t', '\r', '\n':
				return -1
			default:
				return r
			}
		},
		strings.TrimSpace(encoded),
	))

	if !strings.HasPrefix(normalized, "FLR1") {
		return nil, ErrInvalidRecoveryCredential
	}

	payloadText := normalized[4:]

	payload, err := base32.StdEncoding.
		WithPadding(base32.NoPadding).
		DecodeString(payloadText)
	if err != nil {
		return nil, fmt.Errorf(
			"%w: invalid recovery key encoding",
			ErrInvalidRecoveryCredential,
		)
	}
	defer clear(payload)

	if len(payload) != 36 {
		return nil, ErrInvalidRecoveryCredential
	}

	checksum := sha256.Sum256(payload[:32])

	if subtle.ConstantTimeCompare(
		payload[32:],
		checksum[:4],
	) != 1 {
		return nil, fmt.Errorf(
			"%w: checksum mismatch",
			ErrInvalidRecoveryCredential,
		)
	}

	return append([]byte(nil), payload[:32]...), nil
}

func formatRecoveryKey(encoded string) string {
	var result strings.Builder

	result.WriteString("FLR1-")

	for i := 0; i < len(encoded); i += 5 {
		if i > 0 {
			result.WriteByte('-')
		}

		end := i + 5
		if end > len(encoded) {
			end = len(encoded)
		}

		result.WriteString(encoded[i:end])
	}

	return result.String()
}

type portableArchiveContext struct {
	header     []byte
	archiveKey []byte
	wrapRoot   []byte
	aead       cipher.AEAD
}

func (c *portableArchiveContext) Close() {
	if c == nil {
		return
	}

	clear(c.archiveKey)
	clear(c.wrapRoot)
	c.archiveKey = nil
	c.wrapRoot = nil
	c.aead = nil
	clear(c.header)
	c.header = nil
}

// newPortableArchiveContext generates a fresh archive salt and
// derives independent encryption and key-wrapping keys.
func newPortableArchiveContext(
	credential RecoveryCredential,
) (*portableArchiveContext, error) {
	if err := validatePortableCredential(credential); err != nil {
		return nil, err
	}

	salt := make([]byte, portableSaltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf(
			"generate portable archive salt: %w",
			err,
		)
	}
	defer clear(salt)

	header := makePortableHeader(
		credential.Kind,
		salt,
	)

	return newPortableArchiveContextFromHeader(
		header,
		credential,
	)
}

func makePortableHeader(
	kind CredentialKind,
	salt []byte,
) []byte {
	header := make([]byte, portableHeaderSize)

	copy(header[:8], portableArchiveMagic)

	binary.BigEndian.PutUint16(
		header[8:10],
		portableArchiveVersion,
	)

	header[10] = byte(kind)

	if kind == CredentialPassword {
		binary.BigEndian.PutUint32(
			header[11:15],
			portableArgonMemoryKiB,
		)

		binary.BigEndian.PutUint32(
			header[15:19],
			portableArgonIterations,
		)

		header[19] = portableArgonThreads
	}

	binary.BigEndian.PutUint32(
		header[20:24],
		archiveChunkSize,
	)

	copy(header[24:40], salt)

	return header
}

func newPortableArchiveContextFromHeader(
	header []byte,
	credential RecoveryCredential,
) (*portableArchiveContext, error) {
	if len(header) != portableHeaderSize {
		return nil, ErrInvalidArchive
	}

	if string(header[:8]) != portableArchiveMagic ||
		binary.BigEndian.Uint16(header[8:10]) != portableArchiveVersion {
		return nil, ErrInvalidArchive
	}

	if binary.BigEndian.Uint32(header[20:24]) != archiveChunkSize {
		return nil, ErrInvalidArchive
	}

	kind := CredentialKind(header[10])

	if kind != credential.Kind {
		return nil, ErrRecoveryCredentialMismatch
	}

	memory := binary.BigEndian.Uint32(header[11:15])
	iterations := binary.BigEndian.Uint32(header[15:19])
	threads := header[19]

	switch kind {
	case CredentialPassword:
		// Version 2 accepts only the defined KDF profile.
		// Never execute attacker-controlled expensive KDF parameters.
		if memory != portableArgonMemoryKiB ||
			iterations != portableArgonIterations ||
			threads != portableArgonThreads {
			return nil, ErrInvalidArchive
		}

	case CredentialRecoveryKey:
		if memory != 0 || iterations != 0 || threads != 0 {
			return nil, ErrInvalidArchive
		}

	default:
		return nil, ErrInvalidArchive
	}

	if err := validatePortableCredential(credential); err != nil {
		return nil, err
	}

	salt := header[24:40]

	rootKey, err := derivePortableRoot(
		credential,
		salt,
	)
	if err != nil {
		return nil, err
	}
	defer clear(rootKey)

	archiveKey, err := derivePortableSubkey(
		rootKey,
		salt,
		"archive-encryption/v2",
	)
	if err != nil {
		return nil, err
	}

	wrapRoot, err := derivePortableSubkey(
		rootKey,
		salt,
		"key-wrapping/v2",
	)
	if err != nil {
		clear(archiveKey)
		return nil, err
	}

	block, err := aes.NewCipher(archiveKey)
	if err != nil {
		clear(archiveKey)
		clear(wrapRoot)
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		clear(archiveKey)
		clear(wrapRoot)
		return nil, err
	}

	return &portableArchiveContext{
		header:     append([]byte(nil), header...),
		archiveKey: archiveKey,
		wrapRoot:   wrapRoot,
		aead:       aead,
	}, nil
}

func validatePortableCredential(
	credential RecoveryCredential,
) error {
	switch credential.Kind {
	case CredentialPassword:
		if len(credential.Secret) < minimumPasswordBytes ||
			len(credential.Secret) > maximumPasswordBytes ||
			!utf8.Valid(credential.Secret) {
			return ErrInvalidRecoveryCredential
		}

	case CredentialRecoveryKey:
		if len(credential.Secret) != 32 {
			return ErrInvalidRecoveryCredential
		}

	default:
		return ErrInvalidRecoveryCredential
	}

	return nil
}

func derivePortableRoot(
	credential RecoveryCredential,
	salt []byte,
) ([]byte, error) {
	if len(salt) != portableSaltSize {
		return nil, ErrInvalidArchive
	}

	switch credential.Kind {
	case CredentialPassword:
		// Argon2id is deliberately bounded by the fixed
		// version-2 parameters stored in the archive header.
		return argon2.IDKey(
			credential.Secret,
			salt,
			portableArgonIterations,
			portableArgonMemoryKiB,
			portableArgonThreads,
			32,
		), nil

	case CredentialRecoveryKey:
		reader := hkdf.New(
			sha256.New,
			credential.Secret,
			salt,
			[]byte("com.finishline.backup.recovery-key/v2"),
		)

		key := make([]byte, 32)

		if _, err := io.ReadFull(reader, key); err != nil {
			clear(key)
			return nil, fmt.Errorf(
				"derive recovery-key root: %w",
				err,
			)
		}

		return key, nil

	default:
		return nil, ErrInvalidRecoveryCredential
	}
}

func derivePortableSubkey(
	rootKey []byte,
	salt []byte,
	purpose string,
) ([]byte, error) {
	if len(rootKey) != 32 || len(salt) != portableSaltSize {
		return nil, ErrInvalidArchive
	}

	reader := hkdf.New(
		sha256.New,
		rootKey,
		salt,
		[]byte("com.finishline.backup.portable/v2/"+purpose),
	)

	key := make([]byte, 32)

	if _, err := io.ReadFull(reader, key); err != nil {
		clear(key)
		return nil, fmt.Errorf(
			"derive portable %s key: %w",
			purpose,
			err,
		)
	}

	return key, nil
}

// wrapKey protects the database or vault master key with a
// purpose-specific key. The archive header is authenticated as AAD.
func (c *portableArchiveContext) wrapKey(
	plaintext []byte,
	tag string,
) ([]byte, error) {
	if c == nil || len(c.wrapRoot) != 32 {
		return nil, errors.New("portable archive context is unavailable")
	}

	if len(plaintext) != 32 || len(tag) != 8 {
		return nil, errors.New("invalid portable key-wrapping input")
	}

	purposeKey, err := derivePortableSubkey(
		c.wrapRoot,
		c.header[24:40],
		"wrap/"+tag,
	)
	if err != nil {
		return nil, err
	}
	defer clear(purposeKey)

	block, err := aes.NewCipher(purposeKey)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, aead.NonceSize())

	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf(
			"generate wrapped-key nonce: %w",
			err,
		)
	}

	aad := make([]byte, 0, len(c.header)+len(tag))
	aad = append(aad, c.header...)
	aad = append(aad, tag...)
	defer clear(aad)

	sealed := aead.Seal(nil, nonce, plaintext, aad)
	defer clear(sealed)

	wrapped := make(
		[]byte,
		0,
		len(tag)+len(nonce)+len(sealed),
	)

	wrapped = append(wrapped, tag...)
	wrapped = append(wrapped, nonce...)
	wrapped = append(wrapped, sealed...)

	return wrapped, nil
}

func (c *portableArchiveContext) unwrapKey(
	wrapped []byte,
	tag string,
) ([]byte, error) {
	if c == nil || len(c.wrapRoot) != 32 {
		return nil, errors.New("portable archive context is unavailable")
	}

	if len(tag) != 8 {
		return nil, ErrInvalidArchive
	}

	if len(wrapped) != 8+12+32+16 {
		return nil, ErrInvalidArchive
	}

	if subtle.ConstantTimeCompare(
		wrapped[:8],
		[]byte(tag),
	) != 1 {
		return nil, ErrInvalidArchive
	}

	purposeKey, err := derivePortableSubkey(
		c.wrapRoot,
		c.header[24:40],
		"wrap/"+tag,
	)
	if err != nil {
		return nil, err
	}
	defer clear(purposeKey)

	block, err := aes.NewCipher(purposeKey)
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	aad := make([]byte, 0, len(c.header)+len(tag))
	aad = append(aad, c.header...)
	aad = append(aad, tag...)
	defer clear(aad)

	nonce := wrapped[8:20]

	key, err := aead.Open(
		nil,
		nonce,
		wrapped[20:],
		aad,
	)
	if err != nil {
		return nil, ErrArchiveAuthentication
	}

	if len(key) != 32 {
		clear(key)
		return nil, ErrInvalidArchive
	}

	return key, nil
}

// newPortableArchiveEncryptWriter creates the version-2 encrypted stream.
// The returned context is also used to wrap the vault and database keys.
func newPortableArchiveEncryptWriter(
	writer io.Writer,
	credential RecoveryCredential,
) (*archiveEncryptWriter, *portableArchiveContext, error) {
	if writer == nil {
		return nil, nil, errors.New("archive writer is required")
	}

	archiveContext, err := newPortableArchiveContext(credential)
	if err != nil {
		return nil, nil, err
	}

	if err := writeAll(writer, archiveContext.header); err != nil {
		archiveContext.Close()

		return nil, nil, fmt.Errorf(
			"write portable archive header: %w",
			err,
		)
	}

	archiveWriter := &archiveEncryptWriter{
		writer: writer,
		aead:   archiveContext.aead,
		header: archiveContext.header,
		buffer: make([]byte, archiveChunkSize),
	}

	return archiveWriter, archiveContext, nil
}

// decryptPortableArchive authenticates the complete version-2 stream.
// A successful return means the final authenticated end marker was verified.
func decryptPortableArchive(
	ctx context.Context,
	reader io.Reader,
	writer io.Writer,
	credential RecoveryCredential,
) (*portableArchiveContext, error) {
	if ctx == nil {
		return nil, errors.New("archive context cannot be nil")
	}

	header := make([]byte, portableHeaderSize)

	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, ErrInvalidArchive
	}

	archiveContext, err := newPortableArchiveContextFromHeader(
		header,
		credential,
	)
	if err != nil {
		return nil, err
	}

	fail := func(err error) (*portableArchiveContext, error) {
		archiveContext.Close()
		return nil, err
	}

	var index uint64
	var total uint64

	for {
		if err := ctx.Err(); err != nil {
			return fail(err)
		}

		var prefix [4]byte

		if _, err := io.ReadFull(reader, prefix[:]); err != nil {
			return fail(ErrInvalidArchive)
		}

		length := binary.BigEndian.Uint32(prefix[:])

		if length == 0 {
			finalTag := make([]byte, archiveContext.aead.Overhead())

			if _, err := io.ReadFull(reader, finalTag); err != nil {
				clear(finalTag)
				return fail(ErrInvalidArchive)
			}

			nonce := archiveNonce(index)
			aad := archiveAAD(
				archiveContext.header,
				2,
				index,
				0,
			)

			plain, openErr := archiveContext.aead.Open(
				nil,
				nonce[:],
				finalTag,
				aad,
			)

			clear(finalTag)
			clear(aad)
			clear(plain)

			if openErr != nil {
				return fail(ErrArchiveAuthentication)
			}

			var extra [1]byte
			n, readErr := io.ReadFull(reader, extra[:])

			if n != 0 || !errors.Is(readErr, io.EOF) {
				return fail(ErrInvalidArchive)
			}

			return archiveContext, nil
		}

		if length > archiveChunkSize ||
			total > maxArchivePlaintext-uint64(length) {
			return fail(ErrInvalidArchive)
		}

		sealed := make(
			[]byte,
			int(length)+archiveContext.aead.Overhead(),
		)

		if _, err := io.ReadFull(reader, sealed); err != nil {
			clear(sealed)
			return fail(ErrInvalidArchive)
		}

		nonce := archiveNonce(index)
		aad := archiveAAD(
			archiveContext.header,
			1,
			index,
			length,
		)

		plain, openErr := archiveContext.aead.Open(
			nil,
			nonce[:],
			sealed,
			aad,
		)

		clear(sealed)
		clear(aad)

		if openErr != nil {
			clear(plain)
			return fail(ErrArchiveAuthentication)
		}

		if err := writeAll(writer, plain); err != nil {
			clear(plain)
			return fail(err)
		}

		clear(plain)
		total += uint64(length)

		if index == ^uint64(0) {
			return fail(ErrInvalidArchive)
		}

		index++
	}
}
