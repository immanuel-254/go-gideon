package tooling

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// InitModule renames the blueprint module for a new project.
func InitModule(ctx context.Context, newPath string) (string, error) {
	newPath = strings.TrimSpace(newPath)
	if newPath == "" {
		return "", fmt.Errorf("new module path is required")
	}

	root, err := repoRoot()
	if err != nil {
		return "", err
	}

	oldPath, err := run(ctx, root, "go", "list", "-m")
	if err != nil {
		return "", err
	}
	oldPath = strings.TrimSpace(oldPath)
	if oldPath == newPath {
		return "module path already " + newPath, nil
	}

	if _, err := run(ctx, root, "go", "mod", "edit", "-module", newPath); err != nil {
		return "", err
	}

	if err := replaceModulePath(root, oldPath, newPath); err != nil {
		return "", err
	}

	if _, err := run(ctx, root, "go", "mod", "tidy"); err != nil {
		return "", err
	}

	return fmt.Sprintf("module renamed from %s to %s", oldPath, newPath), nil
}

func replaceModulePath(root, oldPath, newPath string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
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
		if filepath.Ext(d.Name()) != ".go" {
			return nil
		}

		content, err := os.ReadFile(path) // #nosec G122 G304 -- path comes from repo-root WalkDir.
		if err != nil {
			return err
		}
		updated := strings.ReplaceAll(string(content), oldPath, newPath)
		if updated == string(content) {
			return nil
		}

		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		return os.WriteFile(path, []byte(updated), info.Mode()) // #nosec G122 G703 -- repo-root WalkDir skips .git, vendor, and node_modules.
	})
}
