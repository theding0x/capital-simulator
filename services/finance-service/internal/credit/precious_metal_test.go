package credit

import (
	"strings"
	"testing"
)

// ── Ch. 35 fixtures ───────────────────────────────────────────────────────────
//
// Provenance (R-6cf2f9, R-9ea2ab). From the text: the metal reserve of the Bank
// of England on 1 January 1847 (£15,066,691) and on 5 March 1847 (£11,595,535);
// the Hamburg rate 13.10 falling to 13.9¼ against the par of 13 marks banco
// 10.5 shillings; the legal maximum of £14,475,000 and the £488,830 above it in
// November 1857; and the India figures of 1855 (balance in India's favour
// £2,250,000, drafts £3,250,000, surplus £1,000,000). ILLUSTRATIVE, not in the
// text: the £8,000,000 reserve of November 1857, the £14m "baseline" (the £14m is
// the fiduciary limit, not a gold stock), the -150 bp deviation, the
// balance-of-payments figures of 5,000,000 and 3,000,000 and the 200,000,000
// gold flow. All identifiers carry the ch35 prefix to avoid collisions with
// ch34/ch33/ch32/… fixtures in the shared package.

// ch35FixtureBoE1857 returns an ILLUSTRATIVE GoldReserve for the BoE crisis
// fixture; Ch. 35 gives no metal reserve for November 1857.
func ch35FixtureBoE1857(t *testing.T) GoldReserve {
	t.Helper()
	g, err := NewGoldReserve("BoE Nov 1857", 800_000_000, "Bank of England gold reserve during the 1857 crisis.")
	if err != nil {
		t.Fatalf("ch35FixtureBoE1857: %v", err)
	}
	return g
}

// ch35FixtureLondonHamburg1847 returns an ILLUSTRATIVE RateOfExchange for the
// London-Hamburg 1847 adverse rate: −150 basis points below par. Marx's own
// quotations are in TestExchangeRate_Hamburg1847.
func ch35FixtureLondonHamburg1847() RateOfExchange {
	return NewRateOfExchange("London-Hamburg 1847", -150, "Adverse balance from corn imports.")
}

// ── WorldMoneyFunction.IsValid ────────────────────────────────────────────────

func TestCh35WorldMoneyFunction_IsValid_ValidValues(t *testing.T) {
	t.Parallel()
	cases := []struct {
		f    WorldMoneyFunction
		name string
	}{
		{FunctionWorldMoney, "FunctionWorldMoney (1)"},
		{FunctionReserveFund, "FunctionReserveFund (2)"},
		{FunctionAdjustment, "FunctionAdjustment (3)"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if !tc.f.IsValid() {
				t.Errorf("IsValid() = false, want true for %s", tc.name)
			}
		})
	}
}

func TestCh35WorldMoneyFunction_IsValid_InvalidValues(t *testing.T) {
	t.Parallel()
	cases := []struct {
		f    WorldMoneyFunction
		name string
	}{
		{WorldMoneyFunction(0), "zero"},
		{WorldMoneyFunction(4), "four"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.f.IsValid() {
				t.Errorf("IsValid() = true, want false for %d", int(tc.f))
			}
		})
	}
}

// ── GoldFlowDirection.IsValid ─────────────────────────────────────────────────

func TestCh35GoldFlowDirection_IsValid_ValidValues(t *testing.T) {
	t.Parallel()
	cases := []struct {
		d    GoldFlowDirection
		name string
	}{
		{FlowInward, "FlowInward (1)"},
		{FlowOutward, "FlowOutward (2)"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if !tc.d.IsValid() {
				t.Errorf("IsValid() = false, want true for %s", tc.name)
			}
		})
	}
}

func TestCh35GoldFlowDirection_IsValid_InvalidValues(t *testing.T) {
	t.Parallel()
	cases := []struct {
		d    GoldFlowDirection
		name string
	}{
		{GoldFlowDirection(0), "zero"},
		{GoldFlowDirection(3), "three"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.d.IsValid() {
				t.Errorf("IsValid() = true, want false for %d", int(tc.d))
			}
		})
	}
}

// ── NewGoldReserve ────────────────────────────────────────────────────────────

