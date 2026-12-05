package circulation

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const pound = Pence(240)

// Ch. 14: "of the total capital advanced in a certain business, n times £100
// must be available in the form of money-capital". The daily outlay of £100
// on raw material and the 30-day renewal of the supply are illustrative; the
// wage money "is just as continually expended again at short intervals".
func TestMoneyCapitalHeld_NTimesHundredPounds(t *testing.T) {
	t.Parallel()
	in := MoneyCapitalAdvance{
		WagesPencePerDay:     20 * pound,
		MaterialsPencePerDay: 100 * pound,
		WageIntervalDays:     7,
		SupplyRenewalDays:    30,
		ReturnDays:           0,
	}
	got, err := in.Compute()
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got.MaterialReservePence != 30*100*pound {
		t.Errorf("material reserve = %d, want n × £100 = %d", got.MaterialReservePence, 30*100*pound)
	}
	if got.WageFundPence != 7*20*pound {
		t.Errorf("wage fund = %d, want %d", got.WageFundPence, 7*20*pound)
	}
	if got.MoneyCapitalHeldPence != got.MaterialReservePence+got.WageFundPence {
		t.Errorf("held = %d, want reserve + wage fund", got.MoneyCapitalHeldPence)
	}
	if got.AdvanceAgainstReturnPence != 0 {
		t.Errorf("advance against return = %d, want 0 with no return time", got.AdvanceAgainstReturnPence)
	}
}

// The c/v asymmetry: the raw-material money "must be accumulated for rather
// long periods, as a reserve fund", the wage money is spent again at short
// intervals. With equal daily outlays the c reserve exceeds the v fund by the
// ratio of the intervals.
func TestMoneyCapitalHeld_ConstantVersusVariable(t *testing.T) {
	t.Parallel()
	in := MoneyCapitalAdvance{
		WagesPencePerDay:     50 * pound,
		MaterialsPencePerDay: 50 * pound,
		WageIntervalDays:     7,
		SupplyRenewalDays:    91, // London wool sales "every three months"
	}
	got, err := in.Compute()
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got.MaterialReservePence != 13*got.WageFundPence {
		t.Errorf("reserve %d should be 13× the wage fund %d", got.MaterialReservePence, got.WageFundPence)
	}
}

// Ch. 14's India case: four months out, four for the money's return, "altogether
// eight months before a capital can again function as productive capital".
// Over those 240 days (30-day months, as in migration 00018) the whole daily
// outlay must be advanced before the first return.
func TestMoneyCapitalHeld_IndiaEightMonths(t *testing.T) {
	t.Parallel()
	out, back := int64(120), int64(120)
	in := MoneyCapitalAdvance{
		WagesPencePerDay:     20 * pound,
		MaterialsPencePerDay: 100 * pound,
		WageIntervalDays:     7,
		SupplyRenewalDays:    30,
		ReturnDays:           out + back,
	}
	got, err := in.Compute()
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if want := 240 * 120 * pound; got.AdvanceAgainstReturnPence != want {
		t.Errorf("advance against return = %d, want %d", got.AdvanceAgainstReturnPence, want)
	}
	if got.TotalAdvancePence != got.AdvanceAgainstReturnPence+got.MoneyCapitalHeldPence {
		t.Errorf("total = %d, want return advance + money held", got.TotalAdvancePence)
	}

	// A nearer market: the same business shipping to Manchester instead.
	near := in
	near.ReturnDays = 2
	ng, _ := near.Compute()
	if ng.TotalAdvancePence >= got.TotalAdvancePence {
		t.Errorf("a nearer market must lower the advance: near %d, India %d", ng.TotalAdvancePence, got.TotalAdvancePence)
	}
}

