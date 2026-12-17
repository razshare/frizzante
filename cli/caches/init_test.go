package caches

import (
	"path/filepath"
	"testing"

	"github.com/razshare/frizzante/v2/cli/tui/console"
	"github.com/razshare/frizzante/v2/internal/project/lib/core/files"
)

func TestInit(t *testing.T) {
	var failure console.Failure = func(message string) {}
	var success console.Success = func(message string) {}
	if !Init(failure, success, "test.zip", filepath.Join(".gen", "download")) {
		t.Fatal("could not initialize cache")
	}
	if !files.IsDirectory(".gen/download") {
		t.Fatal(".gen/download should exist")
	}
}
