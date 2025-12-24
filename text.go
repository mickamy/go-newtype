package newtype

import (
	"strconv"
)

// MarshalText implements encoding.TextMarshaler.
func (s String[Z, R]) MarshalText() ([]byte, error) {
	var z Z
	if s.value == "" {
		if z.allowZero() {
			return []byte{}, nil
		}
		return nil, ErrZeroValue
	}
	return []byte(s.value), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (s *String[Z, R]) UnmarshalText(text []byte) error {
	// Treat nil the same as empty.
	if len(text) == 0 {
		var z Z
		if !z.allowZero() {
			return ErrZeroValue
		}
		*s = String[Z, R]{value: ""}
		return nil
	}

	// Validate using the standard constructor.
	v, err := NewString[Z, R](string(text))
	if err != nil {
		return err
	}
	*s = v
	return nil
}

// MarshalText implements encoding.TextMarshaler.
func (n Int64[Z, R]) MarshalText() ([]byte, error) {
	var z Z
	if n.value == 0 {
		if z.allowZero() {
			return []byte{}, nil
		}
		return nil, ErrZeroValue
	}
	return []byte(strconv.FormatInt(n.value, 10)), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (n *Int64[Z, R]) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		var z Z
		if !z.allowZero() {
			return ErrZeroValue
		}
		*n = Int64[Z, R]{value: 0}
		return nil
	}

	v, err := strconv.ParseInt(string(text), 10, 64)
	if err != nil {
		return err
	}

	out, err := NewInt64[Z, R](v)
	if err != nil {
		return err
	}
	*n = out
	return nil
}
