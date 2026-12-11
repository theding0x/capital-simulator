package circulation

import (
	"errors"
	"testing"
	"time"
)

// Marx's India example (Ch. 14): "Suppose a commodity is shipped to India.
// This requires, say, four months. Let us assume that the selling time is
// equal to zero ... The return of the money (no matter in what form)
// requires another four months. Thus it takes altogether eight months before
// a capital can again function as productive capital" (#526, R-ee9ff6).
const fourMonthsMinutes = 120 * 24 * 60 // 172 800

func TestSellingPhaseDetailed_ValidateSubSpans(t *testing.T) {
	t.Parallel()

	t.Run("Marx's India shipment: four months in transit, zero selling time", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{
			TransitMinutes: fourMonthsMinutes,
			TotalMinutes:   fourMonthsMinutes,
		}
		if err := d.ValidateSubSpans(); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("transit is counted in the sum", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{TransitMinutes: fourMonthsMinutes, TotalMinutes: 0}
		if err := d.ValidateSubSpans(); !errors.Is(err, ErrSubSpanMismatch) {
			t.Fatalf("expected ErrSubSpanMismatch, got: %v", err)
		}
	})

	t.Run("negative transit is refused", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{TransitMinutes: -100, BuyerSearchMinutes: 100}
		if err := d.ValidateSubSpans(); !errors.Is(err, ErrSubSpanMismatch) {
			t.Fatalf("expected ErrSubSpanMismatch, got: %v", err)
		}
	})

	t.Run("illustrative four-way split (not Marx's figures) sums correctly", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{
			BuyerSearchMinutes:      72000,  // 50 days
			BargainingMinutes:       72000,  // 50 days
			CommunicationLagMinutes: 360000, // 250 days (ship post)
			LegalSettlementMinutes:  21600,  // 15 days
			TotalMinutes:            525600, // 365 days
		}
		if err := d.ValidateSubSpans(); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("valid post-telegraph phase sums correctly", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{
			BuyerSearchMinutes:      14400, // 10 days
			BargainingMinutes:       14400, // 10 days
			CommunicationLagMinutes: 1440,  // 1 day (telegraph)
			LegalSettlementMinutes:  12960, // 9 days
			TotalMinutes:            43200, // 30 days
		}
		if err := d.ValidateSubSpans(); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("sub-spans do not sum to total", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{
			BuyerSearchMinutes:      100,
			BargainingMinutes:       100,
			CommunicationLagMinutes: 100,
			LegalSettlementMinutes:  100,
			TotalMinutes:            500, // 400 != 500
		}
		err := d.ValidateSubSpans()
		if err == nil {
			t.Fatal("expected ErrSubSpanMismatch, got nil")
		}
		if !errors.Is(err, ErrSubSpanMismatch) {
			t.Fatalf("expected ErrSubSpanMismatch, got: %v", err)
		}
	})

	t.Run("zero total with zero sub-spans passes", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{}
		if err := d.ValidateSubSpans(); err != nil {
			t.Fatalf("expected no error for all-zero, got: %v", err)
		}
	})
}

