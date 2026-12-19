package tooling

import "context"

// Test runs the test suite through gotestsum.
func Test(ctx context.Context) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}
	return run(ctx, root, "gotestsum", "--format", "pkgname", "--", "./...")
}
