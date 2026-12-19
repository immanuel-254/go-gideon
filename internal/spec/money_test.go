package spec_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/immanuel-254/go-gideon/internal/app"
	"github.com/immanuel-254/go-gideon/internal/spec"
)

func TestMoney(t *testing.T) {
	spec.Run(t, spec.Suite[app.Money]{
		Name: "money",
		New: func(*testing.T) app.Money {
			return app.NewMoney(100)
		},
		Cases: []spec.Case[app.Money]{
			{
				Name: "add",
				Run: func(_ context.Context, money app.Money) error {
					got := money.Add(app.NewMoney(50))
					if got.Cents() != 150 {
						return fmt.Errorf("got %d cents, want 150", got.Cents())
					}
					return nil
				},
			},
		},
	})
}