func TestMoneyCapitalAdvance_Validate(t *testing.T) {
	t.Parallel()
	ok := MoneyCapitalAdvance{WagesPencePerDay: 1, MaterialsPencePerDay: 1, WageIntervalDays: 1, SupplyRenewalDays: 1}
	cases := map[string]func(*MoneyCapitalAdvance){
		"negative wages":     func(a *MoneyCapitalAdvance) { a.WagesPencePerDay = -1 },
		"negative materials": func(a *MoneyCapitalAdvance) { a.MaterialsPencePerDay = -1 },
		"zero wage interval": func(a *MoneyCapitalAdvance) { a.WageIntervalDays = 0 },
		"zero renewal":       func(a *MoneyCapitalAdvance) { a.SupplyRenewalDays = 0 },
		"negative return":    func(a *MoneyCapitalAdvance) { a.ReturnDays = -1 },
		"outlay too large":   func(a *MoneyCapitalAdvance) { a.MaterialsPencePerDay = MaxDailyOutlayPence + 1 },
		"days too large":     func(a *MoneyCapitalAdvance) { a.ReturnDays = MaxAdvanceDays + 1 },
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid input refused: %v", err)
	}
	for name, mut := range cases {
		in := ok
		mut(&in)
		if err := in.Validate(); !errors.Is(err, ErrInvalidMoneyCapitalAdvance) {
			t.Errorf("%s: err = %v, want ErrInvalidMoneyCapitalAdvance", name, err)
		}
	}
}

func TestMoneyCapitalHeld_ExtremesDoNotOverflow(t *testing.T) {
	t.Parallel()
	in := MoneyCapitalAdvance{
		WagesPencePerDay:     MaxDailyOutlayPence,
		MaterialsPencePerDay: MaxDailyOutlayPence,
		WageIntervalDays:     MaxAdvanceDays,
		SupplyRenewalDays:    MaxAdvanceDays,
		ReturnDays:           MaxAdvanceDays,
	}
	got, err := in.Compute()
	if err != nil {
		t.Fatalf("Compute: %v", err)
	}
	if got.TotalAdvancePence <= 0 {
		t.Errorf("total overflowed: %d", got.TotalAdvancePence)
	}
}

// --- circulation-speed improvements -----------------------------------------

func TestSpeedImprovement_SetsMoneyCapitalFree(t *testing.T) {
	t.Parallel()
	// Illustrative: a route of 9,000 km whose lag falls from 20 to 12 min/km.
	// 8 min/km × 9,000 km = 72,000 min = 50 days on each leg, out and back.
	imp := CirculationSpeedImprovement{MarketID: "london-bombay", OldLagMinutesPerKm: 20, NewLagMinutesPerKm: 12, Reason: ReasonSteamship}
	eff, err := imp.MoneyCapitalEffect(9_000_000, 100*pound)
	if err != nil {
		t.Fatalf("MoneyCapitalEffect: %v", err)
	}
	if eff.Kind != MoneyCapitalSetFree {
		t.Errorf("kind = %q, want set_free", eff.Kind)
	}
	if eff.CirculationMinutesChange != -144_000 {
		t.Errorf("circulation change = %d min, want -144000 (both legs)", eff.CirculationMinutesChange)
	}
	if eff.AmountPence != 100*100*pound {
		t.Errorf("set free = %d, want 100 days × £100 = %d", eff.AmountPence, 100*100*pound)
	}
}

func TestSpeedImprovement_DegradationTiesUpMoneyCapital(t *testing.T) {
	t.Parallel()
	imp := CirculationSpeedImprovement{MarketID: "london-bombay", OldLagMinutesPerKm: 12, NewLagMinutesPerKm: 20, Reason: ReasonOther}
	eff, err := imp.MoneyCapitalEffect(9_000_000, 100*pound)
	if err != nil {
		t.Fatalf("MoneyCapitalEffect: %v", err)
	}
	if eff.Kind != MoneyCapitalTiedUp || eff.AmountPence != 100*100*pound || eff.CirculationMinutesChange != 144_000 {
		t.Errorf("got %+v, want tied_up of 100 days × £100", eff)
	}

	// Release and tie-up are one magnitude with opposite sign.
	back := CirculationSpeedImprovement{OldLagMinutesPerKm: 20, NewLagMinutesPerKm: 12}
	free, _ := back.MoneyCapitalEffect(9_000_000, 100*pound)
	if free.AmountPence != eff.AmountPence {
		t.Errorf("set free %d != tied up %d", free.AmountPence, eff.AmountPence)
	}
}

