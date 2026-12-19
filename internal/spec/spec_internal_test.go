package spec

import (
	"context"
	"errors"
	"testing"
)

func TestValidateSuite(t *testing.T) {
	newSubject := func(*testing.T) int { return 1 }
	run := func(context.Context, int) error { return nil }

	t.Run("valid", func(t *testing.T) {
		suite := Suite[int]{
			Name: "valid",
			New:  newSubject,
			Cases: []Case[int]{
				{Name: "one", Run: run},
			},
		}
		if err := ValidateSuite(suite); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("requires name constructor and case run", func(t *testing.T) {
		err := ValidateSuite(Suite[int]{})
		if err == nil {
			t.Fatal("expected validation error")
		}
	})

	t.Run("rejects duplicate case names", func(t *testing.T) {
		suite := Suite[int]{
			Name: "duplicates",
			New:  newSubject,
			Cases: []Case[int]{
				{Name: "same", Run: run},
				{Name: "same", Run: run},
			},
		}
		if err := ValidateSuite(suite); err == nil {
			t.Fatal("expected duplicate case name error")
		}
	})
}

func TestRunCase(t *testing.T) {
	t.Run("returns case error", func(t *testing.T) {
		want := errors.New("boom")
		err := runCase(t.Context(), 1, Case[int]{
			Name: "fails",
			Run: func(context.Context, int) error {
				return want
			},
		})
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	})

	t.Run("converts panic to error", func(t *testing.T) {
		err := runCase(t.Context(), 1, Case[int]{
			Name: "panics",
			Run: func(context.Context, int) error {
				panic("boom")
			},
		})
		if err == nil {
			t.Fatal("expected panic to become an error")
		}
	})

	t.Run("rejects nil run", func(t *testing.T) {
		if err := runCase(t.Context(), 1, Case[int]{Name: "nil"}); err == nil {
			t.Fatal("expected nil Run error")
		}
	})
}

func TestRunExecutesEachCaseOnce(t *testing.T) {
	constructed := 0
	runs := 0

	Run(t, Suite[int]{
		Name: "harness",
		New: func(*testing.T) int {
			constructed++
			return constructed
		},
		Cases: []Case[int]{
			{Name: "one", Run: func(context.Context, int) error { runs++; return nil }},
			{Name: "two", Run: func(context.Context, int) error { runs++; return nil }},
		},
	})

	if constructed != 2 {
		t.Fatalf("constructed %d subjects, want 2", constructed)
	}
	if runs != 2 {
		t.Fatalf("ran %d cases, want 2", runs)
	}
}
