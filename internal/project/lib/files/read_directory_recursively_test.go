package files

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestReadDirectory(t *testing.T) {
	ents, err := ReadDirectoryRecursively("dir")
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != 2 {
		t.Fatal("ents should contain 2 items")
	}
	if !slices.Contains(ents, filepath.Join("dir", "subdir", "test.txt")) {
		t.Fatal("ents should contain dir/subdir/test.txt")
	}
	if !slices.Contains(ents, filepath.Join("dir", "test.txt")) {
		t.Fatal("ents should contain dir/test.txt")
	}
}