func TestSpeedImprovement_NoChange(t *testing.T) {
	t.Parallel()
	imp := CirculationSpeedImprovement{OldLagMinutesPerKm: 5, NewLagMinutesPerKm: 5}
	eff, err := imp.MoneyCapitalEffect(1_000_000, pound)
	if err != nil || eff.Kind != MoneyCapitalUnchanged || eff.AmountPence != 0 {
		t.Errorf("got %+v, %v; want unchanged", eff, err)
	}
}

func TestSpeedImprovement_EffectExtremesDoNotOverflow(t *testing.T) {
	t.Parallel()
	for _, imp := range []CirculationSpeedImprovement{
		{OldLagMinutesPerKm: MaxLagMinutesPerKm, NewLagMinutesPerKm: 0},
		{OldLagMinutesPerKm: 0, NewLagMinutesPerKm: MaxLagMinutesPerKm},
	} {
		eff, err := imp.MoneyCapitalEffect(MaxRouteMeters, MaxDailyOutlayPence)
		if err != nil {
			t.Fatalf("MoneyCapitalEffect: %v", err)
		}
		wantMinutes := 2 * MaxLagMinutesPerKm * MaxRouteMeters / 1000
		if eff.AmountPence <= 0 || eff.AmountPence != Pence(int64(MaxDailyOutlayPence)*wantMinutes/minutesPerDay) {
			t.Errorf("%+v: amount %d overflowed or is wrong", imp, eff.AmountPence)
		}
	}
}

func TestSpeedImprovement_EffectRoundsHalfUp(t *testing.T) {
	t.Parallel()
	// 1 min/km × 360 km × 2 legs = 720 min = half a day of a 1d. outlay.
	imp := CirculationSpeedImprovement{OldLagMinutesPerKm: 2, NewLagMinutesPerKm: 1}
	eff, _ := imp.MoneyCapitalEffect(360_000, 1)
	if eff.AmountPence != 1 {
		t.Errorf("half a penny should round up to 1, got %d", eff.AmountPence)
	}
}

func TestSpeedImprovement_EffectRefusesBadInput(t *testing.T) {
	t.Parallel()
	imp := CirculationSpeedImprovement{OldLagMinutesPerKm: 2, NewLagMinutesPerKm: 1}
	for _, tc := range []struct {
		dist   int64
		outlay Pence
	}{{-1, 1}, {1, -1}, {MaxRouteMeters + 1, 1}, {1, MaxDailyOutlayPence + 1}} {
		if _, err := imp.MoneyCapitalEffect(tc.dist, tc.outlay); !errors.Is(err, ErrInvalidMoneyCapitalAdvance) {
			t.Errorf("dist %d outlay %d: err = %v", tc.dist, tc.outlay, err)
		}
	}
	bad := CirculationSpeedImprovement{OldLagMinutesPerKm: -1}
	if _, err := bad.MoneyCapitalEffect(1, 1); !errors.Is(err, ErrInvalidSpeedImprovement) {
		t.Errorf("negative lag: err = %v", err)
	}
}

