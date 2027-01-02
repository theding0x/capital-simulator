package observatory

import "slices"

// A trade is one sphere of production and, at the same time, many capitals. The
// division of each trade into capitals follows the run and does not act on it:
// centralisation "may result from a mere change in the distribution of capitals
// already existing" (Vol. I Ch. 25 §2). The capitals of a trade sum to its capital,
// to the penny. None of the figures of firmCalibration is from Capital.

const (
	// relUnit is the size of a capital that is just the average of its trade.
	relUnit = 1_000_000_000
	// expUnit is the denominator of the exponents below.
	expUnit = 1024
	// maxEvents bounds the list of capitals absorbed and founded, the latest kept.
	maxEvents = 60
)

// firmCalibration holds the assumed figures of the competition within a trade.
type firmCalibration struct {
	// openingWeights are the sizes of the six capitals of a trade as the run opens.
	// The smallest is raised by up to 3 from trade to trade, so that the trades
	// do not all lose a capital in the same crisis.
	openingWeights []int64
	// advantage: growth is divided by size^(1 + advantage/expUnit). It stands for
	// "the larger capitals beat the smaller" (Ch. 25 §2).
	advantage int64
	// lossPower: the losses of a crisis or a crash are divided by size^(lossPower/expUnit).
	lossPower int64
	// absorbBP: in a crisis or a crash a capital below this part of the average of
	// its trade is taken over by the largest.
	absorbBP int64
	// foundBP is the part of a trade's growth set apart for new capitals.
	foundBP int64
	// entryBP is the capital needed to enter, as a part of the average capital,
	// before the rise of c/v raises it.
	entryBP int64
	most    int // capitals in a trade
}

func defaultFirmCalibration() firmCalibration {
	return firmCalibration{
		openingWeights: []int64{30, 22, 18, 14, 10, 5},
		advantage:      154, // 0.15: twice as large, about 11% more growth per pound
		lossPower:      512, // 0.5: a small capital loses more per pound
		absorbBP:       2500,
		foundBP:        1000,
		entryBP:        4000,
		most:           12,
	}
}

// Firm is one of the capitals of a trade.
type Firm struct {
	Number      int   // its place in the order of founding within the trade, from 1
	Pence       int64 // its capital
	FoundedYear int64 // 0 for those standing at the opening
}

// FirmEvent is a capital absorbed or founded.
type FirmEvent struct {
	Period int64
	Trade  string
	Name   string // of the trade
	Number int
	By     int   // the capital that absorbed it; 0 for a new capital
	Pence  int64 // what passed to the absorber, or what the new capital set up with
}

// CentralisationYear is how far the capitals stood centralised in one year.
type CentralisationYear struct {
	Period   int64
	Capitals int64
	// LargestShareBP is the share of the largest capital in its trade, averaged
	// over the trades.
	LargestShareBP int64
	Absorbed       int64 // since the opening
	Founded        int64
}

// CentralisationSnapshot is the division of the trades at one instant.
type CentralisationSnapshot struct {
	Firms  [][]Firm // in the order of the capitals of the run
	Series []CentralisationYear
	Events []FirmEvent // the latest, oldest first
}

type tradeFirms struct {
	firms []Firm
	pool  int64 // growth set apart, still held by the sitting capitals
	last  int   // the highest number given
}

// division is the state of the capitals within the trades. Its methods do not
// alter a slice another division holds.
type division struct {
	cal               firmCalibration
	trades            []tradeFirms
	events            []FirmEvent
	absorbed, founded int64
	history           []CentralisationYear
	stride            int64
}

func newDivision(capitals []Capital, cal firmCalibration) division {
	d := division{cal: cal, trades: make([]tradeFirms, len(capitals))}
	for i, k := range capitals {
		weights := slices.Clone(cal.openingWeights)
		weights[len(weights)-1] += int64(i % 4)
		t := &d.trades[i]
		for j, pence := range shareOut(int64(k.TotalPence), weights) {
			if pence > 0 {
				t.firms = append(t.firms, Firm{Number: j + 1, Pence: pence})
				t.last = j + 1
			}
		}
	}
	return d
}

