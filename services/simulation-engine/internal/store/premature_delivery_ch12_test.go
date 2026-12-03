package store

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"

	wp "github.com/theding0x/capital-simulator/services/simulation-engine/internal/workperiod"
)

const (
	prematureSeed     = "migrations/00078_v2_ch12_premature_delivery_seed.sql"
	prematureSchema   = "migrations/00077_v2_ch12_premature_delivery.sql"
	prematureCalfID   = "5eed000000000000001250"
	prematureSlaughID = "5eed000000000000001251"
	cattleFloor00045  = 1095
)

func cornConstraint(t *testing.T, m *Memory) {
	t.Helper()
	if _, err := m.CreateNaturalConstraint(context.Background(), wp.NaturalWorkingPeriodConstraint{
		CommodityID: "corn", MinWorkingDays: 280, Reason: "annual crop cycle",
	}); err != nil {
		t.Fatalf("CreateNaturalConstraint: %v", err)
	}
}

func cornWP(days, discount int64) wp.WorkingPeriod {
	return wp.WorkingPeriod{
		IndustrialCapitalID: "corn-farm-ic", CommodityID: "corn", WorkingDayCount: days,
		Mode: wp.ModeConnected, WorkingDayLengthMinutes: 600,
		PrematureDeliveryDiscountBasisPoints: discount,
	}
}

// The spec fixture: corn at 100 days against a 280-day floor is refused with a
// typed error naming the floor.
func TestMemory_CreateWorkingPeriod_PrematureRefused(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	cornConstraint(t, m)
	_, err := m.CreateWorkingPeriod(context.Background(), cornWP(100, 0))
	if !errors.Is(err, wp.ErrPrematureDelivery) {
		t.Fatalf("err = %v, want ErrPrematureDelivery", err)
	}
	var pd *wp.PrematureDeliveryError
	if !errors.As(err, &pd) || pd.MinWorkingDays != 280 || pd.WorkingDayCount != 100 {
		t.Errorf("err = %#v, want *PrematureDeliveryError 100/280", err)
	}
}

// "Premature delivery is admissible but the produced commodity carries a
// PrematureDeliveryDiscountBasisPoints adjustment to its realised price."
func TestMemory_CreateWorkingPeriod_PrematureAdmittedRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	m := NewMemory()
	cornConstraint(t, m)
	created, err := m.CreateWorkingPeriod(ctx, cornWP(100, 6429))
	if err != nil {
		t.Fatalf("CreateWorkingPeriod: %v", err)
	}
	got, err := m.GetWorkingPeriod(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetWorkingPeriod: %v", err)
	}
	if got.PrematureDeliveryDiscountBasisPoints != 6429 || !got.IsPremature() {
		t.Errorf("discount = %d, want 6429 and premature", got.PrematureDeliveryDiscountBasisPoints)
	}
}

func TestMemory_CreateWorkingPeriod_DiscountWithoutPrematurity(t *testing.T) {
	t.Parallel()
	m := NewMemory()
	cornConstraint(t, m)
	for _, w := range []wp.WorkingPeriod{
		cornWP(280, 100), // at the floor
		{IndustrialCapitalID: "mill", CommodityID: "yarn", WorkingDayCount: 7, Mode: wp.ModeDiscrete, WorkingDayLengthMinutes: 600, PrematureDeliveryDiscountBasisPoints: 100}, // no floor
	} {
		if _, err := m.CreateWorkingPeriod(context.Background(), w); !errors.Is(err, wp.ErrPrematureDiscountInvalid) {
			t.Errorf("%s/%d: err = %v, want ErrPrematureDiscountInvalid", w.CommodityID, w.WorkingDayCount, err)
		}
	}
}

var prematureWPRow = regexp.MustCompile(`\('(5eed\d+)', '([^']+)', '([^']+)', (\d+), '(\w+)', (\d+), '[^']+', (\d+)\)`)

