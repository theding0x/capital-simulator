package market

import (
	"errors"

	"github.com/theding0x/capital-simulator/pkg/money"
)

// MoneyRequired implements the quantity-of-money formula from Capital Vol. I,
// Ch. 3 §2.b:
//
//	M = ΣP / V
//
// where ΣP is the sum of the prices of commodities to be circulated in a
// given period and V is the average number of times each money-unit changes
// hands (its velocity). The result is the total quantity of money required
// for that period's circulation, in canonical pence (240 to the pound).
//
// The quotient is rounded up: the coin required to carry ΣP in V moves is at
// least ΣP / V, so a fractional remainder demands one further penny rather
// than being truncated away (R-9a2754). Marx's fixture: four commodities at
// £2 each, ΣP = £8, the £2 "make four moves" (§2.b).
//
// "Other things remaining the same, the quantity of money functioning as the
// circulating medium varies directly with the amount of commodities circulating
// at given prices, and inversely with the velocity of circulation of the same
// pieces of coin." (Ch. 3 §2.b)
func MoneyRequired(sumOfPrices money.Pence, velocity int64) (money.Pence, error) {
	if sumOfPrices < 0 {
		return 0, errors.New("market: sum_of_prices must be non-negative")
	}
	if velocity <= 0 {
		return 0, errors.New("market: velocity must be positive")
	}
	v := money.Pence(velocity)
	q := sumOfPrices / v
	if sumOfPrices%v != 0 {
		q++
	}
	return q, nil
}