func TestCh35NewGoldReserve_BoE1857_Ok(t *testing.T) {
	t.Parallel()
	g, err := NewGoldReserve("BoE Nov 1857", 800_000_000, "Crisis fixture.")
	if err != nil {
		t.Fatalf("amount=800000000 must be allowed: %v", err)
	}
	if g.Amount != 800_000_000 {
		t.Errorf("Amount: got %d, want 800000000", g.Amount)
	}
	// ID and CreatedAt are assigned by the store, not the constructor.
	if !g.ID.IsZero() {
		t.Error("ID must be zero before store persists")
	}
	if !g.CreatedAt.IsZero() {
		t.Error("CreatedAt must be zero before store persists")
	}
}

func TestCh35NewGoldReserve_ZeroAmount_Ok(t *testing.T) {
	t.Parallel()
	g, err := NewGoldReserve("empty reserve", 0, "")
	if err != nil {
		t.Fatalf("amount=0 must be allowed: %v", err)
	}
	if g.Amount != 0 {
		t.Errorf("Amount: got %d, want 0", g.Amount)
	}
}

func TestCh35NewGoldReserve_NegativeAmount_Errors(t *testing.T) {
	t.Parallel()
	if _, err := NewGoldReserve("bad", -1, ""); err != ErrNegativeGoldReserveAmount {
		t.Errorf("amount=-1: got %v, want ErrNegativeGoldReserveAmount", err)
	}
}

// ── NewRateOfExchange ─────────────────────────────────────────────────────────

func TestCh35NewRateOfExchange_NegativeDeviation_Ok(t *testing.T) {
	t.Parallel()
	// London-Hamburg 1847: adverse balance → −150 bp below par.
	re := NewRateOfExchange("London-Hamburg 1847", -150, "Adverse balance from corn imports.")
	if re.DeviationBP != -150 {
		t.Errorf("DeviationBP: got %d, want -150", re.DeviationBP)
	}
}

func TestCh35NewRateOfExchange_PositiveDeviation_Ok(t *testing.T) {
	t.Parallel()
	re := NewRateOfExchange("favourable rate", 200, "Favourable balance of payments.")
	if re.DeviationBP != 200 {
		t.Errorf("DeviationBP: got %d, want 200", re.DeviationBP)
	}
}

func TestCh35NewRateOfExchange_ZeroDeviation_Ok(t *testing.T) {
	t.Parallel()
	re := NewRateOfExchange("at par", 0, "")
	if re.DeviationBP != 0 {
		t.Errorf("DeviationBP: got %d, want 0", re.DeviationBP)
	}
}

// ── Fixtures from the text ────────────────────────────────────────────────────

// Metal reserve of the Bank of England: £15,066,691 on 1 January 1847, fallen to
// £11,595,535 on 5 March 1847 (decimal pence).
func TestGoldReserve_1847_FallsFifteenToElevenPointSix(t *testing.T) {
	t.Parallel()
	jan, err := NewGoldReserve("BoE metal reserve 1 Jan 1847", 1_506_669_100, "£15,066,691")
	if err != nil {
		t.Fatalf("NewGoldReserve jan: %v", err)
	}
	mar, err := NewGoldReserve("BoE metal reserve 5 Mar 1847", 1_159_553_500, "£11,595,535")
	if err != nil {
		t.Fatalf("NewGoldReserve mar: %v", err)
	}
	if got := jan.Amount - mar.Amount; got != 347_115_600 {
		t.Errorf("fall: got %d, want 347115600 (£3,471,156)", got)
	}
}

// Hamburg against the par of 13 marks banco 10.5 shillings (Ch. 35): 13.10 on
// 1 January 1847, 13.9¼ on 5 March. A mark banco is taken as 16 shillings (not
// stated in the text), so in quarter-shillings the par is 874, the first quote
// 872 and the second 869; the deviations are -23 and -57 bp.
func TestExchangeRate_Hamburg1847(t *testing.T) {
	t.Parallel()
	const par = 13*64 + 42 // 13 marks banco 10.5 shillings, in quarter-shillings
	dev := func(quote int64) int64 { return roundHalfUpSigned((quote-par)*10_000, par) }
	jan := NewRateOfExchange("London-Hamburg 1 Jan 1847 (13.10)", dev(13*64+40), "")
	mar := NewRateOfExchange("London-Hamburg 5 Mar 1847 (13.9¼)", dev(13*64+37), "")
	if jan.DeviationBP != -23 || mar.DeviationBP != -57 {
		t.Errorf("deviations: got %d and %d bp, want -23 and -57", jan.DeviationBP, mar.DeviationBP)
	}
	if mar.DeviationBP >= jan.DeviationBP {
		t.Error("the rate must have moved further against England between January and March")
	}
}

