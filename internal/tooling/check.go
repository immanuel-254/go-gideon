// Package tooling implements the Go-only development checks for this blueprint.
package tooling

import (
	"context"
	"errors"
	"fmt"

	"github.com/immanuel-254/go-gideon/internal/rule"
)

// Check validates and runs all rules, printing a human-readable report.
func Check(ctx context.Context, rules []rule.Rule) error {
	registry := DefaultRegistry()
	if err := registry.Validate(rules); err != nil {
		return err
	}

	results := registry.Run(ctx, rules)
	var errs []error

	for _, result := range results {
		if result.Status == rule.StatusPass {
			fmt.Printf("PASS %-24s %s\n", result.Rule.ID, result.Rule.Description)
			continue
		}

		fmt.Printf("FAIL %-24s %s\n", result.Rule.ID, result.Rule.Description)
		if result.Output != "" {
			fmt.Println(result.Output)
		}
		if result.Err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", result.Rule.ID, result.Err))
		}
	}

	return errors.Join(errs...)
}
