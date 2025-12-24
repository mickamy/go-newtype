package newtype

// Int64Rule validates an int64 value before it becomes a newtype.
type Int64Rule interface {
	rule()
	validate(int64) error
}

// AndInt64 composes two rules (A then B).
// Nesting AndInt64 allows arbitrary-length composition.
type AndInt64[A Int64Rule, B Int64Rule] struct{}

func (AndInt64[A, B]) rule() {}

func (AndInt64[A, B]) validate(v int64) error {
	var a A
	if err := a.validate(v); err != nil {
		return err
	}
	var b B
	if err := b.validate(v); err != nil {
		return err
	}
	return nil
}

// MinProvider provides a minimum value.
type MinProvider interface {
	Min() int64
}

// Min enforces v >= Min().
type Min[N MinProvider] struct{}

func (Min[N]) rule() {}

func (r Min[N]) validate(v int64) error {
	var n N
	if v < n.Min() {
		return wrapRuleErr(r, ErrTooSmall)
	}
	return nil
}

// MaxProvider provides a maximum value.
type MaxProvider interface {
	Max() int64
}

// Max enforces v <= Max().
type Max[N MaxProvider] struct{}

func (Max[N]) rule() {}

func (r Max[N]) validate(v int64) error {
	var n N
	if v > n.Max() {
		return wrapRuleErr(r, ErrTooLarge)
	}
	return nil
}
