package newtype

import "fmt"

// String is a strongly-typed wrapper for string values with:
// - explicit zero-value semantics (Required/Optional)
// - a single rule type (which may be a composed rule like AndString[A,B])
type String[Z ZeroMode, R StringRule] struct {
	value string
}

// String returns the raw string value.
func (s String[Z, R]) String() string {
	return s.value
}

// GoString provides a debug-friendly representation.
func (s String[Z, R]) GoString() string {
	return fmt.Sprintf("%T(%q)", s, s.value)
}

// Validate validates the current value according to Z and R.
func (s String[Z, R]) Validate() error {
	return validateString[Z, R](s.value)
}

// NewString constructs and validates a new String.
func NewString[Z ZeroMode, R StringRule](raw string) (String[Z, R], error) {
	if err := validateString[Z, R](raw); err != nil {
		return String[Z, R]{}, err
	}
	return String[Z, R]{value: raw}, nil
}

// MustString panics on error. Useful in tests and fixtures.
func MustString[Z ZeroMode, R StringRule](raw string) String[Z, R] {
	v, err := NewString[Z, R](raw)
	if err != nil {
		panic(err)
	}
	return v
}

func validateString[Z ZeroMode, R StringRule](raw string) error {
	var z Z
	if raw == "" && !z.allowZero() {
		return ErrZeroValue
	}

	var r R
	return r.validate(raw)
}

// setRawUnchecked is used internally by New[T].
// It intentionally bypasses validation; validation must be performed separately.
func (s *String[Z, R]) setRawUnchecked(raw string) {
	s.value = raw
}
