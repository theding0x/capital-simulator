package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
)

func newCh3Handler() *Handler {
	return New(store.NewMemory(), nil)
}

func postJSON(t *testing.T, route string, body any, fn http.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	buf := new(bytes.Buffer)
	if err := json.NewEncoder(buf).Encode(body); err != nil {
		t.Fatalf("encode body: %v", err)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, route, buf)
	r.Header.Set("Content-Type", "application/json")
	fn(w, r)
	return w
}

// TestCreateHoard_Created exercises the happy-path POST /v1/hoards using the
// fixture from Ch.3 §2.b: the £2 that, after four moves, "come to rest at last
// in the pocket of the distiller" (here £2 = 480d canonical pence). The owner
// id is illustrative.
func TestCreateHoard_Created(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	w := postJSON(t, "/v1/hoards", map[string]any{
		"owner_id": "weaver-001",
		"amount":   int64(money.FromLSD(2, 0, 0)),
	}, h.CreateHoard)
	if w.Code != http.StatusCreated {
		t.Fatalf("status: want 201, got %d (%s)", w.Code, w.Body.String())
	}
	var got market.Hoard
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.ID.IsZero() {
		t.Fatal("expected server-assigned id")
	}
	if got.Amount != money.FromLSD(2, 0, 0) {
		t.Errorf("amount: want 480, got %d", got.Amount)
	}
}

// TestCreateHoard_BadOwner verifies the validator surfaces a 400 when the
// owner id is missing.
func TestCreateHoard_BadOwner(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	w := postJSON(t, "/v1/hoards", map[string]any{"owner_id": "", "amount": 10}, h.CreateHoard)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: want 400, got %d", w.Code)
	}
}

// TestListHoards_EmptyShape verifies the response is shaped as `{items: []}`
// (not `null`) so the React client receives an iterable on fresh state.
func TestListHoards_EmptyShape(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/v1/hoards", nil)
	h.ListHoards(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d", w.Code)
	}
	var got struct {
		Items []market.Hoard `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Items == nil {
		t.Error("items: want empty array, got nil")
	}
}

// TestSettlePaymentObligation_NotFound exercises the ErrNotFound → 404
// mapping for an unknown obligation id.
func TestSettlePaymentObligation_NotFound(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/v1/payment-obligations/unknown/settle", nil)
	r.SetPathValue("id", "unknown")
	h.SettlePaymentObligation(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status: want 404, got %d", w.Code)
	}
}

// TestCreatePaymentObligation_RoundTrip creates an obligation then settles it.
// Ch.3 §3.b: a sale on credit turns the buyer into a debtor and money into
// means of payment. The £2 (480d) is Marx's price; the parties and the 30-day
// term are illustrative.
func TestCreatePaymentObligation_RoundTrip(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	due := time.Now().Add(30 * 24 * time.Hour).UTC()
	w := postJSON(t, "/v1/payment-obligations", map[string]any{
		"creditor_id": "weaver-001",
		"debtor_id":   "tailor-001",
		"amount":      int64(money.FromLSD(2, 0, 0)),
		"due_at":      due,
	}, h.CreatePaymentObligation)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: want 201, got %d (%s)", w.Code, w.Body.String())
	}
	var created market.PaymentObligation
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.PaidAt != nil {
		t.Error("PaidAt should be nil on creation")
	}

	w2 := httptest.NewRecorder()
	r2 := httptest.NewRequest(http.MethodPost, "/v1/payment-obligations/"+string(created.ID)+"/settle", nil)
	r2.SetPathValue("id", string(created.ID))
	h.SettlePaymentObligation(w2, r2)
	if w2.Code != http.StatusOK {
		t.Fatalf("settle: want 200, got %d (%s)", w2.Code, w2.Body.String())
	}
	var settled market.PaymentObligation
	if err := json.Unmarshal(w2.Body.Bytes(), &settled); err != nil {
		t.Fatalf("decode settled: %v", err)
	}
	if settled.PaidAt == nil {
		t.Error("PaidAt should be set after settle")
	}
}

// TestMoneyRequired exercises Marx's quantity-of-money formula M = ΣP / V with
// his own fixture (Ch.3 §2.b): a quarter of wheat, 20 yards of linen, a Bible
// and 4 gallons of brandy at £2 each, ΣP = £8; the £2 "make four moves".
// In canonical pence: £8 = 1920d, V = 4, M = £2 = 480d (R-18e47a).
func TestMoneyRequired(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/v1/circulation/money-required?sum_of_prices=1920&velocity=4", nil)
	h.MoneyRequired(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d (%s)", w.Code, w.Body.String())
	}
	var got struct {
		MoneyRequired int64 `json:"money_required"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if want := int64(money.FromLSD(2, 0, 0)); got.MoneyRequired != want {
		t.Errorf("money_required: want %d (£2), got %d", want, got.MoneyRequired)
	}
}

// TestMoneyRequired_Illustrative is an illustrative magnitude, not Marx's:
// 2400d at velocity 4 gives 600d.
func TestMoneyRequired_Illustrative(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/v1/circulation/money-required?sum_of_prices=2400&velocity=4", nil)
	h.MoneyRequired(w, r)
	var got struct {
		MoneyRequired int64 `json:"money_required"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if w.Code != http.StatusOK || got.MoneyRequired != 600 {
		t.Errorf("want 200/600, got %d/%d", w.Code, got.MoneyRequired)
	}
}

// TestSettlePaymentObligation_Twice_StaysClosed: once closed, a repeated settle
// is a no-op that returns 200 and leaves paid_at at its first value (R-09255e).
func TestSettlePaymentObligation_Twice_StaysClosed(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	w := postJSON(t, "/v1/payment-obligations", map[string]any{
		"creditor_id": "creditor-001",
		"debtor_id":   "debtor-001",
		"amount":      int64(money.FromLSD(2, 0, 0)),
		"due_at":      time.Now().Add(24 * time.Hour).UTC(),
	}, h.CreatePaymentObligation)
	var created market.PaymentObligation
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	settle := func() market.PaymentObligation {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/payment-obligations/"+string(created.ID)+"/settle", nil)
		req.SetPathValue("id", string(created.ID))
		h.SettlePaymentObligation(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("settle: want 200, got %d (%s)", rec.Code, rec.Body.String())
		}
		var out market.PaymentObligation
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode: %v", err)
		}
		return out
	}
	first := settle()
	time.Sleep(2 * time.Millisecond)
	second := settle()
	if first.PaidAt == nil || second.PaidAt == nil {
		t.Fatal("paid_at must stay set after both settles")
	}
	if !second.PaidAt.Equal(*first.PaidAt) {
		t.Errorf("second settle moved paid_at: %v -> %v", first.PaidAt, second.PaidAt)
	}
}

// TestMoneyRequired_BadVelocity verifies the velocity guard.
func TestMoneyRequired_BadVelocity(t *testing.T) {
	t.Parallel()
	h := newCh3Handler()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/v1/circulation/money-required?sum_of_prices=100&velocity=0", nil)
	h.MoneyRequired(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: want 400, got %d", w.Code)
	}
}
