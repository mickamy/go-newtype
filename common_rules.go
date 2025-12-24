package newtype

type NoopRule[T any] struct{}

func (NoopRule[T]) rule()            {}
func (NoopRule[T]) validate(T) error { return nil }
