package id

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

const maxUnixMillis uint64 = (1 << 48) - 1

// UUID represents a 128-bit universally unique identifier.
type UUID [16]byte

// NewUUIDv7 generates a time-ordered UUIDv7.
func NewUUIDv7() (UUID, error) {
	return NewUUIDv7At(time.Now())
}

// NewUUIDv7At generates a UUIDv7 using the supplied timestamp.
func NewUUIDv7At(now time.Time) (UUID, error) {
	var value UUID

	millis := now.UnixMilli()

	if millis < 0 || uint64(millis) > maxUnixMillis {
		return value, errors.New(
			"timestamp outside UUIDv7 range",
		)
	}

	if _, err := rand.Read(value[:]); err != nil {
		return UUID{}, fmt.Errorf(
			"generate UUID randomness: %w",
			err,
		)
	}

	timestamp := uint64(millis)

	// UUIDv7: 48-bit Unix timestamp.
	value[0] = byte(timestamp >> 40)
	value[1] = byte(timestamp >> 32)
	value[2] = byte(timestamp >> 24)
	value[3] = byte(timestamp >> 16)
	value[4] = byte(timestamp >> 8)
	value[5] = byte(timestamp)

	// UUID version 7.
	value[6] = (value[6] & 0x0f) | 0x70

	// RFC 4122 variant.
	value[8] = (value[8] & 0x3f) | 0x80

	return value, nil
}

// Parse parses a canonical UUID string.
func Parse(value string) (UUID, error) {
	var result UUID

	if len(value) != 36 ||
		value[8] != '-' ||
		value[13] != '-' ||
		value[18] != '-' ||
		value[23] != '-' {
		return result, errors.New("invalid UUID format")
	}

	compact := make([]byte, 0, 32)

	for i := range value {
		if value[i] != '-' {
			compact = append(compact, value[i])
		}
	}

	if _, err := hex.Decode(result[:], compact); err != nil {
		return UUID{}, fmt.Errorf(
			"decode UUID: %w",
			err,
		)
	}

	return result, nil
}

// Bytes returns a copy of the UUID's binary representation.
func (u UUID) Bytes() []byte {
	return append([]byte(nil), u[:]...)
}

// String returns the canonical UUID representation.
func (u UUID) String() string {
	var encoded [36]byte

	hex.Encode(encoded[0:8], u[0:4])
	encoded[8] = '-'

	hex.Encode(encoded[9:13], u[4:6])
	encoded[13] = '-'

	hex.Encode(encoded[14:18], u[6:8])
	encoded[18] = '-'

	hex.Encode(encoded[19:23], u[8:10])
	encoded[23] = '-'

	hex.Encode(encoded[24:36], u[10:16])

	return string(encoded[:])
}

// IsZero reports whether the UUID is uninitialized.
func (u UUID) IsZero() bool {
	return u == UUID{}
}
