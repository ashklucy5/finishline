package id

import (
	"bytes"
	"testing"
	"time"
)

func TestNewUUIDv7AtEncodesTimestampVersionAndVariant(
	t *testing.T,
) {
	fixed := time.Date(
		2026,
		time.November,
		30,
		8,
		15,
		30,
		123_000_000,
		time.UTC,
	)

	got, err := NewUUIDv7At(fixed)
	if err != nil {
		t.Fatalf("NewUUIDv7At() error: %v", err)
	}

	if version := got[6] >> 4; version != 7 {
		t.Fatalf("version = %d, want 7", version)
	}

	if variant := got[8] >> 6; variant != 2 {
		t.Fatalf("variant = %b, want 10", variant)
	}

	encodedMillis :=
		uint64(got[0])<<40 |
			uint64(got[1])<<32 |
			uint64(got[2])<<24 |
			uint64(got[3])<<16 |
			uint64(got[4])<<8 |
			uint64(got[5])

	if encodedMillis != uint64(fixed.UnixMilli()) {
		t.Fatalf(
			"timestamp = %d, want %d",
			encodedMillis,
			fixed.UnixMilli(),
		)
	}
}

func TestNewUUIDv7RejectsTimeBeforeUnixEpoch(
	t *testing.T,
) {
	beforeEpoch := time.Unix(-1, 0).UTC()

	if _, err := NewUUIDv7At(beforeEpoch); err == nil {
		t.Fatal("timestamp before Unix epoch was accepted")
	}
}

func TestNewUUIDv7RejectsTimestampOutside48BitRange(
	t *testing.T,
) {
	outsideRange := time.Date(
		12000,
		time.January,
		1,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	if _, err := NewUUIDv7At(outsideRange); err == nil {
		t.Fatal("timestamp outside UUIDv7 range was accepted")
	}
}

func TestUUIDStringParseRoundTrip(t *testing.T) {
	original, err := NewUUIDv7()
	if err != nil {
		t.Fatalf("NewUUIDv7() error: %v", err)
	}

	encoded := original.String()

	if len(encoded) != 36 {
		t.Fatalf(
			"UUID string length = %d, want 36",
			len(encoded),
		)
	}

	parsed, err := Parse(encoded)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	if parsed != original {
		t.Fatalf(
			"parsed UUID = %v, want %v",
			parsed,
			original,
		)
	}
}

func TestParseRejectsInvalidUUID(t *testing.T) {
	invalidValues := []string{
		"",
		"not-a-uuid",
		"00000000-0000-0000-0000-00000000000g",
		"00000000000000000000000000000000",
	}

	for _, value := range invalidValues {
		t.Run(value, func(t *testing.T) {
			if _, err := Parse(value); err == nil {
				t.Fatalf(
					"Parse(%q) succeeded, want error",
					value,
				)
			}
		})
	}
}

func TestBytesReturnsIndependentCopy(t *testing.T) {
	original, err := NewUUIDv7()
	if err != nil {
		t.Fatalf("NewUUIDv7() error: %v", err)
	}

	encoded := original.Bytes()

	if len(encoded) != 16 {
		t.Fatalf(
			"Bytes() length = %d, want 16",
			len(encoded),
		)
	}

	encoded[0] ^= 0xff

	if bytes.Equal(encoded, original[:]) {
		t.Fatal("Bytes() returned a reference to internal UUID data")
	}
}

func TestIsZero(t *testing.T) {
	if !(UUID{}).IsZero() {
		t.Fatal("zero UUID should return true")
	}

	generated, err := NewUUIDv7()
	if err != nil {
		t.Fatalf("NewUUIDv7() error: %v", err)
	}

	if generated.IsZero() {
		t.Fatal("generated UUID should not be zero")
	}
}
