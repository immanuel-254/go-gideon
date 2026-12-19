package tooling

import (
	"context"
	"fmt"
	"strings"
)

// Fmt formats Go code when apply is true, otherwise it only reports drift.
func Fmt(ctx context.Context, apply bool) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}

	if apply {
		if _, err := run(ctx, root, "gofumpt", "-w", "."); err != nil {
			return "", err
		}
		if _, err := run(ctx, root, "goimports", "-w", "."); err != nil {
			return "", err
		}
		return "formatted Go files", nil
	}

	gofumptOut, err := run(ctx, root, "gofumpt", "-l", ".")
	if err != nil {
		return gofumptOut, err
	}
	goimportsOut, err := run(ctx, root, "goimports", "-l", ".")
	if err != nil {
		return goimportsOut, err
	}

	files := strings.TrimSpace(strings.Join([]string{gofumptOut, goimportsOut}, "\n"))
	if files != "" {
		return files, fmt.Errorf("unformatted files:\n%s", files)
	}

	return "format clean", nil
}

func checkFmt(ctx context.Context) (string, error) {
	return Fmt(ctx, false)
}
