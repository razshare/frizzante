package types

import "reflect"

// EncodeValue encodes a value recursively.
//
// Slices and arrays are encoded as slices. Complex types within the resulting slices are also encoded.
//
// Interfaces, structs and maps are encoded as maps. Complex types within the resulting maps are also encoded.
//
// Pointers are unwrapped.
func EncodeValue(val reflect.Value) (out any, err error) {
	k := val.Kind()
	switch k {
	case reflect.Slice,
		reflect.Array:
		c := val.Len()
		its := make([]any, c)
		for i := range c {
			it := val.Index(i)
			if its[i], err = EncodeValue(it); err != nil {
				return
			}
		}
		out = its
	case reflect.Struct,
		reflect.Map,
		reflect.Interface:
		out, err = EncodeInterface(val.Interface())
	case reflect.Pointer:
		out, err = EncodeValue(val.Elem())
	default:
		out = val.Interface()
	}
	return
}
