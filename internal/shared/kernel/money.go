package kernel

import "errors"

var (
	ErrInvalidMoney     = errors.New("kernel: invalid money")
	ErrCurrencyMismatch = errors.New("kernel: currency mismatch")
)

// Money is an immutable value object in minor units (e.g. cents / paise).
type Money struct {
	amount   int64
	currency string
}

func NewMoney(amount int64, currency string) (Money, error) {
	if amount < 0 || len(currency) != 3 {
		return Money{}, ErrInvalidMoney
	}
	return Money{amount: amount, currency: currency}, nil
}

func (m Money) Amount() int64    { return m.amount }
func (m Money) Currency() string { return m.currency }

func (m Money) Add(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{amount: m.amount + o.amount, currency: m.currency}, nil
}

func (m Money) Multiply(qty int) Money {
	return Money{amount: m.amount * int64(qty), currency: m.currency}
}
