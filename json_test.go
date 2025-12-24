package newtype_test

import (
	"encoding/json"
	"testing"

	"github.com/mickamy/go-newtype"
)

func TestJSON_Semantics(t *testing.T) {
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

				if err := json.Unmarshal([]byte("null"), &id); err != newtype.ErrNullValue {
					t.Fatalf("expected ErrNullValue, got %v", err)
				}

				if err := json.Unmarshal([]byte(`""`), &id); err != newtype.ErrZeroValue {
					t.Fatalf("expected ErrZeroValue, got %v", err)
				}
			},
			optional: func(t *testing.T) {
				t.Parallel()

				var id OptUserID

				if err := json.Unmarshal([]byte("null"), &id); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if id.String() != "" {
					t.Fatalf("expected zero value, got %q", id.String())
				}

				b, err := json.Marshal(id)
				if err != nil {
					t.Fatalf("marshal error: %v", err)
				}
				if string(b) != "null" {
					t.Fatalf("expected null, got %s", string(b))
				}
			},
		},
		{
			name: "Int64",
			required: func(t *testing.T) {
				t.Parallel()

				var n newtype.Int64[newtype.Required, AgeRule]

				if err := json.Unmarshal([]byte("null"), &n); err != newtype.ErrNullValue {
					t.Fatalf("expected ErrNullValue, got %v", err)
				}

				// Note: zero numeric value is treated as zero value for Required.
				if err := json.Unmarshal([]byte("0"), &n); err != newtype.ErrZeroValue {
					t.Fatalf("expected ErrZeroValue, got %v", err)
				}
			},
			optional: func(t *testing.T) {
				t.Parallel()

				var n newtype.Int64[newtype.Optional, AgeRule]

				if err := json.Unmarshal([]byte("null"), &n); err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				if n.Int64() != 0 {
					t.Fatalf("expected zero value, got %d", n.Int64())
				}

				b, err := json.Marshal(n)
				if err != nil {
					t.Fatalf("marshal error: %v", err)
				}
				if string(b) != "null" {
					t.Fatalf("expected null, got %s", string(b))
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
