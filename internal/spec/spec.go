// Package spec provides a small executable specification harness.
package spec

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Case is one executable specification example.
type Case[S any] struct {
	Name string
	Run  func(context.Context, S) error
}

// Suite is a named set of cases run against a freshly built subject.
type Suite[S any] struct {
	Name  string
	New   func(*testing.T) S
	Cases []Case[S]
}

// Run validates and executes a suite against the real implementation subject.
func Run[S any](t *testing.T, suite Suite[S]) {
	t.Helper()

	if err := ValidateSuite(suite); err != nil {
		t.Fatal(err)
	}

	for _, c := range suite.Cases {
		c := c
		t.Run(c.Name, func(t *testing.T) {
			t.Helper()
			if err := runCase(t.Context(), suite.New(t), c); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// ValidateSuite checks harness structure before any case runs.
func ValidateSuite[S any](suite Suite[S]) error {
	var errs []error

	if strings.TrimSpace(suite.Name) == "" {
		errs = append(errs, errors.New("suite name is required"))
	}
	if suite.New == nil {
		errs = append(errs, errors.New("suite New constructor is required"))
	}

	seen := make(map[string]struct{}, len(suite.Cases))
	for _, c := range suite.Cases {
		if strings.TrimSpace(c.Name) == "" {
			errs = append(errs, errors.New("case name is required"))
		}
		if c.Run == nil {
			errs = append(errs, fmt.Errorf("case %q has nil Run", c.Name))
		}
		if _, ok := seen[c.Name]; ok {
			errs = append(errs, fmt.Errorf("duplicate case name %q", c.Name))
		}
		seen[c.Name] = struct{}{}
	}

	return errors.Join(errs...)
}

func runCase[S any](ctx context.Context, subject S, c Case[S]) (err error) {
	if c.Run == nil {
		return errors.New("case Run is nil")
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("case %q panicked: %v", c.Name, recovered)
		}
	}()

	return c.Run(ctx, subject)
}
