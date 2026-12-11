package circulation_test

import (
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
)

// SpinningMill1871 fixture constants.
// §: "total time = time of production + time of circulation."
const (
	weekNanos    = int64(7 * 24 * 60 * 60 * 1_000_000_000)
	fiveDayNanos = int64(5 * 24 * 60 * 60 * 1_000_000_000)
	twoDayNanos  = int64(2 * 24 * 60 * 60 * 1_000_000_000)
	oneSec       = int64(1_000_000_000)
)

func TestProductionTime_TotalNanos_Decomposes(t *testing.T) {
	t.Parallel()
	// §: "time of production = labour-time + interruptions + latent MP + natural process."
	p := circulation.ProductionTime{
		LabourTimeNanos:         3 * oneSec,
		LabourInterruptionNanos: 1 * oneSec,
		LatentNanos:             1 * oneSec,
		NaturalProcessNanos:     5 * oneSec,
	}
	want := int64(10 * oneSec)
	if got := p.TotalNanos(); got != want {
		t.Errorf("TotalNanos() = %d, want %d", got, want)
	}
}

func TestCirculationTime_TotalNanos_Decomposes(t *testing.T) {
	t.Parallel()
	// §: "time of circulation = C—M + M—C."
	c := circulation.CirculationTime{
		SellingTimeNanos: fiveDayNanos,
		BuyingTimeNanos:  twoDayNanos,
	}
	want := weekNanos
	if got := c.TotalNanos(); got != want {
		t.Errorf("TotalNanos() = %d, want %d (1 week)", got, want)
	}
}

func TestTurnoverTime_TotalNanos_SpinningMill1871(t *testing.T) {
	t.Parallel()
	// SpinningMill1871: 1-week production + (5d selling + 2d buying = 1-week circulation) = 2 weeks.
	tt := circulation.TurnoverTime{
		ID:                  circulation.NewTurnoverTimeID(),
		IndustrialCapitalID: "5eed000000000000000502",
		Production: circulation.ProductionTime{
			LabourTimeNanos: weekNanos,
		},
		Circulation: circulation.CirculationTime{
			SellingTimeNanos: fiveDayNanos,
			BuyingTimeNanos:  twoDayNanos,
		},
	}
	want := 2 * weekNanos
	if got := tt.TotalNanos(); got != want {
		t.Errorf("TotalNanos() = %d, want %d (2 weeks)", got, want)
	}
}

func TestTurnoverTime_ActiveFractionBasisPoints_SpinningMill1871(t *testing.T) {
	t.Parallel()
	// 1 week production / 2 weeks total = 50% = 5000 basis points.
	// §: "circulation time limits production time and hence surplus-value production."
	tt := circulation.TurnoverTime{
		Production: circulation.ProductionTime{
			LabourTimeNanos: weekNanos,
		},
		Circulation: circulation.CirculationTime{
			SellingTimeNanos: fiveDayNanos,
			BuyingTimeNanos:  twoDayNanos,
		},
	}
	want := int64(5000)
	if got := tt.ActiveFractionBasisPoints(); got != want {
		t.Errorf("ActiveFractionBasisPoints() = %d, want %d", got, want)
	}
}

func TestTurnoverTime_ActiveFractionBasisPoints_ZeroTotal(t *testing.T) {
	t.Parallel()
	// No division by zero when both production and circulation are empty.
	tt := circulation.TurnoverTime{}
	if got := tt.ActiveFractionBasisPoints(); got != 0 {
		t.Errorf("ActiveFractionBasisPoints() = %d, want 0 on zero total", got)
	}
}

func TestTurnoverTime_ActiveFractionBasisPoints_FullProduction(t *testing.T) {
	t.Parallel()
	// If circulation time is zero, active fraction is 10000 (100%).
	tt := circulation.TurnoverTime{
		Production: circulation.ProductionTime{
			LabourTimeNanos: weekNanos,
		},
	}
	want := int64(10000)
	if got := tt.ActiveFractionBasisPoints(); got != want {
		t.Errorf("ActiveFractionBasisPoints() = %d, want %d (100%%)", got, want)
	}
}

func TestTurnoverTime_Validate_MissingIndustrialCapitalID(t *testing.T) {
	t.Parallel()
	tt := circulation.TurnoverTime{}
	if err := tt.Validate(); err == nil {
		t.Error("expected error for missing industrial_capital_id, got nil")
	}
}

func TestTurnoverTime_Validate_Valid(t *testing.T) {
	t.Parallel()
	tt := circulation.TurnoverTime{
		ID:                  circulation.NewTurnoverTimeID(),
		IndustrialCapitalID: "5eed000000000000000502",
	}
	if err := tt.Validate(); err != nil {
		t.Errorf("valid TurnoverTime rejected: %v", err)
	}
}

