package tooling

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found in current directory or any parent")
		}
		dir = parent
	}
}

func checkNoBuildFiles(context.Context) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}

	var found []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}

		base := strings.ToLower(d.Name())
		switch base {
		case "makefile", "taskfile.yml", "taskfile.yaml", "justfile":
			found = append(found, mustRel(root, path))
		default:
			if strings.HasSuffix(base, ".mk") {
				found = append(found, mustRel(root, path))
			}
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	if len(found) > 0 {
		return strings.Join(found, "\n"), fmt.Errorf("unsupported build/task files found: %s", strings.Join(found, ", "))
	}

	return "no unsupported build/task files", nil
}

func checkAutomationGoOnly(context.Context) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(filepath.Join(root, "cmd", "dev", "main.go")); err != nil {
		return "", fmt.Errorf("cmd/dev/main.go is required: %w", err)
	}

	var found []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules":
				return filepath.SkipDir
			case "scripts":
				found = append(found, mustRel(root, path))
				return filepath.SkipDir
			}
			return nil
		}

		if strings.EqualFold(filepath.Ext(d.Name()), ".sh") {
			found = append(found, mustRel(root, path))
		}
		return nil
	})
	if err != nil {
		return "", err
	}

	if len(found) > 0 {
		return strings.Join(found, "\n"), fmt.Errorf("shell script automation found: %s", strings.Join(found, ", "))
	}

	return "automation is Go-only through cmd/dev", nil
}

func mustRel(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}
