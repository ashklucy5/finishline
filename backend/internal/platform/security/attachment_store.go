package security

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sync"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
	"golang.org/x/crypto/hkdf"
)

const (
	attachmentFormatVersion uint16 = 1
	attachmentChunkSize     uint32 = 1 << 20
	attachmentHeaderSize           = 8 + 2 + 4 + 8 + 32 + 16
	attachmentTagSize              = 16
)

const attachmentMagic = "FLATT001"

var (
	ErrAttachmentNotFound       = errors.New("attachment not found")
	ErrAttachmentAlreadyExists  = errors.New("attachment already exists")
	ErrInvalidAttachment        = errors.New("invalid or incomplete attachment")
	ErrAttachmentAuthentication = errors.New("attachment authentication failed")
	ErrAttachmentSizeMismatch   = errors.New("attachment source size does not match declared size")
	ErrAttachmentStoreClosed    = errors.New("attachment store is closed")
)

type AttachmentStore struct {
	mu      sync.RWMutex
	writeMu sync.Mutex
	root    string
	key     []byte
	closed  bool
}

// NewAttachmentStore receives the 32-byte key derived for KeyPurposeAttachment.
func NewAttachmentStore(
	root string,
	attachmentKey []byte,
) (*AttachmentStore, error) {
	if len(attachmentKey) != PurposeKeySize {
		return nil, errors.New("attachment key must be exactly 32 bytes")
	}

	if root == "" {
		return nil, errors.New("attachment storage directory is required")
	}

	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve attachment directory: %w", err)
	}

	if err := os.MkdirAll(absolute, 0700); err != nil {
		return nil, fmt.Errorf("create attachment directory: %w", err)
	}

	return &AttachmentStore{
		root: absolute,
		key:  append([]byte(nil), attachmentKey...),
	}, nil
}

// Put encrypts source using a per-file HKDF key and chunked AES-256-GCM.
// plaintextSize must equal the exact number of bytes available from source.
func (s *AttachmentStore) Put(
	ctx context.Context,
	attachmentID id.UUID,
	source io.Reader,
	plaintextSize int64,
) error {
	if ctx == nil {
		return errors.New("attachment context cannot be nil")
	}

	if attachmentID.IsZero() {
		return errors.New("attachment ID is required")
	}

	if source == nil {
		return errors.New("attachment source is required")
	}

	if plaintextSize < 0 {
		return errors.New("attachment size cannot be negative")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	chunkCount := uint64(0)
	if plaintextSize > 0 {
		chunkCount = (uint64(plaintextSize)-1)/uint64(attachmentChunkSize) + 1
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return ErrAttachmentStoreClosed
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	destination := s.pathFor(attachmentID)

	if _, err := os.Lstat(destination); err == nil {
		return ErrAttachmentAlreadyExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect attachment destination: %w", err)
	}

	temporary, err := os.CreateTemp(s.root, ".attachment-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary attachment: %w", err)
	}

	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	closed := false
	defer func() {
		if !closed {
			_ = temporary.Close()
		}
	}()

	if err := temporary.Chmod(0600); err != nil {
		return fmt.Errorf("secure temporary attachment: %w", err)
	}

	var fileSalt [32]byte

	if _, err := rand.Read(fileSalt[:]); err != nil {
		return fmt.Errorf("generate attachment file salt: %w", err)
	}

	fileKey, err := deriveAttachmentFileKey(
		s.key,
		fileSalt[:],
		attachmentID,
	)
	if err != nil {
		return err
	}
	defer clear(fileKey)

	aead, err := newAttachmentAEAD(fileKey)
	if err != nil {
		return err
	}

	header := makeAttachmentHeader(
		attachmentID,
		uint64(plaintextSize),
		fileSalt,
	)

	if err := writeAll(temporary, header); err != nil {
		return fmt.Errorf("write attachment header: %w", err)
	}

	buffer := make([]byte, attachmentChunkSize)
	defer clear(buffer)

	remaining := uint64(plaintextSize)

	for index := uint64(0); index < chunkCount; index++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		plainLength := uint32(attachmentChunkSize)

		if remaining < uint64(plainLength) {
			plainLength = uint32(remaining)
		}

		plain := buffer[:int(plainLength)]

		if _, err := io.ReadFull(source, plain); err != nil {
			return fmt.Errorf(
				"read attachment chunk %d: %w",
				index,
				ErrAttachmentSizeMismatch,
			)
		}

		nonce := attachmentNonce(index)
		aad := attachmentAAD(header, 1, index, plainLength)

		sealed := aead.Seal(nil, nonce[:], plain, aad)
		clear(aad)

		if err := writeAll(temporary, sealed); err != nil {
			clear(sealed)
			return fmt.Errorf("write encrypted attachment chunk: %w", err)
		}

		clear(sealed)
		clear(plain)

		remaining -= uint64(plainLength)
	}

	var extra [1]byte

	n, extraErr := io.ReadFull(source, extra[:])
	if n != 0 || !errors.Is(extraErr, io.EOF) {
		return ErrAttachmentSizeMismatch
	}

	// Authenticate the end of the file, including empty files.
	finalNonce := attachmentNonce(chunkCount)
	finalAAD := attachmentAAD(header, 2, chunkCount, 0)

	finalTag := aead.Seal(nil, finalNonce[:], nil, finalAAD)
	clear(finalAAD)

	if err := writeAll(temporary, finalTag); err != nil {
		clear(finalTag)
		return fmt.Errorf("write attachment final tag: %w", err)
	}
	clear(finalTag)

	if err := ctx.Err(); err != nil {
		return err
	}

	if err := temporary.Sync(); err != nil {
		return fmt.Errorf("synchronize encrypted attachment: %w", err)
	}

	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close encrypted attachment: %w", err)
	}
	closed = true

	if err := ctx.Err(); err != nil {
		return err
	}

	if _, err := os.Lstat(destination); err == nil {
		return ErrAttachmentAlreadyExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("recheck attachment destination: %w", err)
	}

	if err := os.Rename(temporaryPath, destination); err != nil {
		if _, statErr := os.Lstat(destination); statErr == nil {
			return ErrAttachmentAlreadyExists
		}

		return fmt.Errorf("publish encrypted attachment: %w", err)
	}

	return nil
}

