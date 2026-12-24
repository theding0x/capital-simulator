package observatory

import "slices"

// The figures of the market are calibrations; none is from Capital.
const (
	// openingStockPercent is the unsold stock at the opening, of a year's product.
	openingStockPercent = 10
	// marketYears is the span of sales that guides new capital, and the time in which an
	// unsold stock is to be cleared. It is one life of plant, so that a single wave of
	// renewal does not mislead.
	marketYears = 10
	// crashStockPercent is the stock, of a year's product, above which a department crashes.
	crashStockPercent = 100
	// writtenOffPercent is the part of the unsold goods written off in a crisis or a crash.
	writtenOffPercent = 25
	// maxClosedPPM is the largest part of its works that a department closes in one crash, so
	// that none vanishes. It binds only with the levers near their ends.
	maxClosedPPM = 500_000
	// maxPasses bounds the search for a year's exchange that uses no goods which do not exist.
	maxPasses = 40
)

// pair holds a figure for Department I and one for Department II.
type pair [2]int64

func (p pair) sum() int64 { return p[0] + p[1] }

// market is what one year of exchange leaves to the next.
type market struct {
	stock   pair       // unsold goods at their prices of production
	sales   [2][]int64 // of the last marketYears
	crashed [2]bool    // in the year before
	// unspent sums the incomes of all years for which there were no goods. With the levers
	// near their ends, or after some centuries, wages and rent alone exceed the consumption
	// goods made. The Atlas has no market prices, so it cannot show them rising.
	unspent int64
}

// exchange is a year of buying and selling between the departments (Vol. II Ch. 20–21).
// Everything is sold at its price of production. Sellers are credited in full: what is
// not sold is carried by credit until it is sold or written off.
type exchange struct {
	open      bool // both departments exist; otherwise nothing is reckoned
	made      pair // the year's product
	wanted    pair // what would be bought if every good were to be had
	bought    pair
	orders    pair  // bought, with what wages and rent would still buy if there were goods
	supplied  int64 // the part of the plant and new materials wanted that is to be had, ppm
	calledFor int64 // the part of the product that sales call for from Department I, ppm
	capital   pair  // advanced
	needed    pair  // the capital that would turn out what sales call for, up to a factor
	crash     [2]bool

	// The two sides of the exchange between the departments: the consumption goods that the
	// workers, capitalists and landlords of I buy, and the means of production that II buys.
	fromII, fromI int64
}

// openingMarket is the stock with which the run opens.
func openingMarket(a assessment) market {
	var m market
	for d, made := range a.exchange.made {
		m.stock[d] = mulDiv(made, openingStockPercent, 100)
	}
	return m
}

// trade reckons the year's exchange. It divides the accumulated profit between the trades,
// limits renewal and expansion to the means of production there are, and has capitalists
// accumulate what they cannot consume, since "the latter are compelled to capitalise" what
// goes to workers instead (Vol. II Ch. 21).
func (e economy) trade(a *assessment) {
	x := exchange{supplied: ppm}
	for _, k := range a.Capitals {
		d := k.Department.index()
		x.made[d] += k.PricePence()
		x.capital[d] += int64(k.TotalPence)
	}
	x.open = min(x.made[0], x.made[1], x.capital[0], x.capital[1]) > 0
	if !x.open {
		a.accumulated, a.exchange = a.saved, exchange{supplied: ppm}
		return
	}
	x.readProportion(e.market, *a)
	for d := range x.crash {
		x.crash[d] = !e.market.crashed[d] && e.market.stock[d] > mulDiv(x.made[d], crashStockPercent, 100)
	}

	offered := pair{x.made[0] + e.market.stock[0], x.made[1] + e.market.stock[1]}
	var each []flows
	for pass := range maxPasses {
		a.accumulated = e.direct(*a, x)
		_, each = e.works(*a, a.accumulated, ppm)
		x.bought = a.purchases(each)
		if pass == 0 {
			x.wanted = x.bought
		}
		if a.full || !a.accumulateUnsupplied(x.bought[1]-offered[1]) {
			break
		}
	}
	x.wanted[0] = x.bought[0]

	if materials := a.materials(); x.bought[0] > offered[0] && x.bought[0] > materials {
		for pass := 0; x.bought[0] > offered[0] && x.supplied > 0; pass++ {
			x.supplied = mulDiv(x.supplied, max(offered[0]-materials, 0), x.bought[0]-materials)
			if pass > 2 { // no more than a rounding is left
				x.supplied = max(x.supplied-1, 0)
			}
			_, each = e.works(*a, a.accumulated, x.supplied)
			x.bought = a.purchases(each)
		}
	}
	x.fromII, x.fromI = a.between(each)
	x.orders = x.bought
	for d := range x.bought {
		x.bought[d] = min(x.bought[d], offered[d])
	}
	// Where goods run out, the buyers of both departments get the same part of what they want.
	x.fromII = mulDiv(x.fromII, x.bought[1], x.orders[1])
	for i := range a.Capitals {
		a.Capitals[i].FromOthersPence = a.accumulated[i] - a.saved[i]
	}
	a.exchange = x
}