// year moves the division on from the economy e to next. a is the assessment of e.
func (d division) year(e economy, a assessment, next economy, period int64) division {
	worked, each := e.works(a, a.accumulated, a.exchange.supplied)
	out := d
	out.trades = make([]tradeFirms, len(d.trades))
	out.events = slices.Clone(d.events)
	root := int64(isqrt(uint64(mulDiv(next.modernRatio(), 1_000_000_000_000, e.openingRatio))))
	for i, t := range d.trades {
		crash := a.exchange.crash[e.capitals[i].Department.index()]
		// The loss of the year: plant destroyed, and works closed in a crash.
		loss := each[i].Destroyed
		if crash {
			loss += max(int64(worked[i].TotalPence)-int64(next.capitals[i].TotalPence), 0)
		}
		t = d.cal.move(t, int64(next.capitals[i].TotalPence), loss)
		event := FirmEvent{Period: period, Trade: string(e.capitals[i].ID), Name: e.capitals[i].Name}

		if born, ok := d.cal.found(&t, root, period); ok {
			event.Number, event.Pence = born.Number, born.Pence
			out.events = append(out.events, event)
			out.founded++
		}
		for _, gone := range d.cal.absorb(&t, a.Crisis || crash) {
			event.Number, event.By, event.Pence = gone.Number, gone.By, gone.Pence
			out.events = append(out.events, event)
			out.absorbed++
		}
		out.trades[i] = t
	}
	out.events = capped(out.events, maxEvents)
	return out
}

// move brings the capitals of a trade to its new capital. What the trade gained,
// before its losses, goes more to the larger; what it lost in a crisis or a crash
// weighs more on the smaller. A trade that shrinks for any other reason shrinks
// every capital alike.
func (c firmCalibration) move(t tradeFirms, total, loss int64) tradeFirms {
	sizes := make([]int64, len(t.firms))
	var old int64
	for i, f := range t.firms {
		sizes[i] = f.Pence
		old += f.Pence
	}
	gain := total - old + loss
	if gain > 0 {
		apart := mulDiv(gain, c.foundBP, 10000)
		for i, part := range shareOut(apart, sizes) {
			sizes[i] += part
		}
		weights := make([]int64, len(sizes))
		for i, f := range t.firms {
			weights[i] = mulDiv(f.Pence, relPow(relSize(f.Pence, len(sizes), old), c.advantage), relUnit)
		}
		for i, part := range shareOut(gain-apart, weights) {
			sizes[i] += part
		}
		t.pool += apart
	} else {
		take(sizes, -gain, sizes)
	}
	if loss > 0 {
		var sum int64
		for _, s := range sizes {
			sum += s
		}
		weights := make([]int64, len(sizes))
		for i, s := range sizes {
			if s > 0 {
				weights[i] = relPow(relSize(s, len(sizes), sum), c.lossPower)
			}
		}
		take(sizes, loss, weights)
	}
	t.firms = slices.Clone(t.firms)
	for i := range t.firms {
		t.firms[i].Pence = sizes[i]
	}
	t.pool = min(t.pool, total)
	return t
}

// take removes loss from the sizes in proportion to the weights. No capital loses
// more than it has; what it cannot bear falls on the others in proportion to theirs.
func take(sizes []int64, loss int64, weights []int64) {
	var left int64
	for i, part := range shareOut(loss, weights) {
		borne := min(part, sizes[i])
		sizes[i] -= borne
		left += part - borne
	}
	var sum int64
	for _, s := range sizes {
		sum += s
	}
	for i, part := range shareOut(min(left, sum), sizes) {
		sizes[i] -= part
	}
}

