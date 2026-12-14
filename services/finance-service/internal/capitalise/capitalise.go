// Package capitalise is the one definition of law L-M3, capitalisation:
// capital value = income x 10,000 / rate_bp, rounded half up (R-c27726).
package capitalise

import (
	"errors"
	"math"
)

// BasisPoints is the fixed-point scale: 10,000 bp = 100%.
const BasisPoints int64 = 10000

var (
	ErrNonPositiveRate = errors.New("capitalise: rate_bp must be positive")
	ErrNegativeIncome  = errors.New("capitalise: income must not be negative")
	ErrOverflow        = errors.New("capitalise: income x 10000 overflows int64")
)

// RoundHalfUp is (numer + denom/2) / denom. numer >= 0 and denom > 0 are the
// caller's guard; ties round up.
func RoundHalfUp(numer, denom int64) int64 { return (numer + denom/2) / denom }

// Capitalise returns RoundHalfUp(income*10000, rateBP) with the guards every
// caller needs: rate > 0, income >= 0, no int64 overflow.
func Capitalise(income, rateBP int64) (int64, error) {
	if rateBP <= 0 {
		return 0, ErrNonPositiveRate
	}
	if income < 0 {
		return 0, ErrNegativeIncome
	}
	if income > math.MaxInt64/BasisPoints {
		return 0, ErrOverflow
	}
	n := income * BasisPoints
	if n > math.MaxInt64-rateBP/2 {
		return 0, ErrOverflow
	}
	return RoundHalfUp(n, rateBP), nil
}
