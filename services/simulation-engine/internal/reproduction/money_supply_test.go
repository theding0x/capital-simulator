package reproduction_test

import (
	"errors"
	"testing"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/reproduction"
)

// ILLUSTRATIVE fixture. Vol. II Ch. 18 gives no apportionment, no velocity and
// no model economy: the £10,000 stock and its 40/35/20/5 split are the spec's.
// Money is in pence at 240 to the pound, as in seed migration 00137.
const (
	fixtureTotalMoneyPence   = 2_400_000 // £10,000
	fixtureDepIReservePence  = 960_000   // £4,000
	fixtureDepIIReservePence = 840_000   // £3,500
	fixtureWageReservePence  = 480_000   // £2,000
	fixtureIdleHoardPence    = 120_000   // £500
	fixtureMoneyStockPence   = 2_400_000
	fixtureVelocityBP        = 20_000 // 2 turnovers/year in basis points (1 turnover = 10,000 bp)
)

// TestNewMoneySupplyApportionmentID verifies that generated IDs are non-empty
// and distinct (randomness invariant).
func TestNewMoneySupplyApportionmentID(t *testing.T) {
	t.Parallel()
	a := reproduction.NewMoneySupplyApportionmentID()
	b := reproduction.NewMoneySupplyApportionmentID()
	if a == "" {
		t.Fatal("expected non-empty ID")
	}
	if b == "" {
		t.Fatal("expected non-empty second ID")
	}
	if a == b {
		t.Fatal("expected distinct IDs from two separate calls")
	}
}

// TestValidateApportionment verifies that the partition equation
// Total == I + II + Wage + Idle must hold.
func TestValidateApportionment(t *testing.T) {
	t.Parallel()

	t.Run("valid 1865 economy", func(t *testing.T) {
		t.Parallel()
		a := reproduction.MoneySupplyApportionment{
			ID:                    reproduction.NewMoneySupplyApportionmentID(),
			Period:                "1865",
			TotalSocialMoneyPence: fixtureTotalMoneyPence,
			DeptIReservePence:     fixtureDepIReservePence,
			DeptIIReservePence:    fixtureDepIIReservePence,
			WageRotationPence:     fixtureWageReservePence,
			IdleHoardPence:        fixtureIdleHoardPence,
		}
		if err := a.Validate(); err != nil {
			t.Fatalf("expected valid apportionment: %v", err)
		}
	})

	t.Run("sum mismatch returns ErrApportionmentMismatch", func(t *testing.T) {
		t.Parallel()
		// Dept II reduced to £3,000: the parts sum to £9,500, not £10,000.
		a := reproduction.MoneySupplyApportionment{
			ID:                    reproduction.NewMoneySupplyApportionmentID(),
			Period:                "1865",
			TotalSocialMoneyPence: fixtureTotalMoneyPence,
			DeptIReservePence:     fixtureDepIReservePence,
			DeptIIReservePence:    720_000, // deliberately reduced
			WageRotationPence:     fixtureWageReservePence,
			IdleHoardPence:        fixtureIdleHoardPence,
		}
		if err := a.Validate(); err != reproduction.ErrApportionmentMismatch {
			t.Fatalf("expected ErrApportionmentMismatch, got %v", err)
		}
	})

	t.Run("zero total with all zeros is valid", func(t *testing.T) {
		t.Parallel()
		a := reproduction.MoneySupplyApportionment{
			ID:                    reproduction.NewMoneySupplyApportionmentID(),
			Period:                "zero",
			TotalSocialMoneyPence: 0,
			DeptIReservePence:     0,
			DeptIIReservePence:    0,
			WageRotationPence:     0,
			IdleHoardPence:        0,
		}
		if err := a.Validate(); err != nil {
			t.Fatalf("expected zero apportionment to be valid: %v", err)
		}
	})
}

// TestComputeEffectiveCirculatingValue verifies the identity
// effective_circulation = money_stock × velocity.
// Velocity is expressed in basis points where 10,000 bp = 1 turnover/year.
func TestComputeEffectiveCirculatingValue(t *testing.T) {
	t.Parallel()

	t.Run("stock=500000 velocity=20000 → effective=1000000", func(t *testing.T) {
		t.Parallel()
		got := reproduction.ComputeEffectiveCirculatingValue(500_000, 20_000)
		if got != 1_000_000 {
			t.Fatalf("want 1000000, got %d", got)
		}
	})

	t.Run("stock=1000000 velocity=10000 → effective=1000000 (same effective, different decomposition)", func(t *testing.T) {
		t.Parallel()
		got := reproduction.ComputeEffectiveCirculatingValue(1_000_000, 10_000)
		if got != 1_000_000 {
			t.Fatalf("want 1000000, got %d", got)
		}
	})

	t.Run("doubling velocity halves required stock: stock=250000 velocity=40000 → effective=1000000", func(t *testing.T) {
		t.Parallel()
		got := reproduction.ComputeEffectiveCirculatingValue(250_000, 40_000)
		if got != 1_000_000 {
			t.Fatalf("want 1000000, got %d", got)
		}
	})
}