// readProportion finds the proportion of the departments that sales call for: what each
// sold on average in the last marketYears, less a part of its unsold stock. Before any
// sales are known, Department I must replace all constant capital and supply what is
// accumulated as constant capital (Vol. II Ch. 20–21).
func (x *exchange) readProportion(m market, a assessment) {
	needed := a.C + a.NewConstantPence
	called := pair{needed, max(a.C+a.V+a.S-needed, 0)}
	if len(m.sales[0]) > 0 {
		for d := range called {
			called[d] = max(mean(m.sales[d])-m.stock[d]/marketYears, 0)
		}
	}
	if called.sum() == 0 {
		called = x.made
	}
	x.calledFor = mulDiv(called[0], ppm, called.sum())
	for d := range called {
		x.needed[d] = mulDiv(called[d], x.capital[d], x.made[d])
	}
	if x.needed.sum() == 0 {
		x.needed = x.capital
	}
}

// proportional is the part of a total capital that department d should have.
func (x exchange) proportional(d int, total int64) int64 {
	return mulDiv(total, x.needed[d], x.needed.sum())
}

// direct divides the accumulated profit. Where capital is mobile it goes to the department
// whose goods are wanted: "capital withdraws from a sphere with a low rate of profit and
// invades others" (Vol. III Ch. 10). Here it follows sales, since the Atlas has no market
// prices. Where it is not, each department keeps its own. Within a department it is divided
// by the capital advanced.
func (e economy) direct(a assessment, x exchange) []int64 {
	var own pair
	var weights [2][]int64
	for d := range weights {
		weights[d] = make([]int64, len(a.Capitals))
	}
	for i, k := range a.Capitals {
		d := k.Department.index()
		own[d] += a.saved[i]
		weights[d][i] = int64(k.TotalPence)
	}
	called := min(max(x.proportional(0, x.capital.sum()+own.sum())-x.capital[0], 0), own.sum())
	first := own[0] + signedMulDiv(called-own[0], e.mobilityBP, 10000)
	out := shareOut(first, weights[0])
	for i, part := range shareOut(own.sum()-first, weights[1]) {
		out[i] += part
	}
	return out
}

// works moves every capital on by a year, or through a crisis, with the sums it moved.
func (e economy) works(a assessment, accumulated []int64, supplied int64) ([]Capital, []flows) {
	out, each := make([]Capital, len(e.capitals)), make([]flows, len(e.capitals))
	for i, k := range e.capitals {
		if a.Crisis {
			out[i], each[i] = k.crisis(e.cal, accumulated[i], a.plantPrice)
		} else {
			out[i], each[i] = k.year(e.cal, accumulated[i], a.plantPrice, supplied)
		}
	}
	return out, each
}

// materials is what current production uses up.
func (a assessment) materials() int64 {
	var sum int64
	for _, k := range a.Capitals {
		sum += k.CirculatingPence
	}
	return sum
}

// consumedPence is what the capitalists and landlords of capital i consume.
func (a assessment) consumedPence(i int) int64 {
	return a.Capitals[i].ProfitPence + a.Capitals[i].RentPence - a.saved[i]
}

// purchases sums what is wanted of each department's goods: of I, materials, plant and the
// constant part of new capital; of II, wages, those of newly hired workers included, and
// what capitalists and landlords consume.
func (a assessment) purchases(each []flows) pair {
	var p pair
	for i, k := range a.Capitals {
		p[0] += k.CirculatingPence + each[i].means
		p[1] += k.VariablePence + each[i].wages + a.consumedPence(i)
	}
	return p
}

// between sums what I spends on the goods of II, and II on those of I.
func (a assessment) between(each []flows) (fromII, fromI int64) {
	for i, k := range a.Capitals {
		if k.Department == DepartmentII {
			fromI += k.CirculatingPence + each[i].means
		} else {
			fromII += k.VariablePence + each[i].wages + a.consumedPence(i)
		}
	}
	return fromII, fromI
}

// accumulateUnsupplied has capitalists accumulate the sum for which there are no goods to
// consume, as far as their consumption reaches. Rent stays consumed. It tells whether
// anything changed.
func (a *assessment) accumulateUnsupplied(missing int64) bool {
	if missing <= 0 {
		return false
	}
	consumed := make([]int64, len(a.Capitals))
	var room int64
	for i, k := range a.Capitals {
		consumed[i] = max(k.ProfitPence-a.saved[i], 0)
		room += consumed[i]
	}
	if room == 0 {
		return false
	}
	for i, part := range shareOut(min(missing, room), consumed) {
		a.saved[i] += part
	}
	return true
}

