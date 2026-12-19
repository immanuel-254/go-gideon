// Package app contains example implementation code for the blueprint.
package app

// Money is an example amount stored in cents.
type Money struct {
	cents int64
}

// NewMoney returns a Money value for cents.
func NewMoney(cents int64) Money {
	return Money{cents: cents}
}

// Add returns the sum of two Money values.
func (m Money) Add(other Money) Money {
	return Money{cents: m.cents + other.cents}
}

// Cents returns the amount in cents.
func (m Money) Cents() int64 {
	return m.cents
}
