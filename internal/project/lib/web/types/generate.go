package types

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"unicode"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
)

func Generate[T any]() (err error) {
	to := filepath.Join("app", "lib", "types", "server")
	var val T
	t := reflect.TypeOf(val)
	var pkgs = map[string][]string{}
	var defs = map[string]map[string][]string{}
	if _, err = Define(t, pkgs, defs); err != nil {
		return
	}
	if !files.IsDirectory(filepath.Join(to)) {
		if err = os.MkdirAll(filepath.Join(to), os.ModePerm); err != nil {
			return
		}
	}
	p1s := []string{"main"}
	p2s := "main"
	pkp := t.PkgPath()
	for _, p1 := range p1s {
		pkp = strings.ReplaceAll(pkp, p1, p2s)
	}
	dir := filepath.Join(to, strings.ReplaceAll(pkp, "/", string(filepath.Separator)))
	if !files.IsDirectory(dir) {
		if err = os.MkdirAll(dir, os.ModePerm); err != nil {
			return
		}
	}
	pts := strings.Split(t.PkgPath(), "/")
	c := len(pts)
	pkg := pts[c-1]
	var gbl strings.Builder
	var nbl strings.Builder
	if _, err = fmt.Fprintf(&gbl, "export type %s = %s.%s\n\n", t.Name(), pkg, t.Name()); err != nil {
		return
	}
	for ns, def := range defs {
		nbl.Reset()
		if _, err = fmt.Fprintf(&nbl, "export declare namespace %s {\n", ns); err != nil {
			return
		}
		for n, lns := range def {
			if _, err = fmt.Fprintf(&nbl, "    export type %s = {\n", n); err != nil {
				return
			}
			for _, line := range lns {
				if _, err = fmt.Fprintf(&nbl, "        %s\n", line); err != nil {
					return
				}
			}
			nbl.WriteString("    }\n")
		}
		nbl.WriteString("}\n\n")
		gbl.WriteString(strings.TrimSpace(nbl.String()))
		gbl.WriteString("\n\n")
	}
	var bl strings.Builder
	for idx, char := range t.Name() {
		if !unicode.IsUpper(char) {
			bl.WriteString(string(char))
			continue
		}
		if idx != 0 {
			bl.WriteString("_")
		}
		bl.WriteString(strings.ToLower(string(char)))
	}
	fn := filepath.Join(dir, bl.String()+".d.ts")
	if err = os.WriteFile(fn, []byte(strings.TrimSpace(gbl.String())), os.ModePerm); err != nil {
		return
	}
	return
}