// TestCirculatingMoneyMassEffectiveValue verifies that the EffectiveCirculatingValuePence
// field on a CirculatingMoneyMass equals ComputeEffectiveCirculatingValue of its components.
func TestCirculatingMoneyMassEffectiveValue(t *testing.T) {
	t.Parallel()
	mass := reproduction.CirculatingMoneyMass{
		ID:                          reproduction.NewCirculatingMoneyMassID(),
		Period:                      "1865",
		MoneyStockPence:             fixtureMoneyStockPence,
		VelocityPerYearBasisPoints:  fixtureVelocityBP,
		EffectiveCirculatingValuePence: reproduction.ComputeEffectiveCirculatingValue(
			fixtureMoneyStockPence, fixtureVelocityBP,
		),
	}
	want := reproduction.ComputeEffectiveCirculatingValue(fixtureMoneyStockPence, fixtureVelocityBP)
	if mass.EffectiveCirculatingValuePence != want {
		t.Fatalf("EffectiveCirculatingValuePence: want %d, got %d", want, mass.EffectiveCirculatingValuePence)
	}
	if want != 4_800_000 {
		t.Fatalf("expected effective value 4800000 (£20,000) for 2400000 stock at 2x velocity, got %d", want)
	}
}

// TestWageRotationFundFrequency verifies that WageRotationFund records the
// WageCycleFrequency exactly as supplied (structural field, not derived).
func TestWageRotationFundFrequency(t *testing.T) {
	t.Parallel()

	t.Run("weekly (52 cycles/year)", func(t *testing.T) {
		t.Parallel()
		wrf := reproduction.WageRotationFund{
			ID:                reproduction.NewWageRotationFundID(),
			Period:            "1865",
			FundPence:         fixtureWageReservePence,
			WageCycleFrequency: 52,
		}
		if wrf.WageCycleFrequency != 52 {
			t.Fatalf("WageCycleFrequency: want 52, got %d", wrf.WageCycleFrequency)
		}
	})

	t.Run("monthly (12 cycles/year)", func(t *testing.T) {
		t.Parallel()
		wrf := reproduction.WageRotationFund{
			ID:                reproduction.NewWageRotationFundID(),
			Period:            "1865",
			FundPence:         fixtureWageReservePence,
			WageCycleFrequency: 12,
		}
		if wrf.WageCycleFrequency != 12 {
			t.Fatalf("WageCycleFrequency: want 12, got %d", wrf.WageCycleFrequency)
		}
	})
}

// TestInterDepartmentSettlementValidate checks that a settlement's money flows
// in the direction of its purpose: I(v+s) buys articles of consumption from II,
// and II buys means of production from I for IIc.
func TestInterDepartmentSettlementValidate(t *testing.T) {
	t.Parallel()
	const (
		i  = reproduction.DepartmentI
		ii = reproduction.DepartmentII
	)
	cases := []struct {
		name     string
		from, to reproduction.CapitalDepartment
		purpose  reproduction.InterDepartmentPurpose
		want     error
	}{
		{"I(v+s) to II", i, ii, reproduction.PurposeIVplusStoIIC, nil},
		{"II(c) to I", ii, i, reproduction.PurposeIICtoIForMP, nil},
		{"I to II buying means of production", i, ii, reproduction.PurposeIICtoIForMP, reproduction.ErrInvalidInterDeptPurpose},
		{"II to I buying consumption goods", ii, i, reproduction.PurposeIVplusStoIIC, reproduction.ErrInvalidInterDeptPurpose},
		{"reserve purpose", i, ii, "means_of_production", reproduction.ErrInvalidInterDeptPurpose},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := reproduction.InterDepartmentSettlement{FromDepartment: c.from, ToDepartment: c.to, SettlementPurpose: c.purpose}
			if err := s.Validate(); !errors.Is(err, c.want) {
				t.Fatalf("Validate: got %v, want %v", err, c.want)
			}
		})
	}
}

func TestSettlementPurposeFor(t *testing.T) {
	t.Parallel()
	got := reproduction.SettlementPurposeFor(reproduction.DepartmentI, reproduction.DepartmentII, "means_of_production")
	if got != reproduction.PurposeIVplusStoIIC {
		t.Fatalf("legacy I->II: got %q", got)
	}
	got = reproduction.SettlementPurposeFor(reproduction.DepartmentII, reproduction.DepartmentI, "articles_of_consumption")
	if got != reproduction.PurposeIICtoIForMP {
		t.Fatalf("legacy II->I: got %q", got)
	}
	got = reproduction.SettlementPurposeFor(reproduction.DepartmentI, reproduction.DepartmentII, "wage_payment")
	if got != "wage_payment" {
		t.Fatalf("other values stay as given, got %q", got)
	}
}

