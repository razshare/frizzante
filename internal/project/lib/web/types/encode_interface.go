package types

import (
	"errors"
	"reflect"
	"strings"
)

// EncodeInterface encodes a map or a struct as a deep map.
func EncodeInterface(frm any) (out map[string]any, err error) {
	if frm == nil {
		out = nil
		return
	}
	vl := reflect.ValueOf(frm)
	k := vl.Kind()
	if k == reflect.Pointer {
		vl = vl.Elem()
	}
	if k == reflect.Map {
		out = frm.(map[string]any)
		return
	}
	if k != reflect.Struct {
		return nil, errors.New("only maps and structs can be converted to deep maps")
	}
	t := vl.Type()
	c := vl.NumField()
	out = make(map[string]any)
	for i := range c {
		fld := t.Field(i)
		if strings.ToLower(fld.Name[0:1]) == fld.Name[0:1] {
			continue
		}
		if jsn := fld.Tag.Get("json"); jsn != "" {
			if out[jsn], err = EncodeValue(vl.Field(i)); err != nil {
				return
			}
		} else {
			if out[fld.Name], err = EncodeValue(vl.Field(i)); err != nil {
				return
			}
		}
	}
	return out, nil
}