func TestSpeedImprovement_Validate(t *testing.T) {
	t.Parallel()
	ok := CirculationSpeedImprovement{MarketID: "m", OldLagMinutesPerKm: 3, NewLagMinutesPerKm: 0, Reason: ReasonTelephone}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid improvement refused: %v", err)
	}
	for name, c := range map[string]CirculationSpeedImprovement{
		"no market":   {OldLagMinutesPerKm: 1, Reason: ReasonOther},
		"bad reason":  {MarketID: "m", Reason: "teleport"},
		"negative":    {MarketID: "m", OldLagMinutesPerKm: -1, Reason: ReasonOther},
		"too large":   {MarketID: "m", NewLagMinutesPerKm: MaxLagMinutesPerKm + 1, Reason: ReasonOther},
		"no change":   {MarketID: "m", OldLagMinutesPerKm: 4, NewLagMinutesPerKm: 4, Reason: ReasonOther},
		"long market": {MarketID: MarketID(strings.Repeat("m", MaxMarketIDLength+1)), OldLagMinutesPerKm: 1, Reason: ReasonOther},
	} {
		if err := c.Validate(); !errors.Is(err, ErrInvalidSpeedImprovement) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

// The improvement is applied to the market's relations: the old row is kept
// for backward queries and closed at the improvement; a new row takes the new
// rate from that moment.
func TestSpeedImprovement_ApplyToRelation(t *testing.T) {
	t.Parallel()
	since := time.Date(1845, 1, 1, 0, 0, 0, 0, time.UTC)
	at := time.Date(1870, 1, 1, 0, 0, 0, 0, time.UTC)
	rel := DistanceLagRelation{ID: "r", MarketID: "london-bombay", DistanceMeters: 9_000_000, LagMinutesPerKm: 58, CreatedAt: since}
	imp := CirculationSpeedImprovement{MarketID: "london-bombay", OldLagMinutesPerKm: 58, NewLagMinutesPerKm: 1, Reason: ReasonTelegraph, EffectiveAt: at}

	closed, next, err := imp.Apply(rel)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if closed.SupersededAt == nil || !closed.SupersededAt.Equal(at) || closed.LagMinutesPerKm != 58 {
		t.Errorf("old relation = %+v, want rate kept and superseded at %v", closed, at)
	}
	if next.ID == "" || next.ID == rel.ID || next.LagMinutesPerKm != 1 || next.DistanceMeters != rel.DistanceMeters ||
		next.MarketID != rel.MarketID || !next.CreatedAt.Equal(at) || next.SupersededAt != nil {
		t.Errorf("new relation = %+v", next)
	}
	if !closed.InForceAt(at.Add(-time.Second)) || closed.InForceAt(at) || !next.InForceAt(at) {
		t.Error("the old rate must hold until the improvement and the new rate from it")
	}
}

func TestSpeedImprovement_ApplyRefusals(t *testing.T) {
	t.Parallel()
	at := time.Date(1870, 1, 1, 0, 0, 0, 0, time.UTC)
	rel := DistanceLagRelation{ID: "r", MarketID: "london-bombay", DistanceMeters: 9_000_000, LagMinutesPerKm: 58, CreatedAt: at.AddDate(-25, 0, 0)}
	imp := CirculationSpeedImprovement{MarketID: "london-bombay", OldLagMinutesPerKm: 58, NewLagMinutesPerKm: 1, Reason: ReasonTelegraph, EffectiveAt: at}

	other := imp
	other.MarketID = "london-manchester"
	if _, _, err := other.Apply(rel); !errors.Is(err, ErrSpeedImprovementMismatch) {
		t.Errorf("other market: err = %v", err)
	}
	wrongRate := imp
	wrongRate.OldLagMinutesPerKm = 90
	if _, _, err := wrongRate.Apply(rel); !errors.Is(err, ErrSpeedImprovementMismatch) {
		t.Errorf("old rate disagrees: err = %v", err)
	}
	early := imp
	early.EffectiveAt = rel.CreatedAt.Add(-time.Hour)
	if _, _, err := early.Apply(rel); !errors.Is(err, ErrSpeedImprovementMismatch) {
		t.Errorf("predates relation: err = %v", err)
	}
	sup := rel
	t0 := at.Add(-time.Hour)
	sup.SupersededAt = &t0
	if _, _, err := imp.Apply(sup); !errors.Is(err, ErrRelationSuperseded) {
		t.Errorf("already superseded: err = %v", err)
	}
}

// Phases opened after the improvement must be bounded by the new rate.
func TestRelation_RefusesPhaseOpenedAfterSupersession(t *testing.T) {
	t.Parallel()
	at := time.Date(1870, 1, 1, 0, 0, 0, 0, time.UTC)
	rel := DistanceLagRelation{MarketID: "london-bombay", LagMinutesPerKm: 58, CreatedAt: at.AddDate(-25, 0, 0), SupersededAt: &at}
	if err := rel.CheckInForce(at.AddDate(0, -1, 0)); err != nil {
		t.Errorf("phase opened before the improvement refused: %v", err)
	}
	if err := rel.CheckInForce(at.AddDate(0, 1, 0)); !errors.Is(err, ErrRelationSuperseded) {
		t.Errorf("phase opened after the improvement: err = %v", err)
	}
}

func TestSpeedImprovement_ApplyToRelations(t *testing.T) {
	t.Parallel()
	at := time.Date(1870, 1, 1, 0, 0, 0, 0, time.UTC)
	old := at.AddDate(-30, 0, 0)
	closedAt := at.AddDate(-5, 0, 0)
	rels := []DistanceLagRelation{
		{ID: "bombay", MarketID: "london-bombay", DistanceMeters: 9_000_000, LagMinutesPerKm: 58, CreatedAt: old},
		{ID: "older", MarketID: "london-bombay", DistanceMeters: 9_000_000, LagMinutesPerKm: 90, CreatedAt: old, SupersededAt: &closedAt},
		{ID: "manchester", MarketID: "london-manchester", DistanceMeters: 320_000, LagMinutesPerKm: 3, CreatedAt: old},
	}
	imp := CirculationSpeedImprovement{MarketID: "london-bombay", OldLagMinutesPerKm: 58, NewLagMinutesPerKm: 1, Reason: ReasonTelegraph, EffectiveAt: at}
	got, err := imp.ApplyToRelations(rels)
	if err != nil {
		t.Fatalf("ApplyToRelations: %v", err)
	}
	if len(got.Superseded) != 1 || got.Superseded[0].ID != "bombay" || len(got.Created) != 1 || got.Created[0].LagMinutesPerKm != 1 {
		t.Errorf("got %+v, want only the open Bombay relation replaced", got)
	}

	// An open relation at another rate refuses the whole improvement.
	rels = append(rels, DistanceLagRelation{ID: "odd", MarketID: "london-bombay", LagMinutesPerKm: 40, CreatedAt: old})
	if _, err := imp.ApplyToRelations(rels); !errors.Is(err, ErrSpeedImprovementMismatch) {
		t.Errorf("mismatched open relation: err = %v", err)
	}

	// No relation for the market: the improvement is recorded alone.
	lone := CirculationSpeedImprovement{MarketID: "london-calcutta", OldLagMinutesPerKm: 5, NewLagMinutesPerKm: 4, Reason: ReasonSteamship, EffectiveAt: at}
	got, err = lone.ApplyToRelations(rels)
	if err != nil || len(got.Created) != 0 || got.Superseded == nil {
		t.Errorf("lone improvement: %+v, %v", got, err)
	}

	// Every relation of the market already closed: another improvement got
	// there first, so this one is refused rather than recorded alone.
	allClosed := []DistanceLagRelation{
		{ID: "gone", MarketID: "london-bombay", LagMinutesPerKm: 58, CreatedAt: old, SupersededAt: &closedAt},
	}
	if _, err := imp.ApplyToRelations(allClosed); !errors.Is(err, ErrSpeedImprovementMismatch) {
		t.Errorf("all relations closed: err = %v", err)
	}

	bad := imp
	bad.Reason = "teleport"
	if _, err := bad.ApplyToRelations(rels); !errors.Is(err, ErrInvalidSpeedImprovement) {
		t.Errorf("invalid improvement: err = %v", err)
	}
}
