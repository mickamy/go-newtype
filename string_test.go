package newtype_test

import (
	"errors"
	"testing"

	"github.com/mickamy/go-newtype"
)

func TestNewString_Required(t *testing.T) {
	t.Parallel()

	_, err := newtype.NewString[newtype.Required, UserRule]("")
	if !errors.Is(err, newtype.ErrZeroValue) {
		t.Fatalf("expected ErrZeroValue, got %v", err)
	}

	_, err = newtype.NewString[newtype.Required, UserRule]("ord_1")
	if !errors.Is(err, newtype.ErrInvalidPrefix) {
		t.Fatalf("expected ErrInvalidPrefix, got %v", err)
	}

	_, err = newtype.NewString[newtype.Required, UserRule]("usr_1")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestNewString_Optional(t *testing.T) {
	t.Parallel()

	_, err := newtype.NewString[newtype.Optional, newtype.NoopRule[string]]("")
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}
