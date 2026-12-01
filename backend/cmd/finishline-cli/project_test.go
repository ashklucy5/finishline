package main

import (
	"bytes"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestParseProjectDate(t *testing.T) {
	got, err := parseProjectDate("2026-11-30")
	if err != nil {
		t.Fatalf("parse date: %v", err)
	}

	if got == nil {
		t.Fatal("expected parsed date")
	}

	expected := time.Date(
		2026,
		time.November,
		30,
		0,
		0,
		0,
		0,
		time.UTC,
	)

	if !got.Equal(expected) {
		t.Fatalf("got %v, want %v", got, expected)
	}
}

func TestParseProjectDateAllowsEmptyValue(t *testing.T) {
	got, err := parseProjectDate("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != nil {
		t.Fatal("expected nil date")
	}
}

func TestParseProjectDateRejectsInvalidFormat(t *testing.T) {
	invalid := []string{
		"30-11-2026",
		"2026/11/30",
		"not-a-date",
	}

	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, err := parseProjectDate(value); err == nil {
				t.Fatalf("expected error for %q", value)
			}
		})
	}
}

func TestParseProjectPriority(t *testing.T) {
	for value := 1; value <= 5; value++ {
		if _, err := parseProjectPriority(value); err != nil {
			t.Errorf(
				"priority %d should be valid: %v",
				value,
				err,
			)
		}
	}
}

func TestParseProjectPriorityRejectsInvalidValues(t *testing.T) {
	for _, value := range []int{-1, 0, 6, 100} {
		if _, err := parseProjectPriority(value); err == nil {
			t.Errorf(
				"priority %d should be rejected",
				value,
			)
		}
	}
}

func TestParseProjectID(t *testing.T) {
	generated, err := id.NewUUIDv7()
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := parseProjectID(generated.String())
	if err != nil {
		t.Fatalf("parse project ID: %v", err)
	}

	if parsed != generated {
		t.Fatal("parsed UUID differs from original")
	}
}

func TestParseProjectIDRejectsInvalidValue(t *testing.T) {
	if _, err := parseProjectID("invalid-id"); err == nil {
		t.Fatal("expected invalid project ID error")
	}
}

func TestFormatProjectDate(t *testing.T) {
	if got := formatProjectDate(nil); got != "-" {
		t.Fatalf("got %q, want %q", got, "-")
	}

	value := time.Date(
		2026,
		time.November,
		30,
		12,
		30,
		0,
		0,
		time.UTC,
	)

	if got := formatProjectDate(&value); got != "2026-11-30" {
		t.Fatalf("unexpected date: %q", got)
	}
}

func TestFlagWasSet(t *testing.T) {
	var output bytes.Buffer

	fs := newProjectFlagSet(
		"project test",
		&output,
	)

	title := fs.String("title", "", "Project title")

	if err := fs.Parse([]string{"--title", "FINISHLINE"}); err != nil {
		t.Fatal(err)
	}

	if !flagWasSet(fs, "title") {
		t.Fatal("title flag should be detected")
	}

	if *title != "FINISHLINE" {
		t.Fatalf("unexpected title: %q", *title)
	}
}