// found sets up a new capital once the growth set apart reaches the entry minimum,
// which rises with the square root of c/v (root, in millionths): "Smaller capitals
// can carry on independently in the various spheres of industry only in the infancy
// of mechanical inventions" (Vol. III Ch. 15).
func (c firmCalibration) found(t *tradeFirms, root, year int64) (Firm, bool) {
	var total int64
	sizes := make([]int64, len(t.firms))
	for i, f := range t.firms {
		sizes[i] = f.Pence
		total += f.Pence
	}
	entry := mulDiv(mulDiv(total/int64(max(len(sizes), 1)), c.entryBP, 10000), root, 1_000_000)
	if len(sizes) >= c.most {
		t.pool = min(t.pool, entry)
		return Firm{}, false
	}
	if entry <= 0 || t.pool < entry {
		return Firm{}, false
	}
	t.last++
	born := Firm{Number: t.last, Pence: min(t.pool, total), FoundedYear: year}
	take(sizes, born.Pence, sizes)
	for i := range t.firms {
		t.firms[i].Pence = sizes[i]
	}
	t.firms = append(t.firms, born)
	t.pool = 0
	return born, true
}

type absorption struct {
	Number, By int
	Pence      int64
}

// absorb has the largest capital of the trade take over those left with nothing
// and, in a crisis or a crash, those too small: "One capitalist always kills many"
// (Vol. I Ch. 32). A trade keeps at least one capital.
func (c firmCalibration) absorb(t *tradeFirms, crisis bool) []absorption {
	var out []absorption
	for len(t.firms) > 1 {
		var total int64
		smallest, largest := 0, 0
		for i, f := range t.firms {
			total += f.Pence
			if f.Pence < t.firms[smallest].Pence {
				smallest = i
			}
			if f.Pence > t.firms[largest].Pence {
				largest = i
			}
		}
		gone := t.firms[smallest]
		tooSmall := relSize(gone.Pence, len(t.firms), total) < c.absorbBP*(relUnit/10000)
		if gone.Pence > 0 && !(crisis && tooSmall) || smallest == largest {
			break
		}
		t.firms[largest].Pence += gone.Pence
		out = append(out, absorption{Number: gone.Number, By: t.firms[largest].Number, Pence: gone.Pence})
		t.firms = slices.Delete(slices.Clone(t.firms), smallest, smallest+1)
	}
	return out
}

// relSize is the size of a capital over the average of n capitals summing to total.
func relSize(pence int64, n int, total int64) int64 {
	return mulDiv(pence, int64(n)*relUnit, total)
}

// relPow is rel^(exp/expUnit) for 0 ≤ exp < expUnit, in parts of relUnit, by
// repeated square roots, so that no figure depends on floating point. rel must not
// exceed the most capitals a trade holds, which keeps rel × relUnit inside uint64.
func relPow(rel, exp int64) int64 {
	result, root := int64(relUnit), rel
	for bit := int64(expUnit / 2); bit > 0; bit /= 2 {
		root = int64(isqrt(uint64(root) * relUnit))
		if exp&bit != 0 {
			result = mulDiv(result, root, relUnit)
		}
	}
	return result
}

// reading is the centralisation of the trades as they stand.
func (d division) reading(period int64) CentralisationYear {
	y := CentralisationYear{Period: period, Absorbed: d.absorbed, Founded: d.founded}
	var shares, trades int64
	for _, t := range d.trades {
		var total, largest int64
		for _, f := range t.firms {
			total += f.Pence
			largest = max(largest, f.Pence)
		}
		if total > 0 { // a trade with no capital left has no largest share
			shares += RateBP(largest, total)
			trades++
		}
		y.Capitals += int64(len(t.firms))
	}
	y.LargestShareBP = shares / max(trades, 1)
	return y
}

func (d division) snapshot(period int64) CentralisationSnapshot {
	s := CentralisationSnapshot{
		Firms:  make([][]Firm, len(d.trades)),
		Series: append(slices.Clone(d.history), d.reading(period)),
		Events: slices.Clone(d.events),
	}
	for i, t := range d.trades {
		s.Firms[i] = slices.Clone(t.firms)
	}
	return s
}
