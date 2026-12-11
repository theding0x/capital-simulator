package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
)

func postCommodityID(t *testing.T, handle http.HandlerFunc, path, id string) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(map[string]string{"commodity_id": id})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handle(rr, req)
	return rr
}

type ueOrMoney struct {
	CommodityID string    `json:"commodity_id"`
	SetAt       time.Time `json:"set_at"`
	CreatedAt   time.Time `json:"created_at"`
}

func decodeUEOrMoney(t *testing.T, rr *httptest.ResponseRecorder) ueOrMoney {
	t.Helper()
	var out ueOrMoney
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rr.Body.String(), err)
	}
	return out
}

// POST /v1/universal-equivalent twice with gold returns the same record.
func TestSetUniversalEquivalent_Idempotent(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	first := postCommodityID(t, h.SetUniversalEquivalent, "/v1/universal-equivalent", "gold")
	if first.Code != http.StatusOK {
		t.Fatalf("first: status %d: %s", first.Code, first.Body.String())
	}
	second := postCommodityID(t, h.SetUniversalEquivalent, "/v1/universal-equivalent", "gold")
	if second.Code != http.StatusOK {
		t.Fatalf("second: status %d: %s", second.Code, second.Body.String())
	}
	a, b := decodeUEOrMoney(t, first), decodeUEOrMoney(t, second)
	if a.CommodityID != "gold" || !a.SetAt.Equal(b.SetAt) || a.CommodityID != b.CommodityID {
		t.Fatalf("not idempotent: first %+v, second %+v", a, b)
	}
}

// Money cannot be declared before the social act sets an equivalent apart.
func TestSetMoneyCommodity_WithoutUniversalEquivalent_Conflict(t *testing.T) {
	t.Parallel()
	st := store.NewMemory()
	h := httpapi.New(st, nil)
	rr := postCommodityID(t, h.SetMoneyCommodity, "/v1/money-commodity", "gold")
	if rr.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body: %s", rr.Code, rr.Body.String())
	}
	if _, err := st.GetMoneyCommodity(t.Context()); err == nil {
		t.Fatal("money-commodity was recorded despite the refusal")
	}
}

// Money must be the commodity that was set apart, not any other.
func TestSetMoneyCommodity_NotTheUniversalEquivalent_Conflict(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	if rr := postCommodityID(t, h.SetUniversalEquivalent, "/v1/universal-equivalent", "gold"); rr.Code != http.StatusOK {
		t.Fatalf("set UE: %d", rr.Code)
	}
	rr := postCommodityID(t, h.SetMoneyCommodity, "/v1/money-commodity", "silver")
	if rr.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body: %s", rr.Code, rr.Body.String())
	}
}

// Spec fixture: "MoneyCommodity created from a UniversalEquivalent carries the
// same CommodityID and a non-zero CreatedAt."
func TestSetMoneyCommodity_FromUniversalEquivalent(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	if rr := postCommodityID(t, h.SetUniversalEquivalent, "/v1/universal-equivalent", "gold"); rr.Code != http.StatusOK {
		t.Fatalf("set UE: %d", rr.Code)
	}
	rr := postCommodityID(t, h.SetMoneyCommodity, "/v1/money-commodity", "gold")
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rr.Code, rr.Body.String())
	}
	mc := decodeUEOrMoney(t, rr)
	if mc.CommodityID != "gold" || mc.CreatedAt.IsZero() {
		t.Fatalf("money-commodity = %+v, want gold with non-zero created_at", mc)
	}
}

// Once money has crystallised in gold, silver cannot be elected universal
// equivalent: money would stand in a commodity no longer set apart. Re-electing
// gold stays idempotent.
func TestSetUniversalEquivalent_AfterMoney_Conflict(t *testing.T) {
	t.Parallel()
	h := httpapi.New(store.NewMemory(), nil)
	postCommodityID(t, h.SetUniversalEquivalent, "/v1/universal-equivalent", "gold")
	if rr := postCommodityID(t, h.SetMoneyCommodity, "/v1/money-commodity", "gold"); rr.Code != http.StatusOK {
		t.Fatalf("set money: %d", rr.Code)
	}
	if rr := postCommodityID(t, h.SetUniversalEquivalent, "/v1/universal-equivalent", "silver"); rr.Code != http.StatusConflict {
		t.Fatalf("silver: status = %d, want 409; body: %s", rr.Code, rr.Body.String())
	}
	if rr := postCommodityID(t, h.SetUniversalEquivalent, "/v1/universal-equivalent", "gold"); rr.Code != http.StatusOK {
		t.Fatalf("gold again: status = %d, want 200", rr.Code)
	}
}
