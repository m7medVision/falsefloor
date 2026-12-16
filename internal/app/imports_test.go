package app_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStaffAndDecoyDoNotImportEachOther(t *testing.T) {
	t.Parallel()

	root := moduleRoot(t)

	staffDirs := []string{
		"internal/entity/staff",
		"internal/repo/staff",
		"internal/repo/persistent/staff",
		"internal/usecase/staff",
		"internal/seed/staff",
		"internal/controller/restapi/v1/staff",
	}
	decoyDirs := []string{
		"internal/entity/decoy",
		"internal/repo/decoy",
		"internal/repo/persistent/decoy",
		"internal/usecase/decoy",
		"internal/seed/decoy",
		"internal/controller/restapi/v1/decoy",
	}

	for _, dir := range staffDirs {
		if importsAny(t, filepath.Join(root, dir), "/decoy") {
			t.Fatalf("%s imports decoy", dir)
		}
	}

	for _, dir := range decoyDirs {
		if importsAny(t, filepath.Join(root, dir), "/staff") {
			t.Fatalf("%s imports staff", dir)
		}
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}

		dir = parent
	}
}

func importsAny(t *testing.T, dir string, part string) bool {
	t.Helper()

	set := token.NewFileSet()
	pkgs, err := parser.ParseDir(set, dir, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, imp := range file.Imports {
				if strings.Contains(strings.Trim(imp.Path.Value, `"`), part) {
					return true
				}
			}
		}
	}

	return false
}
