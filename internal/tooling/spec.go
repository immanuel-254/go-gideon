package tooling

import (
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func checkSpecHarnessTested(context.Context) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}

	specDir := filepath.Join(root, "internal", "spec")
	if _, err := os.Stat(filepath.Join(specDir, "spec.go")); err != nil {
		return "", fmt.Errorf("internal/spec/spec.go is required: %w", err)
	}

	entries, err := os.ReadDir(specDir)
	if err != nil {
		return "", err
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, "_test.go") {
			continue
		}

		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(specDir, name), nil, parser.PackageClauseOnly)
		if err != nil {
			return "", err
		}
		if file.Name.Name == "spec" {
			return "spec harness has internal unit tests", nil
		}
	}

	return "", fmt.Errorf("internal/spec must contain an internal harness test in package spec")
}

func checkSpecIsolation(ctx context.Context) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}

	module, err := run(ctx, root, "go", "list", "-m")
	if err != nil {
		return "", err
	}
	specImport := strings.TrimSpace(module) + "/internal/spec"
	specDir := filepath.Join(root, "internal", "spec")

	var offenders []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules":
				return filepath.SkipDir
			}
			if path == specDir {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(d.Name()) != ".go" {
			return nil
		}

		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range file.Imports {
			importPath, err := strconv.Unquote(imported.Path.Value)
			if err != nil {
				return err
			}
			if importPath == specImport || strings.HasSuffix(importPath, "/internal/spec") {
				offenders = append(offenders, mustRel(root, path))
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	if len(offenders) > 0 {
		return strings.Join(offenders, "\n"), fmt.Errorf("implementation must not import the spec harness: %s", strings.Join(offenders, ", "))
	}

	return "implementation does not import the spec harness", nil
}