func TestSellingPhaseDetailed_ValidateLagBound(t *testing.T) {
	t.Parallel()

	t.Run("pre-telegraph comm lag within 58 min/km * 9000 km bound", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{
			MarketDistanceMeters:    9000000, // 9 000 km
			CommunicationLagMinutes: 360000,  // 250 days
		}
		// 58 min/km * 9000 km = 522 000 min; 360 000 < 522 000: valid
		if err := d.ValidateLagBound(58); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("post-telegraph comm lag within 1 min/km * 9000 km bound", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{
			MarketDistanceMeters:    9000000, // 9 000 km
			CommunicationLagMinutes: 1440,    // 1 day (telegraph)
		}
		// 1 min/km * 9000 km = 9 000 min; 1 440 < 9 000: valid
		if err := d.ValidateLagBound(1); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("lag exceeds max returns ErrLagExceedsMaximum", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{
			MarketDistanceMeters:    320000, // 320 km (London-Manchester)
			CommunicationLagMinutes: 1000,   // 1000 min
		}
		// 1 min/km * 320 km = 320 min; 1000 > 320: exceeds
		err := d.ValidateLagBound(1)
		if err == nil {
			t.Fatal("expected ErrLagExceedsMaximum, got nil")
		}
		if !errors.Is(err, ErrLagExceedsMaximum) {
			t.Fatalf("expected ErrLagExceedsMaximum, got: %v", err)
		}
	})

	t.Run("zero lag always valid", func(t *testing.T) {
		t.Parallel()
		d := SellingPhaseDetailed{
			MarketDistanceMeters:    9000000,
			CommunicationLagMinutes: 0,
		}
		if err := d.ValidateLagBound(58); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})
}

func TestBuyingPhaseDetailed_ValidateSubSpans(t *testing.T) {
	t.Parallel()

	t.Run("Marx's India example: the money's return takes four months", func(t *testing.T) {
		t.Parallel()
		d := BuyingPhaseDetailed{
			TransitMinutes: fourMonthsMinutes,
			TotalMinutes:   fourMonthsMinutes,
		}
		if err := d.ValidateSubSpans(); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("negative transit is refused", func(t *testing.T) {
		t.Parallel()
		d := BuyingPhaseDetailed{TransitMinutes: -100, SupplierSearchMinutes: 100}
		if err := d.ValidateSubSpans(); !errors.Is(err, ErrSubSpanMismatch) {
			t.Fatalf("expected ErrSubSpanMismatch, got: %v", err)
		}
	})

	t.Run("valid buying sub-spans sum correctly", func(t *testing.T) {
		t.Parallel()
		d := BuyingPhaseDetailed{
			SupplierSearchMinutes:   14400, // 10 days
			OrderProcessingMinutes:  14400, // 10 days
			CommunicationLagMinutes: 2880,  // 2 days
			LegalSettlementMinutes:  11520, // 8 days
			TotalMinutes:            43200, // 30 days
		}
		if err := d.ValidateSubSpans(); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("mismatched buying sub-spans return ErrSubSpanMismatch", func(t *testing.T) {
		t.Parallel()
		d := BuyingPhaseDetailed{
			SupplierSearchMinutes:   100,
			OrderProcessingMinutes:  100,
			CommunicationLagMinutes: 100,
			LegalSettlementMinutes:  100,
			TotalMinutes:            450, // 400 != 450
		}
		err := d.ValidateSubSpans()
		if !errors.Is(err, ErrSubSpanMismatch) {
			t.Fatalf("expected ErrSubSpanMismatch, got: %v", err)
		}
	})
}

func TestBuyingPhaseDetailed_ValidateLagBound(t *testing.T) {
	t.Parallel()

	t.Run("lag within bound passes", func(t *testing.T) {
		t.Parallel()
		d := BuyingPhaseDetailed{
			MarketDistanceMeters:    9000000,
			CommunicationLagMinutes: 1440,
		}
		if err := d.ValidateLagBound(1); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("lag exceeds bound returns error", func(t *testing.T) {
		t.Parallel()
		d := BuyingPhaseDetailed{
			MarketDistanceMeters:    100000, // 100 km
			CommunicationLagMinutes: 500,
		}
		// 2 min/km * 100 km = 200; 500 > 200
		if !errors.Is(d.ValidateLagBound(2), ErrLagExceedsMaximum) {
			t.Fatal("expected ErrLagExceedsMaximum")
		}
	})
}

func TestDistanceLagRelation_MaxLagMinutes(t *testing.T) {
	t.Parallel()

	t.Run("London-Bombay pre-telegraph: 58 min/km * 9000 km = 522000 min", func(t *testing.T) {
		t.Parallel()
		r := DistanceLagRelation{
			DistanceMeters:  9000000,
			LagMinutesPerKm: 58,
		}
		got := r.MaxLagMinutes()
		want := int64(522000)
		if got != want {
			t.Fatalf("MaxLagMinutes = %d, want %d", got, want)
		}
	})

	t.Run("London-Manchester post-telephone: 0 min/km * 320 km = 0", func(t *testing.T) {
		t.Parallel()
		r := DistanceLagRelation{
			DistanceMeters:  320000,
			LagMinutesPerKm: 0,
		}
		if r.MaxLagMinutes() != 0 {
			t.Fatal("expected 0 for zero lag rate")
		}
	})
}

func TestCirculationSpeedImprovement_LagReduction(t *testing.T) {
	t.Parallel()

	t.Run("telegraph reduced London-Bombay from 58 to 1 min/km", func(t *testing.T) {
		t.Parallel()
		csi := CirculationSpeedImprovement{
			OldLagMinutesPerKm: 58,
			NewLagMinutesPerKm: 1,
		}
		got := csi.LagReduction()
		want := int64(57)
		if got != want {
			t.Fatalf("LagReduction = %d, want %d", got, want)
		}
	})

	t.Run("zero reduction when no change", func(t *testing.T) {
		t.Parallel()
		csi := CirculationSpeedImprovement{
			OldLagMinutesPerKm: 10,
			NewLagMinutesPerKm: 10,
		}
		if csi.LagReduction() != 0 {
			t.Fatal("expected 0 for no-change improvement")
		}
	})
}

func TestAnnualSurplusPenalty_ComputePenalty(t *testing.T) {
	t.Parallel()

	// Ch. 14 gives only the India circulation time: "four months" out and
	// "another four months" for the return of the money. It gives no annual
	// rates. The magnitudes below are illustrative: if the production period
	// is also eight months, circulation doubles the turnover time, so the
	// turnover number, and with it the annual rate, halves (Vol. II Ch. 16).
	t.Run("illustrative, not from the text: 8-month India circulation on an 8-month production period halves the annual rate", func(t *testing.T) {
		t.Parallel()
		const productionMonths, circulationMonths = 8, 4 + 4
		ideal := int64(10000)
		actual := ideal * productionMonths / (productionMonths + circulationMonths)
		asp := AnnualSurplusPenalty{
			IdealAnnualRateBasisPoints:  ideal,
			ActualAnnualRateBasisPoints: actual,
		}
		if err := asp.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}
		if got, want := asp.ComputePenalty(), int64(5000); got != want {
			t.Fatalf("ComputePenalty = %d, want %d", got, want)
		}
	})

	t.Run("zero circulation time -> zero penalty", func(t *testing.T) {
		t.Parallel()
		asp := AnnualSurplusPenalty{
			IdealAnnualRateBasisPoints:  10000,
			ActualAnnualRateBasisPoints: 10000,
		}
		if err := asp.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}
		if asp.ComputePenalty() != 0 {
			t.Fatal("expected 0 for equal rates")
		}
	})
}

// Ch. 5, cited by the Ch. 14 spec: circulation time "limits ... its time of
// production and hence its process of generating surplus-value". A record in
// which time spent in circulation raises the annual rate contradicts that law
// and is refused, not clamped to a zero penalty.
func TestAnnualSurplusPenalty_Validate_RefusesCirculationRaisingRate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		ideal, actual int64
	}{
		{"actual above ideal", 5000, 7000},
		{"negative ideal", -1, -1},
		{"negative actual", 5000, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			asp := AnnualSurplusPenalty{
				IdealAnnualRateBasisPoints:  tc.ideal,
				ActualAnnualRateBasisPoints: tc.actual,
			}
			if err := asp.Validate(); !errors.Is(err, ErrInvalidAnnualSurplusPenalty) {
				t.Fatalf("Validate = %v, want ErrInvalidAnnualSurplusPenalty", err)
			}
		})
	}
}

func TestNewIDs(t *testing.T) {
	t.Parallel()

	t.Run("NewSellingPhaseDetailedID produces 24-char unique IDs", func(t *testing.T) {
		t.Parallel()
		id := NewSellingPhaseDetailedID()
		if len(string(id)) != 24 {
			t.Fatalf("expected 24 hex chars, got %d: %s", len(string(id)), id)
		}
		if id == NewSellingPhaseDetailedID() {
			t.Fatal("two sequential IDs should not be equal")
		}
	})

	t.Run("NewBuyingPhaseDetailedID is unique", func(t *testing.T) {
		t.Parallel()
		if NewBuyingPhaseDetailedID() == NewBuyingPhaseDetailedID() {
			t.Fatal("expected unique IDs")
		}
	})

	t.Run("NewDistanceLagRelationID is unique", func(t *testing.T) {
		t.Parallel()
		if NewDistanceLagRelationID() == NewDistanceLagRelationID() {
			t.Fatal("expected unique IDs")
		}
	})

	t.Run("NewCirculationSpeedImprovementID is unique", func(t *testing.T) {
		t.Parallel()
		if NewCirculationSpeedImprovementID() == NewCirculationSpeedImprovementID() {
			t.Fatal("expected unique IDs")
		}
	})

	t.Run("NewAnnualSurplusPenaltyID is unique", func(t *testing.T) {
		t.Parallel()
		if NewAnnualSurplusPenaltyID() == NewAnnualSurplusPenaltyID() {
			t.Fatal("expected unique IDs")
		}
	})
}

// TestEnglandIndiaFixture checks Marx's own figures: four months out, four
// months for the money to return, eight months before the capital can again
// function as productive capital.
func TestEnglandIndiaFixture(t *testing.T) {
	t.Parallel()
	sell := SellingPhaseDetailed{TransitMinutes: fourMonthsMinutes, TotalMinutes: fourMonthsMinutes}
	buy := BuyingPhaseDetailed{TransitMinutes: fourMonthsMinutes, TotalMinutes: fourMonthsMinutes}
	for _, err := range []error{sell.ValidateSubSpans(), buy.ValidateSubSpans()} {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	const eightMonths = 240 * 24 * 60
	if got := sell.TotalMinutes + buy.TotalMinutes; got != eightMonths {
		t.Fatalf("circulation time = %d min, want %d (eight months)", got, eightMonths)
	}
	if sell.BuyerSearchMinutes+sell.BargainingMinutes != 0 {
		t.Fatal("Marx assumes the selling time proper is zero: made to order, paid on delivery")
	}
}

// TestDistanceLagTelegraph_Illustrative exercises the lag arithmetic on the
// seed's London–Bombay figures (58 and 1 min/km). These figures are the
// simulation's, not Marx's: Ch. 14 gives no lag per kilometre.
func TestDistanceLagTelegraph_Illustrative(t *testing.T) {
	t.Parallel()

	telegraph := CirculationSpeedImprovement{
		MarketID:           "london-bombay",
		OldLagMinutesPerKm: 58,
		NewLagMinutesPerKm: 1,
		Reason:             ReasonTelegraph,
		EffectiveAt:        time.Date(1870, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	if telegraph.LagReduction() != 57 {
		t.Fatalf("expected telegraph lag reduction of 57 min/km, got %d", telegraph.LagReduction())
	}

	// 9000 km * 58 min/km = 522 000 min pre-telegraph.
	// 9000 km * 1 min/km = 9 000 min post-telegraph.
	pre := DistanceLagRelation{DistanceMeters: 9000000, LagMinutesPerKm: 58}
	post := DistanceLagRelation{DistanceMeters: 9000000, LagMinutesPerKm: 1}

	if pre.MaxLagMinutes() <= post.MaxLagMinutes() {
		t.Fatal("post-telegraph max lag should be less than pre-telegraph")
	}
	ratio := pre.MaxLagMinutes() / post.MaxLagMinutes()
	if ratio != 58 {
		t.Fatalf("expected lag ratio of 58 (pre/post telegraph), got %d", ratio)
	}
}
