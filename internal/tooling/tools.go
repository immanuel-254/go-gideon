package tooling

import (
	"context"
	"errors"
	"fmt"
)

type tool struct {
	name    string
	module  string
	version string
}

func pinnedTools() []tool {
	return []tool{
		{name: "gofumpt", module: "mvdan.cc/gofumpt", version: "v0.12.0"},
		{name: "goimports", module: "golang.org/x/tools/cmd/goimports", version: "v0.54.0"},
		{name: "golangci-lint", module: "github.com/golangci/golangci-lint/v2/cmd/golangci-lint", version: "v2.16.0"},
		{name: "staticcheck", module: "honnef.co/go/tools/cmd/staticcheck", version: "v0.8.2"},
		{name: "govulncheck", module: "golang.org/x/vuln/cmd/govulncheck", version: "v1.11.0"},
		{name: "gotestsum", module: "gotest.tools/gotestsum", version: "v1.13.0"},
		{name: "dlv", module: "github.com/go-delve/delve/cmd/dlv", version: "v1.28.0"},
		{name: "mockery", module: "github.com/vektra/mockery/v2", version: "v2.53.8"},
		{name: "gotests", module: "github.com/cweill/gotests/gotests", version: "v1.10.0"},
		{name: "gomodifytags", module: "github.com/fatih/gomodifytags", version: "v1.17.0"},
		{name: "impl", module: "github.com/josharian/impl", version: "v1.5.0"},
	}
}

// EnsureTools installs the pinned development tools.
func EnsureTools(ctx context.Context) error {
	var errs []error
	for _, t := range pinnedTools() {
		if _, err := runEnv(ctx, "", []string{"CGO_ENABLED=0"}, "go", "install", t.module+"@"+t.version); err != nil {
			errs = append(errs, fmt.Errorf("install %s: %w", t.name, err))
		}
	}
	return errors.Join(errs...)
}
