package newtype

import (
	"fmt"
	"strconv"
)

// Int64 is a strongly-typed wrapper for int64 values with:
// - explicit zero-value semantics (Required/Optional)
// - a single rule type (which may be a composed rule like AndInt64[A,B])
type Int64[Z ZeroMode, R Int64Rule] struct {
	value int64
}

// Int64 returns the raw int64 value.
func (n Int64[Z, R]) Int64() int64 {
	return n.value
}

// GoString provides a debug-friendly representation.
func (n Int64[Z, R]) GoString() string {
	return fmt.Sprintf("%T(%d)", n, n.value)
}

// Validate validates the current value according to Z and R.
func (n Int64[Z, R]) Validate() error {
	return validateInt64[Z, R](n.value)
}

// NewInt64 constructs and validates a new Int64.
func NewInt64[Z ZeroMode, R Int64Rule](v int64) (Int64[Z, R], error) {
	if err := validateInt64[Z, R](v); err != nil {
		return Int64[Z, R]{}, err
	}
	return Int64[Z, R]{value: v}, nil
}

// MustInt64 panics on error. Useful in tests and fixtures.
func MustInt64[Z ZeroMode, R Int64Rule](v int64) Int64[Z, R] {
	out, err := NewInt64[Z, R](v)
	if err != nil {
		panic(err)
	}
	return out
}

// ParseInt64 parses a decimal string and validates it.
// This is convenient for env/YAML-like inputs.
func ParseInt64[Z ZeroMode, R Int64Rule](raw string) (Int64[Z, R], error) {
	i, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return Int64[Z, R]{}, err
	}
	return NewInt64[Z, R](i)
}

func validateInt64[Z ZeroMode, R Int64Rule](v int64) error {
	var z Z
	if v == 0 && !z.allowZero() {
		return ErrZeroValue
	}

	var r R
	return r.validate(v)
}