// roundHalfUpSigned divides n by d (d > 0), rounding half away from zero.
func roundHalfUpSigned(n, d int64) int64 {
	if n < 0 {
		return -((-n + d/2) / d)
	}
	return (n + d/2) / d
}

// Ch. 35: the East India drafts are a tribute levied on India. In 1855 the
// balance in India's favour (£2,250,000) was more than liquidated by
// £3,250,000 of drafts, leaving £1,000,000 of surplus; tribute for which no
// equivalent is returned does not affect the rates of exchange.
func TestPreciousMetal_IndiaTribute1855_DoesNotMoveExchange(t *testing.T) {
	t.Parallel()
	const tradeInIndiasFavour, drafts = 225_000_000, 325_000_000
	b := NewBalanceOfPayments(drafts-tradeInIndiasFavour, "India House drafts exceed the balance in India's favour")
	if b.NetBalance != 100_000_000 || !b.Favourable {
		t.Errorf("surplus: got %d favourable=%v, want 100000000 and true", b.NetBalance, b.Favourable)
	}
	re := NewRateOfExchange("London-India 1855: tribute offsets India's trade surplus", 0, "tribute does not move the rate")
	if re.DeviationBP != 0 {
		t.Errorf("DeviationBP: got %d, want 0", re.DeviationBP)
	}
}

// ── NewBalanceOfPayments ──────────────────────────────────────────────────────

func TestCh35NewBalanceOfPayments_NegativeNet_Unfavourable(t *testing.T) {
	t.Parallel()
	// Adverse balance: net deficit → Favourable==false.
	b := NewBalanceOfPayments(-5_000_000, "1847 corn-import deficit.")
	if b.Favourable {
		t.Error("Favourable: got true, want false for negative NetBalance")
	}
	if b.NetBalance != -5_000_000 {
		t.Errorf("NetBalance: got %d, want -5000000", b.NetBalance)
	}
	if b.Favourable != (b.NetBalance > 0) {
		t.Errorf("Favourable invariant violated: Favourable=%v but NetBalance=%d", b.Favourable, b.NetBalance)
	}
}

func TestCh35NewBalanceOfPayments_PositiveNet_Favourable(t *testing.T) {
	t.Parallel()
	// Surplus balance: net credit → Favourable==true.
	b := NewBalanceOfPayments(3_000_000, "Export surplus.")
	if !b.Favourable {
		t.Error("Favourable: got false, want true for positive NetBalance")
	}
	if b.NetBalance != 3_000_000 {
		t.Errorf("NetBalance: got %d, want 3000000", b.NetBalance)
	}
	if b.Favourable != (b.NetBalance > 0) {
		t.Errorf("Favourable invariant violated: Favourable=%v but NetBalance=%d", b.Favourable, b.NetBalance)
	}
}

func TestCh35NewBalanceOfPayments_ZeroNet_Unfavourable(t *testing.T) {
	t.Parallel()
	// Zero is not strictly positive — Favourable must be false.
	b := NewBalanceOfPayments(0, "balanced payments")
	if b.Favourable {
		t.Error("Favourable: got true, want false for zero NetBalance (strict >0 required)")
	}
	if b.Favourable != (b.NetBalance > 0) {
		t.Errorf("Favourable invariant violated: Favourable=%v but NetBalance=%d", b.Favourable, b.NetBalance)
	}
}

// ── NewGoldFlow ───────────────────────────────────────────────────────────────

func TestCh35NewGoldFlow_Outward_Ok(t *testing.T) {
	t.Parallel()
	// Adverse balance drains gold outward.
	gf, err := NewGoldFlow(FlowOutward, 200_000_000, "1847 gold drain to Hamburg.")
	if err != nil {
		t.Fatalf("FlowOutward, amount=200000000 must be allowed: %v", err)
	}
	if gf.Direction != FlowOutward {
		t.Errorf("Direction: got %d, want FlowOutward (%d)", gf.Direction, FlowOutward)
	}
	if gf.Amount != 200_000_000 {
		t.Errorf("Amount: got %d, want 200000000", gf.Amount)
	}
}

