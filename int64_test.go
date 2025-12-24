package newtype_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/mickamy/go-newtype"
)

func TestInt64_Validate(t *testing.T) {
	_, err := newtype.NewInt64[newtype.Required, AgeRule](0)
	if !errors.Is(err, newtype.ErrZeroValue) {
		t.Fatalf("expected ErrZeroValue, got %v", err)
	}

	_, err = newtype.NewInt64[newtype.Required, AgeRule](17)
	if !errors.Is(err, newtype.ErrTooSmall) {
		t.Fatalf("expected ErrTooSmall, got %v", err)
	}

	_, err = newtype.NewInt64[newtype.Required, AgeRule](121)
	if !errors.Is(err, newtype.ErrTooLarge) {
		t.Fatalf("expected ErrTooLarge, got %v", err)
	}

	v, err := newtype.NewInt64[newtype.Required, AgeRule](18)
	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if v.Int64() != 18 {
		t.Fatalf("expected 18, got %d", v.Int64())
	}
}

func TestInt64_JSON_OptionalNull(t *testing.T) {
	var a OptAge

	if err := json.Unmarshal([]byte("null"), &a); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	if a.Int64() != 0 {
		t.Fatalf("expected 0, got %d", a.Int64())
	}

	b, err := json.Marshal(a)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	if string(b) != "null" {
		t.Fatalf("expected null, got %s", string(b))
	}
}