// ReadTo decrypts and authenticates every chunk into destination.
// Use a staging destination if partial plaintext must never be published.
func (s *AttachmentStore) ReadTo(
	ctx context.Context,
	attachmentID id.UUID,
	destination io.Writer,
) (int64, error) {
	if ctx == nil {
		return 0, errors.New("attachment context cannot be nil")
	}

	if attachmentID.IsZero() {
		return 0, errors.New("attachment ID is required")
	}

	if destination == nil {
		return 0, errors.New("attachment destination is required")
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return 0, ErrAttachmentStoreClosed
	}

	file, err := os.Open(s.pathFor(attachmentID))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, ErrAttachmentNotFound
		}

		return 0, fmt.Errorf("open encrypted attachment: %w", err)
	}
	defer file.Close()

	header := make([]byte, attachmentHeaderSize)

	if _, err := io.ReadFull(file, header); err != nil {
		return 0, fmt.Errorf("read attachment header: %w", ErrInvalidAttachment)
	}

	if !bytes.Equal(header[:8], []byte(attachmentMagic)) {
		return 0, ErrInvalidAttachment
	}

	if binary.BigEndian.Uint16(header[8:10]) != attachmentFormatVersion {
		return 0, ErrInvalidAttachment
	}

	if binary.BigEndian.Uint32(header[10:14]) != attachmentChunkSize {
		return 0, ErrInvalidAttachment
	}

	if !bytes.Equal(header[54:70], attachmentID[:]) {
		return 0, ErrInvalidAttachment
	}

	plainSize := binary.BigEndian.Uint64(header[14:22])

	if plainSize > math.MaxInt64 {
		return 0, ErrInvalidAttachment
	}

	chunkCount := uint64(0)
	if plainSize > 0 {
		chunkCount = (plainSize-1)/uint64(attachmentChunkSize) + 1
	}

	overhead := uint64(attachmentHeaderSize+attachmentTagSize) +
		chunkCount*attachmentTagSize

	if plainSize > uint64(math.MaxInt64)-overhead {
		return 0, ErrInvalidAttachment
	}

	fileInfo, err := file.Stat()
	if err != nil {
		return 0, fmt.Errorf("inspect encrypted attachment: %w", err)
	}

	if fileInfo.Size() != int64(plainSize+overhead) {
		return 0, ErrInvalidAttachment
	}

	var fileSalt [32]byte
	copy(fileSalt[:], header[22:54])

	fileKey, err := deriveAttachmentFileKey(
		s.key,
		fileSalt[:],
		attachmentID,
	)
	if err != nil {
		return 0, err
	}
	defer clear(fileKey)

	aead, err := newAttachmentAEAD(fileKey)
	if err != nil {
		return 0, err
	}

	remaining := plainSize

	for index := uint64(0); index < chunkCount; index++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}

		plainLength := uint32(attachmentChunkSize)

		if remaining < uint64(plainLength) {
			plainLength = uint32(remaining)
		}

		sealed := make([]byte, int(plainLength)+aead.Overhead())

		if _, err := io.ReadFull(file, sealed); err != nil {
			clear(sealed)
			return 0, fmt.Errorf("read attachment chunk: %w", ErrInvalidAttachment)
		}

		nonce := attachmentNonce(index)
		aad := attachmentAAD(header, 1, index, plainLength)

		plain, openErr := aead.Open(nil, nonce[:], sealed, aad)

		clear(sealed)
		clear(aad)

		if openErr != nil {
			return 0, ErrAttachmentAuthentication
		}

		writeErr := writeAll(destination, plain)
		clear(plain)

		if writeErr != nil {
			return 0, fmt.Errorf("write decrypted attachment: %w", writeErr)
		}

		remaining -= uint64(plainLength)
	}

	// Verify the authenticated end-of-file marker.
	finalTag := make([]byte, aead.Overhead())

	if _, err := io.ReadFull(file, finalTag); err != nil {
		clear(finalTag)
		return 0, fmt.Errorf("read attachment final tag: %w", ErrInvalidAttachment)
	}

	finalNonce := attachmentNonce(chunkCount)
	finalAAD := attachmentAAD(header, 2, chunkCount, 0)

	finalPlain, openErr := aead.Open(nil, finalNonce[:], finalTag, finalAAD)

	clear(finalTag)
	clear(finalAAD)
	clear(finalPlain)

	if openErr != nil {
		return 0, ErrAttachmentAuthentication
	}

	var extra [1]byte

	n, readErr := file.Read(extra[:])
	if n != 0 || !errors.Is(readErr, io.EOF) {
		return 0, ErrInvalidAttachment
	}

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	return int64(plainSize), nil
}

