package newtype

import "errors"

var (
	// ErrZeroValue is returned when a required newtype receives a zero value.
	ErrZeroValue = errors.New("newtype: zero value is not allowed")

	// ErrNullValue is returned when a required newtype receives JSON null / SQL NULL.
	ErrNullValue = errors.New("newtype: null is not allowed")

	// ErrInvalidPrefix is returned when a prefix rule fails.
	ErrInvalidPrefix = errors.New("newtype: invalid Prefix")

	// ErrInvalidRegex is returned when a regex rule fails.
	ErrInvalidRegex = errors.New("newtype: invalid format")

	// ErrTooLong is returned when a max length rule fails.
	ErrTooLong = errors.New("newtype: value is too long")

	// ErrTooShort is returned when a min length rule fails.
	ErrTooShort = errors.New("newtype: value is too short")

	// ErrTooSmall is returned when a min rule fails.
	ErrTooSmall = errors.New("newtype: value is too small")

	// ErrTooLarge is returned when a max rule fails.
	ErrTooLarge = errors.New("newtype: value is too large")
)
