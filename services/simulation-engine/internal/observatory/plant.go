package observatory

import (
	"math/bits"
	"slices"
)

const (
	// priceUnit is the opening price of plant; later prices are parts of it.
	priceUnit = 1_000_000_000
	// ratioUnit measures c/v finely enough for the price of plant.
	ratioUnit = 1_000_000
)

// calibration holds the assumed figures of the turnover of fixed capital. None is
// from Capital, except that a life of ten years follows Marx's decennial cycle.
type calibration struct {
	plantLife   int64   // years of use
	openingAges []int64 // the opening plant is spread evenly over these ages
	investedBP  int64   // the part of accumulation invested at once; the rest is hoarded
	release     int64   // hoard released, as a multiple of the share of plant worn out
	hiringBP    int64   // labour modern plant employs per pound, relative to the plant before it
}

// defaultCalibration opens in 1871 with plant bought in the five years around the
// crisis of 1866 (Vol. I Ch. 25 §5). That it was bought at about the same time is
// the model's assumption: Marx says that the periods in which capital is invested
// "differ greatly and far from coincide in time" (Vol. II Ch. 9).
func defaultCalibration() calibration {
	return calibration{
		plantLife:   10,
		openingAges: []int64{3, 4, 5, 6, 7},
		investedBP:  4000,
		release:     3,
		hiringBP:    newHiringBP,
	}
}

// batch is plant bought in one year. Its value includes the part already recovered
// in the wear fund, which stays advanced until the plant is replaced (Vol. II Ch. 8).
type batch struct {
	pence int64
	age   int64 // years of use completed
	price int64 // the price of plant at which it was bought, or last revalued
}

func plantPence(plant []batch) int64 {
	var sum int64
	for _, b := range plant {
		sum += b.pence
	}
	return sum
}

// atOpeningPrices is what the plant would have cost at the opening.
func atOpeningPrices(plant []batch) int64 {
	var sum int64
	for _, b := range plant {
		sum += mulDiv(b.pence, priceUnit, b.price)
	}
	return sum
}

// addPlant buys plant, merging it with any bought in the same year.
func addPlant(plant []batch, pence, price int64) []batch {
	if pence <= 0 {
		return plant
	}
	if i := slices.IndexFunc(plant, func(b batch) bool { return b.age == 0 }); i >= 0 {
		plant[i].pence += pence
		return plant
	}
	return append(plant, batch{pence: pence, price: price})
}

// openPlant divides the seeded capital into fixed and circulating parts. With n
// turnovers of the circulating part a year, K = F + (cc + v) ÷ n, where cc is c less
// the year's wear, F ÷ life. K, c and v keep their seeded sums.
func (k *Capital) openPlant(cal calibration) {
	n, total, cost := k.TurnoversPerYear, int64(k.TotalPence), k.ConstantPence+k.VariablePence
	// Wear cannot exceed c; a capital too small to turn over its cost-price has no plant.
	fixed := min(mulDiv(max(n*total-cost, 0), cal.plantLife, n*cal.plantLife-1), k.ConstantPence*cal.plantLife)
	for range 3 { // settle the penny between the plant and its wear
		k.CirculatingPence = k.ConstantPence - mulDiv(fixed, 1, cal.plantLife)
		if rest := total - k.CirculatingAdvance(); rest > 0 && fixed > 0 {
			fixed = min(rest, k.ConstantPence*cal.plantLife)
		}
	}
	ones := make([]int64, len(cal.openingAges))
	for i := range ones {
		ones[i] = 1
	}
	for i, part := range shareOut(fixed, ones) {
		if part > 0 {
			k.plant = append(k.plant, batch{pence: part, age: cal.openingAges[i], price: priceUnit})
		}
	}
	k.ModernVariablePence = k.VariablePence
	k.settle(cal)
}

// CirculatingAdvance is the money needed to keep a year's outlay on materials and
// wages in motion: the more turnovers, the less (Vol. II Ch. 15–16).
func (k Capital) CirculatingAdvance() int64 {
	return mulDiv(k.CirculatingPence+k.VariablePence, 1, k.TurnoversPerYear)
}

// FixedPence is the plant with its wear fund, and what waits to replace scrapped plant.
func (k Capital) FixedPence() int64 { return plantPence(k.plant) + k.awaiting }

// AnnualSurplusRateBP is S′ = s′ × n: the surplus-value of a year over the variable
// capital advanced, which is turned over n times (Vol. II Ch. 16).
func (k Capital) AnnualSurplusRateBP() int64 { return k.SurplusRateBP * k.TurnoversPerYear }

// plantPrice is the price of plant when c/v* has risen from its opening to its present
// level: the opening price × (opening ÷ present)^¼. Greater productivity cheapens
// the elements of constant capital (Vol. III Ch. 14 §3). It never rises.
func plantPrice(before, opening, present int64) int64 {
	if opening <= 0 || present <= opening {
		return before
	}
	root := isqrt(uint64(mulDiv(opening, priceUnit*priceUnit, present))) // (ratio)^½ × priceUnit
	return min(before, int64(isqrt(root*priceUnit)))
}

// isqrt is the integer square root, rounded down.
func isqrt(x uint64) uint64 {
	if x == 0 {
		return 0
	}
	r := uint64(1) << ((bits.Len64(x) + 1) / 2) // at or above the root
	for {
		next := (r + x/r) / 2
		if next >= r {
			return r
		}
		r = next
	}
}