// TestCapitalDepartmentConstants verifies the string values of the two
// department constants used as discriminators in inter-department records.
func TestCapitalDepartmentConstants(t *testing.T) {
	t.Parallel()
	if reproduction.DepartmentI != "department_i" {
		t.Fatalf("DepartmentI: want %q, got %q", "department_i", reproduction.DepartmentI)
	}
	if reproduction.DepartmentII != "department_ii" {
		t.Fatalf("DepartmentII: want %q, got %q", "department_ii", reproduction.DepartmentII)
	}
}

// TestReservePurposeConstants verifies all four reserve-purpose string constants.
func TestReservePurposeConstants(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"means_of_production", string(reproduction.PurposeMeansOfProduction), "means_of_production"},
		{"articles_of_consumption", string(reproduction.PurposeArticlesOfConsumption), "articles_of_consumption"},
		{"wage_payment", string(reproduction.PurposeWagePayment), "wage_payment"},
		{"idle_hoard", string(reproduction.PurposeIdleHoard), "idle_hoard"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.got != c.want {
				t.Fatalf("ReservePurpose: want %q, got %q", c.want, c.got)
			}
		})
	}
}

// TestInterDepartmentPurposeConstants verifies both inter-department settlement
// purpose constants against their canonical snake_case wire values.
func TestInterDepartmentPurposeConstants(t *testing.T) {
	t.Parallel()
	if string(reproduction.PurposeMeansOfProduction) != "means_of_production" {
		t.Fatalf("PurposeMeansOfProduction: want %q, got %q",
			"means_of_production", string(reproduction.PurposeMeansOfProduction))
	}
	if string(reproduction.PurposeArticlesOfConsumption) != "articles_of_consumption" {
		t.Fatalf("PurposeArticlesOfConsumption: want %q, got %q",
			"articles_of_consumption", string(reproduction.PurposeArticlesOfConsumption))
	}
}

// --- WageRotationFund.TurnoverPerYearBasisPoints (FIX 4) --------------------

// TestWageRotationFundTurnoverBasisPoints verifies that TurnoverPerYearBasisPoints
// returns WageCycleFrequency × 10000: weekly (52→520000) and monthly (12→120000).
// A faster cycle must yield a strictly higher basis-point value.
func TestWageRotationFundTurnoverBasisPoints(t *testing.T) {
	t.Parallel()

	t.Run("weekly 52 cycles → 520000 bp", func(t *testing.T) {
		t.Parallel()
		wrf := reproduction.WageRotationFund{
			ID:                 reproduction.NewWageRotationFundID(),
			Period:             "1865",
			FundPence:          fixtureWageReservePence,
			WageCycleFrequency: 52,
		}
		want := int64(520_000)
		if got := wrf.TurnoverPerYearBasisPoints(); got != want {
			t.Fatalf("weekly TurnoverPerYearBasisPoints: want %d, got %d", want, got)
		}
	})

	t.Run("monthly 12 cycles → 120000 bp", func(t *testing.T) {
		t.Parallel()
		wrf := reproduction.WageRotationFund{
			ID:                 reproduction.NewWageRotationFundID(),
			Period:             "1865",
			FundPence:          fixtureWageReservePence,
			WageCycleFrequency: 12,
		}
		want := int64(120_000)
		if got := wrf.TurnoverPerYearBasisPoints(); got != want {
			t.Fatalf("monthly TurnoverPerYearBasisPoints: want %d, got %d", want, got)
		}
	})

	t.Run("faster cycle yields higher basis-point value", func(t *testing.T) {
		t.Parallel()
		weekly := reproduction.WageRotationFund{
			ID:                 reproduction.NewWageRotationFundID(),
			Period:             "1865",
			FundPence:          fixtureWageReservePence,
			WageCycleFrequency: 52,
		}
		monthly := reproduction.WageRotationFund{
			ID:                 reproduction.NewWageRotationFundID(),
			Period:             "1865",
			FundPence:          fixtureWageReservePence,
			WageCycleFrequency: 12,
		}
		if weekly.TurnoverPerYearBasisPoints() <= monthly.TurnoverPerYearBasisPoints() {
			t.Fatalf("expected weekly (%d bp) > monthly (%d bp)",
				weekly.TurnoverPerYearBasisPoints(), monthly.TurnoverPerYearBasisPoints())
		}
	})
}
