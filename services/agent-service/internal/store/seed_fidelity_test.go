package store

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// 00032 corrects the Ch.7 spinning seed to the 12-hour means (issue #450):
// 20 lbs cotton, spindle wear 480, advanced capital 3,240 min (27s).
func TestMigration00032_Ch7SeedFidelity(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00032_v1_ch07_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, want := range []string{`"quantity":20`, `"wear_per_run":480`, "product_quantity = 20", "money_capital = 3240"} {
		if !strings.Contains(up, want) {
			t.Errorf("Up missing %q", want)
		}
	}
	for _, want := range []string{`"quantity":10`, `"wear_per_run":240`, "product_quantity = 10", "money_capital = 1800"} {
		if !strings.Contains(down, want) {
			t.Errorf("Down missing %q", want)
		}
	}
}

// 00033 corrects the 1847 Ten Hours' seed to 6h necessary + 4h surplus
// (issue #450): a 600-minute day, matching the Factory Act's limit.
func TestMigration00033_Ch10TenHoursSeed(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00033_v1_ch10_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	if !strings.Contains(up, "necessary_labour_minutes = 360, surplus_labour_minutes = 240") {
		t.Error("Up must set the 1847 day to 360 + 240 minutes")
	}
	if !strings.Contains(down, "necessary_labour_minutes = 300, surplus_labour_minutes = 300") {
		t.Error("Down must restore 300 + 300 minutes")
	}
}

// The seeded 1847 Ten Hours' day must satisfy the limit the FactoryAct type
// derives for young persons (Capital Vol. I Ch. 10 §6). The stored row cannot
// carry this check itself: the working_days schema holds no constraint column,
// so nothing in SQL ties the seeded 600-minute day (6 h necessary + 4 h
// surplus) to the Act. This test reads the seed's own numbers and ties them to
// the limit derived from the type: the day is admitted, and one more minute of
// surplus is not.
func TestMigration00033_TenHoursSeedSatisfiesFactoryAct1847(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00033_v1_ch10_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, _, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	// Pin the 1847 row's id so the test cannot pick up another UPDATE.
	re := regexp.MustCompile(`necessary_labour_minutes\s*=\s*(\d+),\s*surplus_labour_minutes\s*=\s*(\d+)\s*WHERE id = '5eed00000000000000100004'`)
	m := re.FindStringSubmatch(up)
	if m == nil {
		t.Fatalf("Up has no necessary/surplus assignment for the 1847 row 5eed00000000000000100004:\n%s", up)
	}
	necessary, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		t.Fatalf("parse necessary_labour_minutes %q: %v", m[1], err)
	}
	surplus, err := strconv.ParseInt(m[2], 10, 64)
	if err != nil {
		t.Fatalf("parse surplus_labour_minutes %q: %v", m[2], err)
	}
	day := agent.WorkingDay{
		NecessaryLabourMinutes: agent.NecessaryLabourMinutes(necessary),
		SurplusLabourMinutes:   agent.SurplusLabourMinutes(surplus),
	}
	act1847 := agent.FactoryAct{Year: 1847, ChildLimitMinutes: 390, YoungPersonLimitMinutes: 600}
	c, err := act1847.Constraint(agent.AgeBandYoungPerson)
	if err != nil {
		t.Fatalf("derive 1847 young-person constraint: %v", err)
	}
	if err := agent.ValidateConstraint(day, c); err != nil {
		t.Errorf("seeded day (%d + %d min) vs %q limit %d = %v, want nil",
			necessary, surplus, c.Label, c.StatutoryLimitMinutes, err)
	}
	day.SurplusLabourMinutes++
	if err := agent.ValidateConstraint(day, c); !errors.Is(err, agent.ErrWorkingDayExceedsStatutoryLimit) {
		t.Errorf("seeded day plus one minute of surplus = %v, want ErrWorkingDayExceedsStatutoryLimit", err)
	}
}

// 00034 renames the Ch.13 twelve-man seed to Marx's twelve masons (issue #450)
// and must roll back to 00011's Arkwright spinning floor.
func TestMigration00034_Ch13TwelveMasonsSeed(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00034_v1_ch13_seed_fidelity.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, want := range []string{"name = 'Twelve Masons'", "name = 'Mason 01'", "name = 'Mason 10'"} {
		if !strings.Contains(up, want) {
			t.Errorf("Up missing %q", want)
		}
	}
	for _, want := range []string{"name = 'Arkwright Spinning Floor'", "name = 'Spinner 01'", "name = 'Richard Arkwright'"} {
		if !strings.Contains(down, want) {
			t.Errorf("Down missing %q", want)
		}
	}
	if strings.Count(up, "UPDATE") != strings.Count(down, "UPDATE") {
		t.Errorf("Up has %d UPDATEs but Down has %d", strings.Count(up, "UPDATE"), strings.Count(down, "UPDATE"))
	}
}

