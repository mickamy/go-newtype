package newtype

import "reflect"

func typeKey[T any]() reflect.Type {
	var zero T
	return reflect.TypeOf(zero)
}