// clear closes the year's market on the capitals already moved on: it carries the unsold
// goods over, writes part of them off, and closes works in a department that crashes.
func (e *economy) clear(a assessment, total *flows) MarketYear {
	x := a.exchange
	y := MarketYear{Period: e.abode.Period, SuppliedPPM: x.supplied, Crisis: a.Crisis, Crashed: x.crash}
	if !x.open {
		return y
	}
	next := market{crashed: x.crash, unspent: e.market.unspent}
	var writtenOff, closed pair
	for d := range next.stock {
		next.stock[d] = max(x.made[d]+e.market.stock[d]-x.bought[d], 0)
		next.unspent += x.orders[d] - x.bought[d]
		next.sales[d] = capped(append(slices.Clone(e.market.sales[d]), x.orders[d]), marketYears)
		if a.Crisis || x.crash[d] {
			writtenOff[d] = e.writeOff(d, mulDiv(next.stock[d], writtenOffPercent, 100))
			next.stock[d] -= writtenOff[d]
		}
	}
	for d := range x.crash {
		if x.crash[d] {
			materials, worth := e.closeWorks(a, d, total)
			closed[d] = worth
			next.stock[0] += materials
			y.ReturnedPence += materials
		}
	}
	total.WrittenOff += writtenOff.sum()
	total.Hoarded += total.Freed - total.WrittenOff

	dept := func(d int) DeptMarket {
		return DeptMarket{
			MadePence: x.made[d], WantedPence: x.wanted[d], BoughtPence: x.bought[d],
			WrittenOffPence: writtenOff[d], UnsoldPence: next.stock[d], ClosedPence: closed[d],
		}
	}
	y.I, y.II = dept(0), dept(1)
	e.market = next
	return y
}

// writeOff takes the loss on unsold goods from the hoards: those of the department first,
// then all others as its creditors. It returns the sum, which cannot exceed the hoards.
func (e *economy) writeOff(d int, loss int64) int64 {
	var written int64
	for _, own := range []bool{true, false} {
		hoards := make([]int64, len(e.capitals))
		var sum int64
		for i, k := range e.capitals {
			if !own || k.Department.index() == d {
				hoards[i] = k.HoardPence
				sum += k.HoardPence
			}
		}
		part := min(loss-written, sum)
		for i, lost := range shareOut(part, hoards) {
			e.capitals[i].HoardPence -= lost
		}
		written += part
	}
	return written
}

// closeWorks closes the works of department d that exceed the proportion called for.
// Marx expects such an over-production in Department II to be adjusted by "a great crash,
// in consequence of which some capital of II would get transferred to I" (Vol. II Ch. 21).
// Plant is lost as far as its value has not been recovered. The rest of the capital, with
// the closed works' part of the hoards, passes to the hoards of the other department. It
// returns the materials set free, which come back to the market as goods of Department I,
// and the capital closed. Where the department does not exceed the proportion, both are 0.
func (e *economy) closeWorks(a assessment, d int, total *flows) (materials, worth int64) {
	x := a.exchange
	closed := min(max(ppm-mulDiv(x.proportional(d, x.capital.sum()), ppm, x.capital[d]), 0), maxClosedPPM)
	cut := func(sum *int64) int64 {
		part := mulDiv(*sum, closed, ppm)
		*sum -= part
		return part
	}
	var freed, lost, hoards int64
	others := make([]int64, len(e.capitals))
	for i := range e.capitals {
		k := &e.capitals[i]
		if k.Department.index() != d {
			others[i] = int64(a.Capitals[i].TotalPence)
			continue
		}
		advance, c, outlay := k.CirculatingAdvance(), k.CirculatingPence, k.CirculatingPence+k.VariablePence
		cut(&k.CirculatingPence)
		cut(&k.VariablePence)
		cut(&k.ModernVariablePence)
		cut(&k.shortfall)
		released := advance - k.CirculatingAdvance()
		materials += mulDiv(released, c, outlay)
		freed += released + cut(&k.awaiting)
		hoards += cut(&k.HoardPence)
		k.plant = slices.Clone(k.plant)
		for j := range k.plant {
			b := &k.plant[j]
			gone := cut(&b.pence)
			recovered := mulDiv(gone, b.age, e.cal.plantLife)
			freed += recovered
			lost += gone - recovered
		}
		k.settle(e.cal)
	}
	for i, part := range shareOut(freed+hoards, others) {
		e.capitals[i].HoardPence += part
	}
	total.Freed += freed
	total.Destroyed += lost
	return materials, freed + lost
}

// DeptMarket is a year of the market for the goods of one department.
type DeptMarket struct {
	MadePence       int64
	WantedPence     int64
	BoughtPence     int64
	WrittenOffPence int64
	UnsoldPence     int64 // as the year closes
	ClosedPence     int64 // the capital of works closed in a crash
}

// MarketYear is a year of exchange between the departments.
type MarketYear struct {
	Period        int64
	I, II         DeptMarket
	SuppliedPPM   int64 // of the plant and new materials wanted
	ReturnedPence int64 // materials of closed works, back on the market of Department I
	Crisis        bool
	Crashed       [2]bool
}

// reservesPence is all that is put aside: hoards, what waits for plant, and the wear fund.
func (e economy) reservesPence() int64 {
	var sum int64
	for _, k := range e.capitals {
		sum += k.HoardPence + k.awaiting
		for _, b := range k.plant {
			sum += mulDiv(b.pence, b.age, e.cal.plantLife)
		}
	}
	return sum
}
