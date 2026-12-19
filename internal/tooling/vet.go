package tooling

import "context"

// Vet runs go vet.
func Vet(ctx context.Context) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}
	return run(ctx, root, "go", "vet", "./...")
}
