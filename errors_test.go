package mapper

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrNoRows(t *testing.T) {
	if ErrNoRows == nil {
		t.Fatal("expected ErrNoRows to be non-nil")
	}

	if ErrNoRows.Error() != "mapper: no rows" {
		t.Fatalf("unexpected ErrNoRows message: %q", ErrNoRows.Error())
	}
}

func TestErrTooManyRows(t *testing.T) {
	if ErrTooManyRows == nil {
		t.Fatal("expected ErrTooManyRows to be non-nil")
	}

	if ErrTooManyRows.Error() != "mapper: too many rows" {
		t.Fatalf("unexpected ErrTooManyRows message: %q", ErrTooManyRows.Error())
	}
}

func TestSentinelErrorsAreDifferent(t *testing.T) {
	if ErrNoRows == ErrTooManyRows {
		t.Fatal("expected ErrNoRows and ErrTooManyRows to be different errors")
	}
}

func TestErrorsIsErrNoRows(t *testing.T) {
	err := fmt.Errorf("query user: %w", ErrNoRows)

	if !errors.Is(err, ErrNoRows) {
		t.Fatalf("expected errors.Is to match ErrNoRows")
	}

	if errors.Is(err, ErrTooManyRows) {
		t.Fatalf("did not expect errors.Is to match ErrTooManyRows")
	}
}

func TestErrorsIsErrTooManyRows(t *testing.T) {
	err := fmt.Errorf("query user: %w", ErrTooManyRows)

	if !errors.Is(err, ErrTooManyRows) {
		t.Fatalf("expected errors.Is to match ErrTooManyRows")
	}

	if errors.Is(err, ErrNoRows) {
		t.Fatalf("did not expect errors.Is to match ErrNoRows")
	}
}