// 00037 restates the Ch. 19 wage form and the Ch. 20 sessions in minutes
// (issue #526): 00026/00027 renamed the hours columns without converting the
// seeded 12 and 15. Every seeded id must be touched in Up and reversed in
// Down, and only while the stored value is still in hours, so re-running
// against a corrected row is a no-op.
func TestMigration00037_Ch19Ch20SeedMinutes(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00037_v1_ch19_ch20_seed_minutes.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, want := range []string{
		"id = '5eed000000000000001900f1' AND working_day_minutes = 12",
		"id = '5eed000000000000002000f1' AND working_day_minutes = 12",
		"id = '5eed000000000000002000f2' AND working_day_minutes = 15",
		"working_day_minutes * 60",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("Up missing %q", want)
		}
	}
	for _, want := range []string{
		"id = '5eed000000000000001900f1' AND working_day_minutes = 720",
		"id = '5eed000000000000002000f1' AND working_day_minutes = 720",
		"id = '5eed000000000000002000f2' AND working_day_minutes = 900",
		"working_day_minutes / 60",
	} {
		if !strings.Contains(down, want) {
			t.Errorf("Down missing %q", want)
		}
	}
	// The corrected Ch. 19 form satisfies the new rule (necessary ≤ day).
	wf := agent.WageForm{
		AgentID:          "5eed000000000000001900ff",
		Wage:             agent.Wage{DailyPence: 36, WorkingDayMinutes: 12 * 60},
		LabourPowerValue: agent.WageLabourValue{DailyPence: 36, NecessaryMinutes: 360},
	}
	if err := wf.Validate(); err != nil {
		t.Fatalf("restated Ch. 19 seed fails Validate: %v", err)
	}
}

// Migration 00040 (#526, R-e254b1) reworks the seeded DE row on Redgrave's
// Oldenburg mill; each step is guarded on the seeded value it replaces.
func TestMigration00040_Ch22OldenburgSeed(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00040_v1_ch22_oldenburg_seed.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, want := range []string{
		"SET working_day_minutes = 870 WHERE country_code = 'DE' AND working_day_minutes = 720",
		"SET factor = 0.6 WHERE country_code = 'DE' AND factor = 1.0",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("Up missing %q", want)
		}
	}
	for _, want := range []string{
		"SET factor = 1.0 WHERE country_code = 'DE' AND factor = 0.6",
		"SET working_day_minutes = 720 WHERE country_code = 'DE' AND working_day_minutes = 870",
	} {
		if !strings.Contains(down, want) {
			t.Errorf("Down missing %q", want)
		}
	}
}

// Migration 00043 (#526, R-cef4a9, R-842658) gives Mary the basket her 360
// minutes come from, Marx's "6 hours of social labour" for the average day,
// and 00044 backfills purchases with their seller's value.
func TestMigration00043_Ch6BasketAndSellerValue(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00043_v1_ch06_seed_basket_and_value.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	var basket agent.SubsistenceBasket
	start := strings.Index(up, "'[")
	end := strings.Index(up, "]'")
	if start < 0 || end < 0 {
		t.Fatal("Up has no basket literal")
	}
	if err := json.Unmarshal([]byte(up[start+1:end+1]), &basket); err != nil {
		t.Fatalf("basket literal: %v", err)
	}
	if got := (agent.LabourPowerValue{Basket: basket}).DailyValue(); got != 360 {
		t.Errorf("basket SNLT = %d, want 360 (6 hours)", got)
	}
	if !strings.Contains(up, "WHERE id = '5eed00000000000000060001' AND labour_power_value_minutes = 360") {
		t.Error("Up must update only Mary's seeded row")
	}
	backfill, err := migrationsFS.ReadFile("migrations/00044_v1_ch06_purchase_seller_value_backfill.sql")
	if err != nil {
		t.Fatalf("read backfill migration: %v", err)
	}
	for _, want := range []string{
		"SET p.seller_value_minutes = w.labour_power_value_minutes",
		"WHERE p.seller_value_minutes = 0",
	} {
		if !strings.Contains(string(backfill), want) {
			t.Errorf("00044 missing %q", want)
		}
	}
	if !strings.Contains(down, "subsistence_basket_json = NULL") || !strings.Contains(down, "'5eed00000000000000060001'") {
		t.Error("Down must clear only Mary's basket")
	}
}

// Migration 00045 (#526, R-486fd9) gives every worker still without a basket
// a one-item basket equal to its stored value, so no row is left that
// Worker.Validate would refuse; the Ch. 19 seed worker gets Marx's item.
func TestMigration00045_BasketBackfill(t *testing.T) {
	t.Parallel()
	raw, err := migrationsFS.ReadFile("migrations/00045_v1_ch06_basket_backfill.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	up, down, ok := strings.Cut(string(raw), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	for _, want := range []string{
		"'snlt_minutes', labour_power_value_minutes",
		"'essential', CAST('true' AS JSON)",
		"WHERE id = '5eed000000000000001900ff'\n      AND labour_power_value_minutes = 360",
		"'means of subsistence for the average day'",
		"WHERE subsistence_basket_json IS NULL OR JSON_LENGTH(subsistence_basket_json) = 0;",
	} {
		if !strings.Contains(up, want) {
			t.Errorf("Up missing %q", want)
		}
	}
	if strings.Contains(up, "SET labour_power_value_minutes") {
		t.Error("Up must not change any worker's value")
	}
	if !strings.Contains(down, "'means of subsistence (carried over, not itemised)'") ||
		!strings.Contains(down, "WHERE id = '5eed000000000000001900ff'") {
		t.Error("Down must clear only the rows Up filled")
	}
}
