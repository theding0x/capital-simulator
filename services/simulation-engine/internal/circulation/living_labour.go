package circulation

import (
	"errors"

	"github.com/theding0x/capital-simulator/pkg/surplusrate"
)

// ErrSurplusNotFromLabour is returned when the surplus-value a C′ claims is not
// the value that living labour added in P less the variable capital v (#581,
// R-6d54cd, L-Mp2). ΔM ≙ s, and s originates in P: it is the excess of the
// value living labour creates over the value of labour-power. A C′ whose s
// does not follow from the labour performed, including any s at all from no
// labour, is refused.
var ErrSurplusNotFromLabour = errors.New("circulation: surplus-value must equal the value living labour added in P less v")

// SurplusFromLabour returns the surplus-value that minutes of living labour in
// P yield over the variable capital v: the new value that labour adds, in
// pence at the MELT (24 labour-minutes to the penny, rounded half-up), less v.
// Vol. I Ch. 9: the value newly created is v + s; Vol. II Ch. 1 §II places the
// creation of s in P. Spinning Mill 1871: £128 of new value is 307,200
// labour-minutes (5,120 hours); less v = £50 it leaves s = £78.
//
// Negative minutes, and labour that does not even reproduce v (s < 0), are
// ErrSurplusNotFromLabour.
func SurplusFromLabour(minutes int64, v Pence) (Pence, error) {
	if minutes < 0 {
		return 0, ErrSurplusNotFromLabour
	}
	newValue := Pence(surplusrate.RoundHalfUpDiv(minutes, labourMinutesPerPenny))
	if newValue < v {
		return 0, ErrSurplusNotFromLabour
	}
	return newValue - v, nil
}

// checkSurplusFromLabour refuses a surplus-value that minutes of living labour
// over v do not yield.
func checkSurplusFromLabour(minutes int64, v, surplus Pence) error {
	want, err := SurplusFromLabour(minutes, v)
	if err != nil {
		return err
	}
	if surplus != want {
		return ErrSurplusNotFromLabour
	}
	return nil
}
