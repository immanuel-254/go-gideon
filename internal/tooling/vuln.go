package tooling

import "context"

// Vuln runs govulncheck.
func Vuln(ctx context.Context) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}
	return run(ctx, root, "govulncheck", "./...")
}
