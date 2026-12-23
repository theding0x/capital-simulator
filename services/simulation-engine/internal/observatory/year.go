package observatory

import "github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"

// flows are the sums moved in one year, for one capital or for all of them. The
// advance and the hoard together grow by the accumulated profit less what is
// destroyed, exactly.
type flows struct {
	Renewed   int64 // spent on replacing plant
	Invested  int64 // new capital set to work
	Hoarded   int64 // added to the hoard, less what was drawn from it; may be negative
	Destroyed int64 // value of plant lost in a crisis
}

func (f *flows) add(g flows) {
	f.Renewed += g.Renewed
	f.Invested += g.Invested
	f.Hoarded += g.Hoarded
	f.Destroyed += g.Destroyed
}

// year moves the capital on by a year in which it accumulates the sum given. Part
// is invested at once at the present composition: capital "continues growing for a
// time on its given technical basis" (Vol. I Ch. 25 §3). The rest is hoarded, as
// latent money-capital (Vol. II Ch. 2), until plant wears out. The renewed part of
// the capital then takes on the modern composition, so that "the old capital
// periodically reproduced with change of composition, repels more and more of the
// labourers" (Ch. 25 §2).
func (k Capital) year(cal calibration, accumulated, price int64) (Capital, flows) {
	total, fixed, opened := int64(k.TotalPence), k.FixedPence(), k.HoardPence
	invested := mulDiv(accumulated, cal.investedBP, 10000)
	k.HoardPence += accumulated - invested

	// Plant scrapped in last year's crisis is replaced, as far as the hoard reaches.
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
	k.plant = addPlant(k.plant, renewed, price)

	released := min(mulDiv(k.HoardPence, worn*cal.release, fixed), k.HoardPence)
	k.HoardPence -= released
	invested += released
	advance := k.circulatingAdvance()
	k.VariablePence -= mulDiv(max(k.VariablePence-k.ModernVariablePence, 0), min(renewed, fixed), fixed)
	invested += advance - k.circulatingAdvance() // the wages of those dismissed

	advance = k.circulatingAdvance()
	dv := mulDiv(invested, k.VariablePence, total)
	dcc := mulDiv(invested, k.VariablePence+k.CirculatingPence, total) - dv
	k.ModernVariablePence += mulDiv(mulDiv(invested, cal.hiringBP, 10000), k.ModernVariablePence, total)
	k.VariablePence += dv
	k.CirculatingPence += dcc
	bought := invested - (k.circulatingAdvance() - advance)
	if bought < 0 { // a few pence, whose rounding would create money: buy plant alone
		k.VariablePence -= dv
		k.CirculatingPence -= dcc
		bought = invested
	}
	k.plant = addPlant(k.plant, bought, price)

	k.settle(cal)
	return k, flows{Renewed: renewed, Invested: invested, Hoarded: k.HoardPence - opened}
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
	k.FieldCapital = rescale(k.FieldCapital, k.FixedPence()+k.circulatingAdvance())
}