// 00078 seeds the dairy calf: a 10-day cattle period admitted below the
// 1095-day floor at the proportional discount, and an interruption that never
// resumes. The seeded rows must pass the same rules the store enforces.
func TestMigration00078_V2Ch12PrematureDeliverySeed(t *testing.T) {
	t.Parallel()
	raw := ch12Read(t, prematureSeed)
	up, down, ok := strings.Cut(raw, "-- +goose Down")
	if !ok {
		t.Fatal("no -- +goose Down")
	}

	m := prematureWPRow.FindStringSubmatch(ch12Values(t, up, "working_periods"))
	if m == nil {
		t.Fatal("no working_periods row")
	}
	if m[1] != prematureCalfID || m[3] != "cattle" || m[5] != "connected" {
		t.Errorf("row = %v, want the connected cattle calf %s", m[1:], prematureCalfID)
	}
	calf := wp.WorkingPeriod{
		IndustrialCapitalID: m[2], CommodityID: m[3], WorkingDayCount: ch12Atoi(t, m[4]),
		Mode: wp.WorkingPeriodMode(m[5]), WorkingDayLengthMinutes: ch12Atoi(t, m[6]),
		PrematureDeliveryDiscountBasisPoints: ch12Atoi(t, m[7]),
	}
	if want := wp.ProportionalPrematureDiscountBP(calf.WorkingDayCount, cattleFloor00045); calf.PrematureDeliveryDiscountBasisPoints != want {
		t.Errorf("discount = %d, want the proportional default %d", calf.PrematureDeliveryDiscountBasisPoints, want)
	}
	if err := calf.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
	if err := wp.CheckNaturalFloor(calf, cattleFloor00045); err != nil {
		t.Errorf("CheckNaturalFloor: %v, want admitted", err)
	}
	// The cattle floor the seed relies on is the one 00045 inserts.
	if !strings.Contains(ch12Read(t, "migrations/00045_v2_ch12_seed.sql"), "'5eed000000000000001211', 'cattle',         1095") {
		t.Error("00045 no longer seeds cattle at 1095 days")
	}

	intr := ch12Values(t, up, "working_period_interruptions")
	if !strings.Contains(intr, "'"+prematureSlaughID+"', '"+prematureCalfID+"'") || !strings.Contains(intr, "NULL") {
		t.Errorf("interruption = %s, want %s on the calf with resumed_at NULL", intr, prematureSlaughID)
	}

	// Seed IDs carry the prefix, are unique, and Down deletes exactly them.
	ids := regexp.MustCompile(`5eed[0-9a-f]{18}`).FindAllString(ch12SQLOnly(up), -1)
	seen := map[string]bool{}
	for _, id := range ids {
		if !strings.HasPrefix(id, "5eed0000000000000012") {
			t.Errorf("id %s lacks the ch12 seed prefix", id)
		}
		seen[id] = true
	}
	for _, id := range []string{prematureCalfID, prematureSlaughID} {
		if !seen[id] {
			t.Errorf("Up does not insert %s", id)
		}
		if !strings.Contains(down, "WHERE id = '"+id+"'") {
			t.Errorf("Down does not delete %s by id", id)
		}
	}
	if strings.Count(down, "DELETE FROM") != 2 {
		t.Errorf("Down has %d DELETEs, want 2", strings.Count(down, "DELETE FROM"))
	}
	if !strings.Contains(down, "DELETE FROM working_period_interruptions") ||
		strings.Index(down, "working_period_interruptions") > strings.Index(down, "DELETE FROM working_periods") {
		t.Error("Down must delete the interruption before its period")
	}

	schema := ch12Read(t, prematureSchema)
	if !strings.Contains(schema, "ADD COLUMN premature_delivery_discount_basis_points BIGINT NOT NULL DEFAULT 0") ||
		!strings.Contains(schema, "DROP COLUMN premature_delivery_discount_basis_points") {
		t.Error("00077 must add the discount column with DEFAULT 0 and drop it on Down")
	}
	if !strings.Contains(schema, "CHECK (premature_delivery_discount_basis_points >= 0 AND premature_delivery_discount_basis_points < 10000)") ||
		!strings.Contains(schema, "DROP CHECK chk_wp_premature_discount_bp") {
		t.Error("00077 must bound the discount to [0, 10000) as Validate does, and drop the CHECK on Down")
	}
}
