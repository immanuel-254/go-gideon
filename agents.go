// Package blueprint contains the executable source of truth for project rules.
package blueprint

import "github.com/immanuel-254/go-gideon/internal/rule"

// Rules is the executable source of truth for humans and AI agents.
func Rules() []rule.Rule {
	return []rule.Rule{
		{
			ID:          "no-build-files",
			Description: "Repository must not contain Makefile, Taskfile, Justfile, or *.mk automation.",
			Severity:    rule.SeverityError,
			Check:       "fs:no_build_files",
		},
		{
			ID:          "go-only-automation",
			Description: "Development automation must be Go code exposed through cmd/dev.",
			Severity:    rule.SeverityError,
			Check:       "automation:go_only",
		},
		{
			ID:          "spec-harness-tested",
			Description: "The executable spec harness must have its own unit tests.",
			Severity:    rule.SeverityError,
			Check:       "spec:harness_tested",
		},
		{
			ID:          "spec-isolation",
			Description: "Implementation code must not import the spec harness.",
			Severity:    rule.SeverityError,
			Check:       "spec:isolation",
		},
		{
			ID:          "format-clean",
			Description: "Go code must be clean under gofumpt and goimports.",
			Severity:    rule.SeverityError,
			Check:       "fmt:check",
		},
		{
			ID:          "lint-clean",
			Description: "golangci-lint must pass.",
			Severity:    rule.SeverityError,
			Check:       "lint:run",
		},
		{
			ID:          "vet-clean",
			Description: "go vet must pass.",
			Severity:    rule.SeverityError,
			Check:       "vet:run",
		},
		{
			ID:          "tests-pass",
			Description: "The test suite must pass.",
			Severity:    rule.SeverityError,
			Check:       "test:run",
		},
		{
			ID:          "vuln-clean",
			Description: "govulncheck must pass.",
			Severity:    rule.SeverityError,
			Check:       "vuln:run",
		},
	}
}
