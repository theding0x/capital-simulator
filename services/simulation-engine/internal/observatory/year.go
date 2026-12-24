package observatory

import "github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"

// flows are the sums moved in one year, for one capital or for all of them. The
// advance and the hoard together grow by the accumulated profit less what is
// destroyed and written off, exactly.
type flows struct {
	Renewed   int64 // spent on replacing plant
	Invested  int64 // new capital set to work
	Hoarded   int64 // added to the hoard, less what was drawn from it; may be negative
	Destroyed int64 // value of plant lost in a crisis or a crash
	means     int64 // means of production bought beyond the materials used up in the year
	wages     int64 // added to the wages advanced; may be negative

	// The two parts of Hoarded that are neither profit put aside nor money invested,
	// known for all capitals together (market.go).
	WrittenOff int64 // unsold goods written off against the hoards
	Freed      int64 // set free by works closed in a crash
}

func (f *flows) add(g flows) {
	f.Renewed += g.Renewed
	f.Invested += g.Invested
	f.Hoarded += g.Hoarded
	f.Destroyed += g.Destroyed
	f.means += g.means
	f.wages += g.wages
	f.WrittenOff += g.WrittenOff
	f.Freed += g.Freed
}

// year moves the capital on by a year in which it accumulates the sum given. Part
// is invested at once at the present composition: capital "continues growing for a
// time on its given technical basis" (Vol. I Ch. 25 §3). The rest is hoarded, as
// latent money-capital (Vol. II Ch. 2), until plant wears out. The renewed part of
// the capital then takes on the modern composition, so that "the old capital
// periodically reproduced with change of composition, repels more and more of the
// labourers" (Ch. 25 §2).
//
// supplied is the part, in millionths, of the plant and new materials wanted that is to be
// had. Plant that cannot be replaced runs on without transferring value, and money that
// cannot be invested returns to the hoard.
func (k Capital) year(cal calibration, accumulated, price, supplied int64) (Capital, flows) {
	total, fixed, opened := int64(k.TotalPence), k.FixedPence(), k.HoardPence
	circulating := k.CirculatingAdvance()
	invested := mulDiv(accumulated, cal.investedBP, 10000)
	k.HoardPence += accumulated - invested

	// Plant scrapped in last year's crisis is replaced, as far as the hoard reaches, and
	// so is what could not be bought last year.
	topUp := min(k.HoardPence, k.shortfall)
	k.HoardPence -= topUp
	renewed := k.awaiting + topUp
	k.awaiting, k.shortfall = 0, 0

	old := k.plant
	k.plant = make([]batch, 0, len(old)+1)
	var worn int64
	for _, b := range old {
		if b.age++; b.age < cal.plantLife {
			k.plant = append(k.plant, b)
			continue
		}
		cost := min(mulDiv(b.pence, price, b.price), b.pence)
		worn += cost
		invested += b.pence - cost // the wear fund buys the same plant for less
	}
	renewed += worn
	k.awaiting = renewed - mulDiv(renewed, supplied, ppm)
	renewed -= k.awaiting
	k.plant = addPlant(k.plant, renewed, price)

	released := min(mulDiv(k.HoardPence, worn*cal.release, fixed), k.HoardPence)
	k.HoardPence -= released
	invested += released
	advance := k.CirculatingAdvance()
	k.VariablePence -= mulDiv(max(k.VariablePence-k.ModernVariablePence, 0), min(renewed, fixed), fixed)
	invested += advance - k.CirculatingAdvance() // the wages of those dismissed
	unspent := invested - mulDiv(invested, supplied, ppm)
	invested -= unspent
	k.HoardPence += unspent

	advance = k.CirculatingAdvance()
	dv := mulDiv(invested, k.VariablePence, total)
	dcc := mulDiv(invested, k.VariablePence+k.CirculatingPence, total) - dv
	k.ModernVariablePence += mulDiv(mulDiv(invested, cal.hiringBP, 10000), k.ModernVariablePence, total)
	k.VariablePence += dv
	k.CirculatingPence += dcc
	bought := invested - (k.CirculatingAdvance() - advance)
	if bought < 0 { // a few pence, whose rounding would create money: buy plant alone
		k.VariablePence -= dv
		k.CirculatingPence -= dcc
		bought = invested
	}
	k.plant = addPlant(k.plant, bought, price)

	k.settle(cal)
	grown := k.CirculatingAdvance() - circulating
	materials := signedMulDiv(grown, k.CirculatingPence, k.CirculatingPence+k.VariablePence)
	return k, flows{
		Renewed: renewed, Invested: invested, Hoarded: k.HoardPence - opened,
		means: renewed + bought + materials, wages: grown - materials,
	}
}

// crisis moves the capital through a year of crisis. Nothing is invested. Plant is
// written down to what it would now cost, and plant past half its life is scrapped:
// "premature renewals of factory equipment on a rather large social scale are mainly
// enforced by catastrophes or crises" (Vol. II Ch. 8). What the wear fund had
// recovered is kept. The scrapped plant runs, transferring no value, until it is
// replaced next year.
func (k Capital) crisis(cal calibration, accumulated, price int64) (Capital, flows) {
	opened := k.HoardPence
	k.HoardPence += accumulated
	var destroyed int64
	old := k.plant
	k.plant = make([]batch, 0, len(old))
	for _, b := range old {
		b.age++
		now := min(mulDiv(b.pence, price, b.price), b.pence)
		written := b.pence - now
		kept := mulDiv(written, b.age, cal.plantLife)
		k.HoardPence += kept
		destroyed += written - kept
		b.pence, b.price = now, price
		if 2*b.age < cal.plantLife {
			k.plant = append(k.plant, b)
			continue
		}
		recovered := mulDiv(now, b.age, cal.plantLife)
		k.awaiting += recovered
		k.shortfall += now - recovered
		destroyed += now - recovered
	}
	k.settle(cal)
	return k, flows{Hoarded: k.HoardPence - opened, Destroyed: destroyed}
}

// settle brings c, the cost-price, the advance and its forms into line with the
// plant and the circulating capital.
func (k *Capital) settle(cal calibration) {
	k.ConstantPence = k.CirculatingPence + mulDiv(plantPence(k.plant), 1, cal.plantLife)
	k.CostPricePence = circulation.Pence(k.ConstantPence + k.VariablePence)
	k.FieldCapital = rescale(k.FieldCapital, k.FixedPence()+k.CirculatingAdvance())
}
