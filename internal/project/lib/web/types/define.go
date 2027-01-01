package types

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

func Define(t reflect.Type, pkgs map[string][]string, defs map[string]map[string][]string) (root string, err error) {
	k := t.Kind()
	switch k {
	case
		reflect.Pointer:
		root, err = Define(t.Elem(), pkgs, defs)
		return
	case
		reflect.Struct,
		reflect.Interface:
		n := t.Name()
		if n == "" {
			root = "unknown"
			return
		}
		pts := strings.Split(t.PkgPath(), "/")
		c := len(pts)
		pkg := pts[c-1]
		if _, x := defs[pkg]; !x {
			defs[pkg] = map[string][]string{}
		}
		if _, x := defs[pkg][n]; !x {
			defs[pkg][n] = make([]string, 0)
		}
		if _, x := pkgs[pkg]; x {
			if slices.Contains(pkgs[pkg], n) {
				root = pkg + "." + n
				return
			}
			pkgs[pkg] = append(pkgs[pkg], n)
		} else {
			pkgs[pkg] = []string{n}
		}
		root = pkg + "." + n
		c = t.NumField()
		for i := 0; i < c; i++ {
			fld := t.Field(i)
			if strings.ToLower(fld.Name[0:1]) == fld.Name[0:1] {
				continue
			}
			var nloc string
			var rloc string
			if tag := fld.Tag.Get("json"); tag != "" {
				nloc = tag
			} else {
				nloc = fld.Name
			}
			if rloc, err = Define(fld.Type, pkgs, defs); err != nil {
				return
			}
			if rloc != "" {
				defs[pkg][n] = append(defs[pkg][n], fmt.Sprintf("%s: %s", nloc, rloc))
			}
		}
		root = strings.TrimSpace(root)
	case
		reflect.Slice,
		reflect.Array:
		vt := t.Elem()
		var rloc string
		if rloc, err = Define(vt, pkgs, defs); err != nil {
			return
		}
		root = fmt.Sprintf("null|(%s[])", rloc)
	case
		reflect.Map:
		kt := t.Key()
		ktn := kt.Name()
		if !IsPrimitive(kt) {
			err = errors.New("map key type must be primitive")
			return
		}
		vt := t.Elem()
		var rloc string
		if rloc, err = Define(vt, pkgs, defs); err != nil {
			return
		}
		root = fmt.Sprintf("null|Record<%s, %s>", ktn, rloc)
	case
		reflect.Chan,
		reflect.Func,
		reflect.Invalid,
		reflect.UnsafePointer:
		err = fmt.Errorf("type %s of kind %s is not supported", t.String(), k.String())
	case
		reflect.Bool:
		root = "boolean"
	case
		reflect.Int,
		reflect.Int8,
		reflect.Int16,
		reflect.Int32,
		reflect.Int64,
		reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64,
		reflect.Float32,
		reflect.Float64,
		reflect.Complex128,
		reflect.Uintptr:
		root = "number"
	case
		reflect.String:
		root = "string"
	default:
		root = "unknown"
	}
	return
}
