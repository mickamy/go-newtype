package newtype

import (
	"database/sql/driver"
	"fmt"
	"strconv"
)

// Scan implements sql.Scanner.
func (s *String[Z, R]) Scan(src any) error {
	if src == nil {
		var z Z
		if !z.allowZero() {
			return ErrNullValue
		}
		*s = String[Z, R]{value: ""}
		return nil
	}

	var raw string
	switch v := src.(type) {
	case string:
		raw = v
	case []byte:
		raw = string(v)
	default:
		return fmt.Errorf("newtype: unsupported scan type %T", src)
	}

	val, err := NewString[Z, R](raw)
	if err != nil {
		return err
	}
	*s = val
	return nil
}

// Value implements driver.Valuer.
func (s String[Z, R]) Value() (driver.Value, error) {
	var z Z
	if s.value == "" {
		if z.allowZero() {
			return nil, nil
		}
		return nil, ErrZeroValue
	}
	return s.value, nil
}

// Scan implements sql.Scanner.
func (n *Int64[Z, R]) Scan(src any) error {
	if src == nil {
		var z Z
		if !z.allowZero() {
			return ErrNullValue
		}
		*n = Int64[Z, R]{value: 0}
		return nil
	}

	var v int64
	switch x := src.(type) {
	case int64:
		v = x
	case int32:
		v = int64(x)
	case int:
		v = int64(x)
	case []byte:
		i, err := strconv.ParseInt(string(x), 10, 64)
		if err != nil {
			return err
		}
		v = i
	case string:
		i, err := strconv.ParseInt(x, 10, 64)
		if err != nil {
			return err
		}
		v = i
	default:
		return fmt.Errorf("newtype: unsupported scan type %T", src)
	}

	out, err := NewInt64[Z, R](v)
	if err != nil {
		return err
	}
	*n = out
	return nil
}

// Value implements driver.Valuer.
func (n Int64[Z, R]) Value() (driver.Value, error) {
	var z Z
	if n.value == 0 {
		if z.allowZero() {
			return nil, nil
		}
		return nil, ErrZeroValue
	}
	return n.value, nil
}
