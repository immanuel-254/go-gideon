package tooling

import "context"

// Lint runs golangci-lint.
func Lint(ctx context.Context) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}
	return run(ctx, root, "golangci-lint", "run")
}
