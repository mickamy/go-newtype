package newtype

import (
	"bytes"
	"encoding/json"
	"errors"
)

// MarshalJSON marshals Optional zero values as JSON null (NULL-friendly encoding).
func (s String[Z, R]) MarshalJSON() ([]byte, error) {
	var z Z
	if s.value == "" {
		if !z.allowZero() {
			return nil, ErrZeroValue
		}
		// Optional zero -> null
		return []byte("null"), nil
	}
	return json.Marshal(s.value)
}

// UnmarshalJSON decodes JSON string or null into the newtype.
func (s *String[Z, R]) UnmarshalJSON(b []byte) error {
	if len(b) == 0 {
		return errors.New("newtype: empty json input")
	}

	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		var z Z
		if !z.allowZero() {
			return ErrNullValue
		}
		// Optional: null -> zero value
		*s = String[Z, R]{value: ""}
		return nil
	}

	var raw string
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}

	v, err := NewString[Z, R](raw)
	if err != nil {
		return err
	}
	*s = v
	return nil
}

// MarshalJSON marshals Optional zero values as JSON null (NULL-friendly encoding).
func (n Int64[Z, R]) MarshalJSON() ([]byte, error) {
	var z Z
	if n.value == 0 {
		if !z.allowZero() {
			return nil, ErrZeroValue
		}
		return []byte("null"), nil
	}
	return json.Marshal(n.value)
}

// UnmarshalJSON decodes JSON number or null into the newtype.
func (n *Int64[Z, R]) UnmarshalJSON(b []byte) error {
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		var z Z
		if !z.allowZero() {
			return ErrNullValue
		}
		*n = Int64[Z, R]{value: 0}
		return nil
	}

	var v int64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}

	out, err := NewInt64[Z, R](v)
	if err != nil {
		return err
	}
	*n = out
	return nil
}
