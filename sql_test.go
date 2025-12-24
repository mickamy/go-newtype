package newtype_test

import (
	"errors"
	"testing"

	"github.com/mickamy/go-newtype"
)

func TestSQL_NULL_Semantics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string

		optional func(t *testing.T)
		required func(t *testing.T)
	}{
		{
			name: "String",
			optional: func(t *testing.T) {
				t.Parallel()

				var v newtype.String[newtype.Optional, UserRule]

				// Scan NULL -> zero value
				if err := v.Scan(nil); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if v.String() != "" {
					t.Fatalf("expected zero value, got %q", v.String())
				}

				// Value zero -> NULL
				out, err := v.Value()
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if out != nil {
					t.Fatalf("expected nil (SQL NULL), got %#v", out)
				}
			},
			required: func(t *testing.T) {
				t.Parallel()

				var v newtype.String[newtype.Required, UserRule]

				if err := v.Scan(nil); !errors.Is(err, newtype.ErrNullValue) {
					t.Fatalf("expected ErrNullValue, got %v", err)
				}
			},
		},
		{
			name: "Int64",
			optional: func(t *testing.T) {
				t.Parallel()

				var v newtype.Int64[newtype.Optional, AgeRule]

				// Scan NULL -> zero value
				if err := v.Scan(nil); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if v.Int64() != 0 {
					t.Fatalf("expected zero value, got %d", v.Int64())
				}

				// Value zero -> NULL
				out, err := v.Value()
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if out != nil {
					t.Fatalf("expected nil (SQL NULL), got %#v", out)
				}
			},
			required: func(t *testing.T) {
				t.Parallel()

				var v newtype.Int64[newtype.Required, AgeRule]

				if err := v.Scan(nil); !errors.Is(err, newtype.ErrNullValue) {
					t.Fatalf("expected ErrNullValue, got %v", err)
				}
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			t.Run("Optional", tt.optional)
			t.Run("Required", tt.required)
		})
	}
}
