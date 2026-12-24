package agent

import (
	"errors"
	"math"

	"github.com/theding0x/capital-simulator/pkg/money"
)

// A capitalist's money is held once, on the Capitalist record, in
// labour-minutes (the money the capitalist spends at M—L and M—MP). The Ch. 4
// Agent of the same ID shows it in decimal pence, the circulation form, and
// holds no second copy (#596, R-35b3bc).

// minutesPerDecimalPenny: £1 = 2,400 labour-minutes, so one decimal penny is 24.
const minutesPerDecimalPenny = money.LabourMinutesPerPound / 100

// ErrMoneyTooLarge is returned when a sum of money leaves int64 once reckoned
// in labour-minutes.
var ErrMoneyTooLarge = errors.New("agent: money sum is too large")

// MoneyCapitalOf expresses a decimal-pence sum as money-capital in
// labour-minutes.
func MoneyCapitalOf(p Pence) (LabourMinutes, error) {
	if int64(p) > math.MaxInt64/int64(minutesPerDecimalPenny) || int64(p) < math.MinInt64/int64(minutesPerDecimalPenny) {
		return 0, ErrMoneyTooLarge
	}
	return LabourMinutes(int64(p) * int64(minutesPerDecimalPenny)), nil
}

// PenceHeld is the whole decimal pence in the capitalist's money-capital. A
// remainder smaller than a penny stays on the record and cannot be advanced in
// a pence circuit.
func (c Capitalist) PenceHeld() Pence {
	return Pence(int64(c.MoneyCapital) / int64(minutesPerDecimalPenny))
}

// MoveMoney adds a signed decimal-pence sum to the capitalist's money-capital:
// the surplus of an M—C—M′. It never leaves the capital negative.
func (c Capitalist) MoveMoney(p Pence) (Capitalist, error) {
	d, err := MoneyCapitalOf(p)
	if err != nil {
		return c, err
	}
	if d > 0 && c.MoneyCapital > math.MaxInt64-d {
		return c, ErrMoneyTooLarge
	}
	if c.MoneyCapital+d < 0 {
		return c, ErrInsufficientFunds
	}
	c.MoneyCapital += d
	return c, nil
}
