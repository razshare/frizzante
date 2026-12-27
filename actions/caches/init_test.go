package caches

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/razshare/frizzante/v2/internal/project/lib/files"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/term/history"
)

func TestInit(t *testing.T) {
	h := history.Proxy(console.Theme{}, os.Stdout)
	if !Init(h, "test.zip", filepath.Join(".gen", "download")) {
		t.Fatal("could not initialize cache")
	}
	if !files.IsDirectory(".gen/download") {
		t.Fatal(".gen/download should exist")
	}
}