func TestCh35NewGoldFlow_InwardZeroAmount_Ok(t *testing.T) {
	t.Parallel()
	gf, err := NewGoldFlow(FlowInward, 0, "no movement")
	if err != nil {
		t.Fatalf("FlowInward, amount=0 must be allowed: %v", err)
	}
	if gf.Amount != 0 {
		t.Errorf("Amount: got %d, want 0", gf.Amount)
	}
}

func TestCh35NewGoldFlow_NegativeAmount_Errors(t *testing.T) {
	t.Parallel()
	if _, err := NewGoldFlow(FlowOutward, -1, ""); err != ErrNegativeGoldFlowAmount {
		t.Errorf("amount=-1: got %v, want ErrNegativeGoldFlowAmount", err)
	}
}

func TestCh35NewGoldFlow_InvalidDirection_Errors(t *testing.T) {
	t.Parallel()
	if _, err := NewGoldFlow(GoldFlowDirection(0), 100, ""); err != ErrInvalidGoldFlowDirection {
		t.Errorf("direction=0: got %v, want ErrInvalidGoldFlowDirection", err)
	}
}

// ── ID format and uniqueness ──────────────────────────────────────────────────

func TestCh35NewGoldReserveID_Format(t *testing.T) {
	t.Parallel()
	id := NewGoldReserveID()
	if len(string(id)) != 24 {
		t.Errorf("GoldReserveID length: got %d, want 24 hex chars", len(string(id)))
	}
	if id.IsZero() {
		t.Error("fresh GoldReserveID must not be zero")
	}
}

func TestCh35NewGoldReserveID_Unique(t *testing.T) {
	t.Parallel()
	a := NewGoldReserveID()
	b := NewGoldReserveID()
	if a == b {
		t.Error("two GoldReserveIDs must not be equal")
	}
}

func TestCh35GoldReserveID_IsZero(t *testing.T) {
	t.Parallel()
	var id GoldReserveID
	if !id.IsZero() {
		t.Error("zero-value GoldReserveID must report IsZero==true")
	}
}

func TestCh35NewRateOfExchangeID_Format(t *testing.T) {
	t.Parallel()
	id := NewRateOfExchangeID()
	if len(string(id)) != 24 {
		t.Errorf("RateOfExchangeID length: got %d, want 24 hex chars", len(string(id)))
	}
	if id.IsZero() {
		t.Error("fresh RateOfExchangeID must not be zero")
	}
}

func TestCh35NewRateOfExchangeID_Unique(t *testing.T) {
	t.Parallel()
	a := NewRateOfExchangeID()
	b := NewRateOfExchangeID()
	if a == b {
		t.Error("two RateOfExchangeIDs must not be equal")
	}
}

func TestCh35RateOfExchangeID_IsZero(t *testing.T) {
	t.Parallel()
	var id RateOfExchangeID
	if !id.IsZero() {
		t.Error("zero-value RateOfExchangeID must report IsZero==true")
	}
}

// ── Ch. 35 seed-ID pattern ────────────────────────────────────────────────────

func TestCh35SeedIDs(t *testing.T) {
	t.Parallel()
	ids := []string{
		"5eed000000000000003500",
		"5eed000000000000003501",
		"5eed000000000000003502",
		"5eed000000000000003503",
		"5eed000000000000003510",
		"5eed000000000000003511",
		"5eed000000000000003512",
	}
	const prefix = "5eed00000000000000"
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if !strings.HasPrefix(id, prefix) {
			t.Errorf("seed id %q lacks prefix %q", id, prefix)
		}
		// The two chars immediately after the prefix are the chapter token.
		if cc := id[len(prefix) : len(prefix)+2]; cc != "35" {
			t.Errorf("seed id %q chapter token = %q, want 35", id, cc)
		}
		if len(id) != 22 {
			t.Errorf("seed id %q length = %d, want 22", id, len(id))
		}
		if _, dup := seen[id]; dup {
			t.Errorf("duplicate seed id %q", id)
		}
		seen[id] = struct{}{}
	}
}
