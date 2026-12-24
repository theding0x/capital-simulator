package observatory

import (
	"math"
	"math/bits"
	"sort"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// defaultSurplusRateBP is the rate of surplus-value of a trade for which Capital
// gives no adult working day: the ten-hour day, five hours of it necessary.
const defaultSurplusRateBP = 10000

// trade names a seeded capital and gives its own rate of surplus-value. turnovers
// is the number of turnovers a year of its circulating capital, where the seeded
// number would not suit that part; 0 keeps the seeded one.
type trade struct {
	name          string
	department    Department
	surplusRateBP int64
	turnovers     int64
	days          TurnoverDays
}

// TurnoverDays divides one turnover, 360 ÷ n days, into its phases (Vol. II Ch. 5,
// 12–14). The first three are time of production, but value is created only while
// labour is at work. Sell fixes the merchant's capital and the bills due (credit.go);
// the other four are an illustration and enter no calculation. All are assumptions, two
// of them bounded by the text: a locomotive takes three months to build (Ch. 12),
// and tanning one and a half to two months by the newer method (Ch. 13).
type TurnoverDays struct {
	Work   int64 `json:"work"`   // the working period
	Nature int64 `json:"nature"` // natural processes: tanning, fermenting, drying
	Stock  int64 `json:"stock"`  // materials held ready for production
	Sell   int64 `json:"sell"`   // C′—M′, until payment
	Buy    int64 `json:"buy"`    // M—C
}

// trades holds the seeded capitals. Their rates of surplus-value differ because
// the working day differs. Marx's general rate (Vol. III Ch. 10) is a tendency,
// "assumed by us for the sake of theoretical simplification"; in reality it is a
// premise of capitalist production, though "obstructed by practical frictions
// causing more or less considerable local differences". The average here is a
// result, never an input. Except for the mill, the rate is
// (day − 5 hours) ÷ 5 hours.
//
// Five low or high seeded turnover numbers are replaced. Gas is consumed as it is
// made, and coal sold continuously; a locomotive takes three months to build (Vol. II
// Ch. 12) and must then be sold; tanning alone takes one and a half to two months
// (Ch. 13); the steelworks turns over as often as the textile mill.
var trades = map[circulation.IndustrialCapitalID]trade{
	"5eed000000000000000401": {"Spinning mill", DepartmentI, 15385, 0, TurnoverDays{7, 0, 10, 45, 10}}, // £80 ÷ £52 (Vol. I Ch. 9)
	"5eed000000000000009001": {"Tannery", DepartmentI, defaultSurplusRateBP, 5, TurnoverDays{10, 45, 3, 9, 5}},
	"5eed000000000000009011": {"Steelworks", DepartmentI, 14000, 4, TurnoverDays{20, 0, 10, 50, 10}}, // 12-hour shifts (Ch. 10)
	"5eed000000000000009021": {"Textile mill", DepartmentI, defaultSurplusRateBP, 0, TurnoverDays{12, 0, 8, 60, 10}},
	"5eed000000000000009101": {"Bakery", DepartmentII, 14000, 0, TurnoverDays{1, 0, 20, 1, 8}},           // 12 hours net of rest (Ch. 10)
	"5eed000000000000009111": {"Lucifer matches", DepartmentII, 17000, 0, TurnoverDays{5, 5, 5, 35, 10}}, // 12 to 15 hours, 13.5 taken (Ch. 10)
	"5eed000000000000009121": {"Pottery", DepartmentII, defaultSurplusRateBP, 0, TurnoverDays{15, 15, 5, 45, 10}},
	"5eed000000000000009131": {"Brickfield", DepartmentI, defaultSurplusRateBP, 0, TurnoverDays{10, 40, 5, 55, 10}},
	"5eed000000000000009141": {"Calico print and dye", DepartmentII, 11000, 0, TurnoverDays{15, 10, 5, 50, 10}}, // 10½ hours (Ch. 10)
	"5eed000000000000009151": {"Brewery", DepartmentII, defaultSurplusRateBP, 0, TurnoverDays{10, 60, 30, 10, 10}},
	"5eed000000000000009161": {"Colliery", DepartmentI, 6000, 8, TurnoverDays{5, 0, 5, 30, 5}}, // 8-hour shifts (Ch. 15)
	"5eed000000000000009171": {"Gas-works", DepartmentI, defaultSurplusRateBP, 6, TurnoverDays{1, 0, 9, 45, 5}},
	"5eed000000000000009181": {"Locomotive works", DepartmentI, defaultSurplusRateBP, 2, TurnoverDays{90, 0, 15, 60, 15}},
	farmID:                   {"Farming", DepartmentI, defaultSurplusRateBP, 1, TurnoverDays{90, 180, 30, 45, 15}}, // one harvest a year (Vol. II Ch. 13)
}

// Department is one of the two great departments of social production: I makes means
// of production, II means of consumption (Vol. II Ch. 20 §2). Every trade is counted
// wholly in one, though some goods serve both ends: grain is sold to the brewery and
// the bakery, and cloth to the calico printer, so farming and the textile mill are in I.
type Department string

const (
	DepartmentI  Department = "I"
	DepartmentII Department = "II"
)

// index is the place of the department in a pair of figures.
func (d Department) index() int {
	if d == DepartmentII {
		return 1
	}
	return 0
}

// Capital is one capital of the Atlas economy: the seeded orbit, with its
// cost-price divided into constant and variable capital.
type Capital struct {
	circulation.FieldCapital
	Name             string // the trade
	Department       Department
	OpeningPence     int64 // the capital advanced as seeded
	ConstantPence    int64 // c: a year's materials and the wear of the plant
	VariablePence    int64 // v
	OwnSurplusRateBP int64 // s′ᵢ as seeded; fixes its ratio to the other capitals
	SurplusRateBP    int64 // s′ᵢ now: what a worker adds beyond the wage paid, over that wage
	TurnoversPerYear int64 // of its circulating capital
	Days             TurnoverDays
	CirculatingPence int64 // the materials used in a year: c less wear
	// ModernVariablePence is the v it would need if all its plant were of the latest
	// kind. v moves towards it as plant is renewed.
	ModernVariablePence int64
	HoardPence          int64 // latent money-capital, not yet advanced
	plant               []batch
	awaiting            int64 // set aside for plant scrapped in a crisis or not to be had, to be spent next year
	shortfall           int64 // what replacing that plant needs beyond this, from the hoard
	ProfitPence         int64 // what it receives of the total surplus-value: at full mobility, the average profit
	RentPence           int64 // what its product pays to the landowner beyond that; farming alone pays rent
	AverageProfitPence  int64 // the average profit on its advance, whatever it receives
	// FromOthersPence is the new capital it receives this year less the profit it
	// accumulates itself; negative where profit leaves the trade (market.go).
	FromOthersPence int64
}

// PricePence is the price of the year's product: cost-price, profit and rent.
func (k Capital) PricePence() int64 { return int64(k.CostPricePence) + k.ProfitPence + k.RentPence }

// GrowthPPM is the capital now over the capital as seeded, in millionths.
func (k Capital) GrowthPPM() int64 { return mulDiv(int64(k.TotalPence), ppm, k.OpeningPence) }

// newCapitals divides each seeded capital by its own rate of surplus-value:
// v = s ÷ s′ᵢ and c = cost-price − v, and lays out its plant.
func newCapitals(seed []circulation.FieldCapital, cal calibration) []Capital {
	out := make([]Capital, len(seed))
	for i, fc := range seed {
		t, ok := trades[fc.ID]
		if !ok {
			t = trade{name: string(fc.ID), department: DepartmentI, surplusRateBP: defaultSurplusRateBP}
		}
		if t.turnovers == 0 {
			t.turnovers = max(fc.TurnoverNumber, 1)
		}
		cost := int64(fc.CostPricePence)
		v := min(mulDiv(int64(fc.SurplusPence), 10000, t.surplusRateBP), cost)
		out[i] = Capital{
			FieldCapital:     fc,
			Name:             t.name,
			Department:       t.department,
			OpeningPence:     int64(fc.TotalPence),
			ConstantPence:    cost - v,
			VariablePence:    v,
			OwnSurplusRateBP: t.surplusRateBP,
			TurnoversPerYear: t.turnovers,
			Days:             t.days,
		}
		out[i].openPlant(cal)
	}
	return out
}

// mulDiv returns a×b÷den rounded half up, with a 128-bit product. It returns 0
// for a non-positive operand and saturates at the largest int64.
func mulDiv(a, b, den int64) int64 {
	if a <= 0 || b <= 0 || den <= 0 {
		return 0
	}
	hi, lo := bits.Mul64(uint64(a), uint64(b))
	lo, carry := bits.Add64(lo, uint64(den)/2, 0)
	hi += carry
	if hi >= uint64(den) {
		return math.MaxInt64
	}
	q, _ := bits.Div64(hi, lo, uint64(den))
	if q > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(q)
}

// signedMulDiv is mulDiv for an a that may be negative.
func signedMulDiv(a, b, den int64) int64 {
	if a < 0 {
		return -mulDiv(-a, b, den)
	}
	return mulDiv(a, b, den)
}

// shareOut divides total in proportion to the weights so that the parts sum to
// it exactly: every part is rounded down, and the pence left over go one each to
// the largest remainders. Weights summing to nothing receive nothing.
func shareOut(total int64, weights []int64) []int64 {
	parts := make([]int64, len(weights))
	var sum int64
	for _, w := range weights {
		sum += w
	}
	if total <= 0 || sum <= 0 {
		return parts
	}
	remainders := make([]uint64, len(weights))
	order := make([]int, len(weights))
	left := total
	for i, w := range weights {
		order[i] = i
		// w ≤ sum, so the quotient never exceeds total and Div64 cannot panic.
		hi, lo := bits.Mul64(uint64(total), uint64(w))
		q, r := bits.Div64(hi, lo, uint64(sum))
		parts[i], remainders[i] = int64(q), r
		left -= int64(q)
	}
	sort.SliceStable(order, func(a, b int) bool { return remainders[order[a]] > remainders[order[b]] })
	for i := int64(0); i < left; i++ {
		parts[order[i]]++
	}
	return parts
}
