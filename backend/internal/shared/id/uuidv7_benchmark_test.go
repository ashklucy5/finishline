package id

import "testing"

func BenchmarkNewUUIDv7(b *testing.B) {
	b.ReportAllocs()

	for b.Loop() {
		if _, err := NewUUIDv7(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUUIDString(b *testing.B) {
	value, err := NewUUIDv7()
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()

	for b.Loop() {
		_ = value.String()
	}
}

func BenchmarkUUIDParse(b *testing.B) {
	value, err := NewUUIDv7()
	if err != nil {
		b.Fatal(err)
	}

	encoded := value.String()

	b.ReportAllocs()

	for b.Loop() {
		if _, err := Parse(encoded); err != nil {
			b.Fatal(err)
		}
	}
}
