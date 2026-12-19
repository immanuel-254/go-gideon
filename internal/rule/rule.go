// Package rule defines executable development and agent rules.
package rule

import (
	"context"
	"errors"
	"fmt"
)

// Severity describes how strongly a rule should be treated.
type Severity string

const (
	// SeverityError marks a rule as blocking.
	SeverityError Severity = "error"
	// SeverityWarn marks a rule as advisory.
	SeverityWarn Severity = "warn"
)

// CheckID identifies a registered tooling check.
type CheckID string

// Rule is a development or agent rule that can be verified by tooling.
type Rule struct {
	ID          string
	Description string
	Severity    Severity
	Check       CheckID
}

// Status is the outcome of running one rule.
type Status string

const (
	// StatusPass means a rule check passed.
	StatusPass Status = "pass"
	// StatusFail means a rule check failed.
	StatusFail Status = "fail"
)

// Result is the output of running one rule.
type Result struct {
	Rule   Rule
	Status Status
	Output string
	Err    error
}

// Check verifies one rule and returns explanatory output.
type Check func(context.Context) (string, error)

// Registry maps check IDs to Go implementations.
type Registry map[CheckID]Check

// Validate ensures rules are well formed and use known checks.
func (r Registry) Validate(rules []Rule) error {
	if len(rules) == 0 {
		return errors.New("no rules defined")
	}

	var errs []error
	seen := make(map[string]struct{}, len(rules))

	for _, rl := range rules {
		if rl.ID == "" {
			errs = append(errs, errors.New("rule with empty ID"))
		}
		if rl.Description == "" {
			errs = append(errs, fmt.Errorf("rule %q has empty description", rl.ID))
		}
		if rl.Check == "" {
			errs = append(errs, fmt.Errorf("rule %q has empty check", rl.ID))
		}

		if _, ok := seen[rl.ID]; ok {
			errs = append(errs, fmt.Errorf("duplicate rule ID %q", rl.ID))
		}
		seen[rl.ID] = struct{}{}

		if _, ok := r[rl.Check]; !ok {
			errs = append(errs, fmt.Errorf("rule %q uses unknown check %q", rl.ID, rl.Check))
		}
	}

	return errors.Join(errs...)
}

// Run executes all rules through the registry.
func (r Registry) Run(ctx context.Context, rules []Rule) []Result {
	results := make([]Result, 0, len(rules))

	for _, rl := range rules {
		check, ok := r[rl.Check]
		if !ok {
			results = append(results, Result{
				Rule:   rl,
				Status: StatusFail,
				Err:    fmt.Errorf("unknown check %q", rl.Check),
			})
			continue
		}

		output, err := check(ctx)
		result := Result{
			Rule:   rl,
			Status: StatusPass,
			Output: output,
			Err:    err,
		}
		if err != nil {
			result.Status = StatusFail
		}

		results = append(results, result)
	}

	return results
}