func TestProductionTime_OnlyLabourTimeCreatesValue(t *testing.T) {
	t.Parallel()
	// Ch. 5 spec invariant: LabourInterruptionNanos, LatentNanos and
	// NaturalProcessNanos contribute zero to value-creation. Text: "in none
	// of these cases do the means of production function as absorbers of
	// labour"; circulation time "limits ... its process of generating
	// surplus-value".
	const labour = 8 * time.Hour
	base := circulation.TurnoverTime{
		Production: circulation.ProductionTime{LabourTimeNanos: int64(labour)},
	}
	if got := base.Production.ValueCreatingNanos(); got != int64(labour) {
		t.Fatalf("ValueCreatingNanos = %d, want %d", got, int64(labour))
	}
	if got := base.ValueCreatingFractionBasisPoints(); got != 10000 {
		t.Fatalf("pure labour-time: ValueCreatingFractionBasisPoints = %d, want 10000", got)
	}

	// Each non-labour span lengthens the turnover but adds nothing to the
	// value-creating time, so the value-creating share of the turnover falls.
	for _, tc := range []struct {
		name string
		add  func(*circulation.TurnoverTime)
	}{
		{"interruption", func(tt *circulation.TurnoverTime) { tt.Production.LabourInterruptionNanos = int64(labour) }},
		{"latent", func(tt *circulation.TurnoverTime) { tt.Production.LatentNanos = int64(labour) }},
		{"natural process", func(tt *circulation.TurnoverTime) { tt.Production.NaturalProcessNanos = int64(labour) }},
		{"selling", func(tt *circulation.TurnoverTime) { tt.Circulation.SellingTimeNanos = int64(labour) }},
		{"buying", func(tt *circulation.TurnoverTime) { tt.Circulation.BuyingTimeNanos = int64(labour) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tt := base
			tc.add(&tt)
			if got := tt.Production.ValueCreatingNanos(); got != int64(labour) {
				t.Errorf("ValueCreatingNanos = %d, want unchanged %d", got, int64(labour))
			}
			if got := tt.ValueCreatingFractionBasisPoints(); got != 5000 {
				t.Errorf("ValueCreatingFractionBasisPoints = %d, want 5000", got)
			}
		})
	}

	// Production time without labour-time creates no value at all, though it
	// is still production time.
	idle := circulation.TurnoverTime{Production: circulation.ProductionTime{
		LabourInterruptionNanos: oneSec, LatentNanos: oneSec, NaturalProcessNanos: oneSec,
	}}
	if idle.Production.TotalNanos() == 0 {
		t.Error("TotalNanos() must be > 0: other sub-spans still constitute production time")
	}
	if got := idle.ValueCreatingFractionBasisPoints(); got != 0 {
		t.Errorf("no labour-time: ValueCreatingFractionBasisPoints = %d, want 0", got)
	}
	if got := idle.ActiveFractionBasisPoints(); got != 10000 {
		t.Errorf("ActiveFractionBasisPoints = %d, want 10000 (all production time)", got)
	}
	if got := (circulation.TurnoverTime{}).ValueCreatingFractionBasisPoints(); got != 0 {
		t.Errorf("empty turnover: ValueCreatingFractionBasisPoints = %d, want 0", got)
	}
}

func TestNewTurnoverTimeID_Unique(t *testing.T) {
	t.Parallel()
	a := circulation.NewTurnoverTimeID()
	b := circulation.NewTurnoverTimeID()
	if a == b {
		t.Error("two NewTurnoverTimeID() calls returned the same ID")
	}
	if a.IsZero() || b.IsZero() {
		t.Error("NewTurnoverTimeID() returned a zero ID")
	}
}

// TestActiveFractionBasisPoints_MarxScaleSpans covers the overflow the
// reviewer found with real latent durations: 10000 × production nanos
// overflows int64 past ~10.7 days. The seed's 90-day ripening plus a week of
// labour, against a week of circulation, must still give a fraction in
// [0, 10000].
func TestActiveFractionBasisPoints_MarxScaleSpans(t *testing.T) {
	t.Parallel()
	day := int64(24 * time.Hour)
	tt := circulation.TurnoverTime{
		Production:  circulation.ProductionTime{LabourTimeNanos: 7 * day, NaturalProcessNanos: 90 * day},
		Circulation: circulation.CirculationTime{SellingTimeNanos: 5 * day, BuyingTimeNanos: 2 * day},
	}
	// 97 / 104 of the turnover is production: 9326 bp (floor).
	if got := tt.ActiveFractionBasisPoints(); got != 9326 {
		t.Fatalf("ActiveFractionBasisPoints = %d, want 9326", got)
	}
}