// Verify authenticates the complete attachment without returning plaintext.
func (s *AttachmentStore) Verify(
	ctx context.Context,
	attachmentID id.UUID,
) (int64, error) {
	return s.ReadTo(ctx, attachmentID, io.Discard)
}

func (s *AttachmentStore) Delete(
	ctx context.Context,
	attachmentID id.UUID,
) error {
	if ctx == nil {
		return errors.New("attachment context cannot be nil")
	}

	if attachmentID.IsZero() {
		return errors.New("attachment ID is required")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return ErrAttachmentStoreClosed
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	if err := os.Remove(s.pathFor(attachmentID)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrAttachmentNotFound
		}

		return fmt.Errorf("delete encrypted attachment: %w", err)
	}

	return nil
}

func (s *AttachmentStore) Close() error {
	if s == nil {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}

	clear(s.key)
	s.key = nil
	s.closed = true

	return nil
}

func (s *AttachmentStore) pathFor(attachmentID id.UUID) string {
	return filepath.Join(s.root, attachmentID.String()+".flatt")
}

func makeAttachmentHeader(
	attachmentID id.UUID,
	plainSize uint64,
	fileSalt [32]byte,
) []byte {
	header := make([]byte, attachmentHeaderSize)

	copy(header[:8], attachmentMagic)
	binary.BigEndian.PutUint16(header[8:10], attachmentFormatVersion)
	binary.BigEndian.PutUint32(header[10:14], attachmentChunkSize)
	binary.BigEndian.PutUint64(header[14:22], plainSize)
	copy(header[22:54], fileSalt[:])
	copy(header[54:70], attachmentID[:])

	return header
}

// Each attachment receives an independent subkey.
func deriveAttachmentFileKey(
	masterAttachmentKey []byte,
	salt []byte,
	attachmentID id.UUID,
) ([]byte, error) {
	if len(masterAttachmentKey) != PurposeKeySize {
		return nil, errors.New("attachment key must be exactly 32 bytes")
	}

	if len(salt) != 32 {
		return nil, errors.New("attachment file salt must be exactly 32 bytes")
	}

	info := []byte(
		"com.finishline.attachment.file/v1/" +
			attachmentID.String(),
	)

	reader := hkdf.New(
		sha256.New,
		masterAttachmentKey,
		salt,
		info,
	)

	key := make([]byte, PurposeKeySize)

	if _, err := io.ReadFull(reader, key); err != nil {
		clear(key)
		return nil, fmt.Errorf("derive per-file attachment key: %w", err)
	}

	return key, nil
}

// The per-file key is unique; the counter prevents nonce reuse within that file.
func attachmentNonce(index uint64) [12]byte {
	var nonce [12]byte

	copy(nonce[:4], []byte("FLAT"))
	binary.BigEndian.PutUint64(nonce[4:], index)

	return nonce
}

func attachmentAAD(
	header []byte,
	kind byte,
	index uint64,
	plainLength uint32,
) []byte {
	aad := make([]byte, len(header)+13)

	copy(aad, header)
	aad[len(header)] = kind

	binary.BigEndian.PutUint64(
		aad[len(header)+1:len(header)+9],
		index,
	)

	binary.BigEndian.PutUint32(
		aad[len(header)+9:],
		plainLength,
	)

	return aad
}

func newAttachmentAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("initialize attachment encryption: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("initialize attachment authentication: %w", err)
	}

	return aead, nil
}

func writeAll(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)
		if err != nil {
			return err
		}

		if n <= 0 {
			return io.ErrShortWrite
		}

		data = data[n:]
	}

	return nil
}
