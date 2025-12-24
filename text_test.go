package newtype_test

import (
	"testing"

	"github.com/mickamy/go-newtype"
)

func TestText_Semantics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string

		required func(t *testing.T)
		optional func(t *testing.T)
	}{
		{
			name: "String",
			required: func(t *testing.T) {
				t.Parallel()

				var id UserID

				// Empty text should fail for Required.
				if err := id.UnmarshalText(nil); err != newtype.ErrZeroValue {
					t.Fatalf("expected ErrZeroValue, got %v", err)
				}
				if err := id.UnmarshalText([]byte("")); err != newtype.ErrZeroValue {
					t.Fatalf("expected ErrZeroValue, got %v", err)
				}

				// Valid text should pass.
				if err := id.UnmarshalText([]byte("usr_1")); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}

				// Marshal should fail for zero value in Required.
				var zero UserID
				if _, err := zero.MarshalText(); err != newtype.ErrZeroValue {
					t.Fatalf("expected ErrZeroValue, got %v", err)
				}
			},
			optional: func(t *testing.T) {
				t.Parallel()

				var id OptUserID

				// Empty text should become zero value for Optional.
				if err := id.UnmarshalText(nil); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if id.String() != "" {
					t.Fatalf("expected zero value, got %q", id.String())
				}

				// Marshal zero value should produce empty text.
				b, err := id.MarshalText()
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if len(b) != 0 {
					t.Fatalf("expected empty text, got %q", string(b))
				}

				// Non-empty text should validate.
				if err := id.UnmarshalText([]byte("usr_2")); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if id.String() != "usr_2" {
					t.Fatalf("expected usr_2, got %q", id.String())
				}
			},
		},
		{
			name: "Int64",
			required: func(t *testing.T) {
				t.Parallel()

				var n newtype.Int64[newtype.Required, AgeRule]

				// Empty text should fail for Required.
				if err := n.UnmarshalText(nil); err != newtype.ErrZeroValue {
					t.Fatalf("expected ErrZeroValue, got %v", err)
				}
				if err := n.UnmarshalText([]byte("")); err != newtype.ErrZeroValue {
					t.Fatalf("expected ErrZeroValue, got %v", err)
				}

				// Valid text should pass.
				if err := n.UnmarshalText([]byte("18")); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}

				// Marshal should fail for zero value in Required.
				var zero newtype.Int64[newtype.Required, AgeRule]
				if _, err := zero.MarshalText(); err != newtype.ErrZeroValue {
					t.Fatalf("expected ErrZeroValue, got %v", err)
				}
			},
			optional: func(t *testing.T) {
				t.Parallel()

				var n newtype.Int64[newtype.Optional, AgeRule]

				// Empty text should become zero value for Optional.
				if err := n.UnmarshalText(nil); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if n.Int64() != 0 {
					t.Fatalf("expected zero value, got %d", n.Int64())
				}

				// Marshal zero value should produce empty text.
				b, err := n.MarshalText()
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if len(b) != 0 {
					t.Fatalf("expected empty text, got %q", string(b))
				}

				// Non-empty text should validate.
				if err := n.UnmarshalText([]byte("19")); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if n.Int64() != 19 {
					t.Fatalf("expected 19, got %d", n.Int64())
				}
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			t.Run("Required", tt.required)
			t.Run("Optional", tt.optional)
		})
	}
}
