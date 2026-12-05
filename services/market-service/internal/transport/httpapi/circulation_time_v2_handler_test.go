package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
)

func newV2Handler() *Handler {
	return New(store.NewMemory(), nil)
}

// phaseFixture is a Ch. 5 phase recorded through the store, so that a Ch. 14
// detail can be posted against it (#526, R-9a6534).
type phaseFixture struct {
	h       *Handler
	ttID    string
	phaseID string
}

// englandIndiaOpened is the 1850 England–India selling phase's opening.
var englandIndiaOpened = time.Date(1850, 1, 1, 0, 0, 0, 0, time.UTC)

// newPhaseFixture opens a selling or buying phase at englandIndiaOpened and,
// when elapsed > 0, closes it elapsed later on the store's clock.
func newPhaseFixture(t *testing.T, buying bool, elapsed time.Duration) phaseFixture {
	t.Helper()
	ctx := context.Background()
	closeAt := englandIndiaOpened.Add(elapsed)
	s := store.NewMemoryWithClock(func() time.Time { return closeAt })
	tt, err := s.CreateTurnoverTime(ctx, circulation.TurnoverTime{IndustrialCapitalID: "ic-001"})
	if err != nil {
		t.Fatalf("setup turnover: %v", err)
	}
	f := phaseFixture{h: New(s, nil), ttID: string(tt.ID)}
	if buying {
		bp, err := s.OpenBuyingPhase(ctx, circulation.BuyingPhase{TurnoverTimeID: tt.ID, IndustrialCapitalID: "ic-001", OpenedAt: englandIndiaOpened})
		if err != nil {
			t.Fatalf("setup buying phase: %v", err)
		}
		f.phaseID = string(bp.ID)
		if elapsed > 0 {
			if _, err := s.CloseBuyingPhase(ctx, tt.ID, bp.ID); err != nil {
				t.Fatalf("close buying phase: %v", err)
			}
		}
		return f
	}
	sp, err := s.OpenSellingPhase(ctx, circulation.SellingPhase{TurnoverTimeID: tt.ID, IndustrialCapitalID: "ic-001", OpenedAt: englandIndiaOpened})
	if err != nil {
		t.Fatalf("setup selling phase: %v", err)
	}
	f.phaseID = string(sp.ID)
	if elapsed > 0 {
		if _, err := s.CloseSellingPhase(ctx, tt.ID, sp.ID, circulation.OutcomeSold); err != nil {
			t.Fatalf("close selling phase: %v", err)
		}
	}
	return f
}

func (f phaseFixture) post(t *testing.T, buying bool, body map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	kind := "selling-phase"
	if buying {
		kind = "buying-phase"
	}
	req := httptest.NewRequest("POST", "/v1/turnover-time/"+f.ttID+"/"+kind+"/"+f.phaseID+"/detail", bytes.NewReader(b))
	req.SetPathValue("id", f.ttID)
	req.SetPathValue("phaseId", f.phaseID)
	w := httptest.NewRecorder()
	if buying {
		f.h.UpgradeBuyingPhase(w, req)
	} else {
		f.h.UpgradeSellingPhase(w, req)
	}
	return w
}

const year = 365 * 24 * time.Hour

// englandIndia1850Spans: 250 days of communication lag, 50 of buyer search,
// 50 of bargaining, 15 of legal settlement — one year in all.
func englandIndia1850Spans() map[string]any {
	return map[string]any{
		"industrial_capital_id":     "ic-001",
		"market_id":                 "london-bombay",
		"market_distance_meters":    9000000,
		"communication_lag_minutes": 360000,
		"buyer_search_minutes":      72000,
		"bargaining_minutes":        72000,
		"legal_settlement_minutes":  21600,
	}
}

// --- UpgradeSellingPhase ----------------------------------------------------

func TestUpgradeSellingPhase_Created(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, year)
	body := englandIndia1850Spans()
	body["total_minutes"] = 525600

	w := f.post(t, false, body)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["id"] == "" || resp["id"] == nil {
		t.Fatal("expected non-empty id in response")
	}
}

func TestUpgradeSellingPhase_TotalDerivedFromPhase(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, year)

	w := f.post(t, false, englandIndia1850Spans()) // no total_minutes

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if got := resp["total_minutes"]; got != float64(525600) {
		t.Fatalf("total_minutes = %v, want 525600 (the phase's elapsed year)", got)
	}
}

func TestUpgradeSellingPhase_TotalDisagreesWithPhase(t *testing.T) {
	t.Parallel()
	// The phase lasted 30 days; the request claims a year.
	f := newPhaseFixture(t, false, 30*24*time.Hour)
	body := englandIndia1850Spans()
	body["total_minutes"] = 525600

	w := f.post(t, false, body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeSellingPhase_SpansDisagreeWithDerivedTotal(t *testing.T) {
	t.Parallel()
	// Sub-spans sum to a year but the phase lasted 30 days: before #526 the
	// request could agree with itself and be stored.
	f := newPhaseFixture(t, false, 30*24*time.Hour)

	w := f.post(t, false, englandIndia1850Spans())

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeSellingPhase_OpenPhase_Returns422(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, 0)

	w := f.post(t, false, englandIndia1850Spans())

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeSellingPhase_UnknownPhase_Returns404(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, year)
	f.phaseID = "000000000000000000000000"

	w := f.post(t, false, englandIndia1850Spans())

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeSellingPhase_PhaseOfAnotherTurnover_Returns404(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, year)
	f.ttID = "000000000000000000000000"

	w := f.post(t, false, englandIndia1850Spans())

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeSellingPhase_BadJSON(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	req := httptest.NewRequest("POST", "/v1/turnover-time/tt/selling-phase/sp/detail", bytes.NewReader([]byte("not-json")))
	req.SetPathValue("id", "tt")
	req.SetPathValue("phaseId", "sp")
	w := httptest.NewRecorder()
	h.UpgradeSellingPhase(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestUpgradeSellingPhase_SubSpanMismatch(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, 1000*time.Minute)
	body := map[string]any{
		"total_minutes":             1000,
		"buyer_search_minutes":      100,
		"bargaining_minutes":        100,
		"communication_lag_minutes": 100,
		"legal_settlement_minutes":  100,
		// sum = 400 != 1000
	}
	w := f.post(t, false, body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestUpgradeSellingPhase_LagExceedsMax_Returns422(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, 1300*time.Minute)

	// Create a distance-lag relation: london-manchester 320 km, 1 min/km.
	relBody := map[string]any{
		"market_id":          "london-manchester",
		"distance_meters":    320000,
		"lag_minutes_per_km": 1,
	}
	rb, _ := json.Marshal(relBody)
	rreq := httptest.NewRequest("POST", "/v1/distance-lag", bytes.NewReader(rb))
	rw := httptest.NewRecorder()
	f.h.CreateDistanceLagRelation(rw, rreq)
	if rw.Code != http.StatusCreated {
		t.Fatalf("setup: expected 201, got %d", rw.Code)
	}
	var relResp map[string]any
	json.NewDecoder(rw.Body).Decode(&relResp)
	relID := relResp["id"].(string)

	// Phase with comm lag 1000 > 1*320=320 min.
	body := map[string]any{
		"market_id":                 "london-manchester",
		"market_distance_meters":    320000,
		"communication_lag_minutes": 1000,
		"buyer_search_minutes":      100,
		"bargaining_minutes":        100,
		"legal_settlement_minutes":  100,
		"total_minutes":             1300,
		"distance_lag_relation_id":  relID,
	}
	w := f.post(t, false, body)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", w.Code, w.Body.String())
	}
}

// --- UpgradeBuyingPhase -----------------------------------------------------

// The 1870 buying phase: 30 days = 43 200 minutes, split into 1 day of
// telegraph lag, 20 of supplier search, 8 of order processing and 1 of
// settlement.
func buying1870Spans() map[string]any {
	return map[string]any{
		"industrial_capital_id":     "ic-001",
		"market_id":                 "london-bombay",
		"communication_lag_minutes": 1440,
		"supplier_search_minutes":   28800,
		"order_processing_minutes":  11520,
		"legal_settlement_minutes":  1440,
	}
}

func TestUpgradeBuyingPhase_TotalDerivedFromPhase(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, true, 30*24*time.Hour)

	w := f.post(t, true, buying1870Spans())

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if got := resp["total_minutes"]; got != float64(43200) {
		t.Fatalf("total_minutes = %v, want 43200", got)
	}
}

func TestUpgradeBuyingPhase_TotalDisagreesWithPhase(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, true, 30*24*time.Hour)
	body := buying1870Spans()
	body["total_minutes"] = 43201

	w := f.post(t, true, body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeBuyingPhase_OpenPhase_Returns422(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, true, 0)

	w := f.post(t, true, buying1870Spans())

	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeBuyingPhase_UnknownPhase_Returns404(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, true, 30*24*time.Hour)
	f.phaseID = "000000000000000000000000"

	w := f.post(t, true, buying1870Spans())

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

// --- CreateDistanceLagRelation -----------------------------------------------

func TestCreateDistanceLagRelation_Created(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	body := map[string]any{
		"market_id":          "london-bombay",
		"distance_meters":    9000000,
		"lag_minutes_per_km": 58,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/v1/distance-lag", bytes.NewReader(b))
	w := httptest.NewRecorder()
	h.CreateDistanceLagRelation(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateDistanceLagRelation_MissingMarketID(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	body := map[string]any{"distance_meters": 9000000, "lag_minutes_per_km": 58}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/v1/distance-lag", bytes.NewReader(b))
	w := httptest.NewRecorder()
	h.CreateDistanceLagRelation(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestListDistanceLagRelations_ReturnsNonNullSlice(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	req := httptest.NewRequest("GET", "/v1/distance-lag", nil)
	w := httptest.NewRecorder()
	h.ListDistanceLagRelations(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["items"] == nil {
		t.Fatal("expected non-null items slice")
	}
}

// --- CreateCirculationSpeedImprovement --------------------------------------

func TestCreateCirculationSpeedImprovement_Created(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	body := map[string]any{
		"market_id":              "london-bombay",
		"old_lag_minutes_per_km": 58,
		"new_lag_minutes_per_km": 1,
		"reason":                 "telegraph",
		"effective_at":           "1870-01-01T00:00:00Z",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/v1/circulation-speed-improvements", bytes.NewReader(b))
	w := httptest.NewRecorder()
	h.CreateCirculationSpeedImprovement(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp circulation.SpeedImprovementApplied
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Improvement.ID.IsZero() || resp.Created == nil || resp.Superseded == nil {
		t.Errorf("response = %+v, want the improvement and non-null relation lists", resp)
	}
}

// The improvement is applied to the market's relations (#526, R-f03bc3): the
// 1845 rate is closed at the telegraph, and a phase opened after it may not
// be bounded by the old rate.
func TestCreateCirculationSpeedImprovement_AppliesToRelations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	now := time.Date(1845, 1, 1, 0, 0, 0, 0, time.UTC)
	s := store.NewMemoryWithClock(func() time.Time { return now })
	h := New(s, nil)
	rel, err := s.CreateDistanceLagRelation(ctx, circulation.DistanceLagRelation{MarketID: "london-bombay", DistanceMeters: 9_000_000, LagMinutesPerKm: 58})
	if err != nil {
		t.Fatal(err)
	}

	post := func(body map[string]any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		h.CreateCirculationSpeedImprovement(w, httptest.NewRequest("POST", "/v1/circulation-speed-improvements", bytes.NewReader(b)))
		return w
	}
	telegraph := map[string]any{
		"market_id": "london-bombay", "old_lag_minutes_per_km": 58, "new_lag_minutes_per_km": 1,
		"reason": "telegraph", "effective_at": "1849-12-01T00:00:00Z",
	}
	w := post(telegraph)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp circulation.SpeedImprovementApplied
	_ = json.NewDecoder(w.Body).Decode(&resp)
	if len(resp.Superseded) != 1 || resp.Superseded[0].ID != rel.ID || len(resp.Created) != 1 || resp.Created[0].LagMinutesPerKm != 1 {
		t.Fatalf("response = %+v", resp)
	}

	// Posting it again: no open relation is at 58 now.
	if w := post(telegraph); w.Code != http.StatusConflict {
		t.Errorf("second telegraph: expected 409, got %d: %s", w.Code, w.Body.String())
	}
	// An unknown reason is a bad request.
	bad := map[string]any{"market_id": "london-bombay", "reason": "teleport", "effective_at": "1850-01-01T00:00:00Z"}
	if w := post(bad); w.Code != http.StatusBadRequest {
		t.Errorf("bad reason: expected 400, got %d", w.Code)
	}

	// A selling phase opened in 1850, after the telegraph, cannot cite the
	// superseded 1845 rate.
	now = englandIndiaOpened.Add(10 * 24 * time.Hour)
	tt, _ := s.CreateTurnoverTime(ctx, circulation.TurnoverTime{IndustrialCapitalID: "ic-001"})
	sp, _ := s.OpenSellingPhase(ctx, circulation.SellingPhase{TurnoverTimeID: tt.ID, IndustrialCapitalID: "ic-001", OpenedAt: englandIndiaOpened})
	if _, err := s.CloseSellingPhase(ctx, tt.ID, sp.ID, circulation.OutcomeSold); err != nil {
		t.Fatal(err)
	}
	f := phaseFixture{h: h, ttID: string(tt.ID), phaseID: string(sp.ID)}
	body := map[string]any{
		"market_id": "london-bombay", "market_distance_meters": 9_000_000,
		"transit_minutes": 14400, "distance_lag_relation_id": string(rel.ID),
	}
	if w := f.post(t, false, body); w.Code != http.StatusConflict {
		t.Errorf("superseded relation: expected 409, got %d: %s", w.Code, w.Body.String())
	}
	body["distance_lag_relation_id"] = string(resp.Created[0].ID)
	if w := f.post(t, false, body); w.Code != http.StatusCreated {
		t.Errorf("current relation: expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestCreateCirculationSpeedImprovement_BadEffectiveAt(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	body := map[string]any{
		"market_id":    "london-bombay",
		"reason":       "telegraph",
		"effective_at": "not-a-date",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/v1/circulation-speed-improvements", bytes.NewReader(b))
	w := httptest.NewRecorder()
	h.CreateCirculationSpeedImprovement(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestListCirculationSpeedImprovements_ReturnsNonNullSlice(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	req := httptest.NewRequest("GET", "/v1/circulation-speed-improvements", nil)
	w := httptest.NewRecorder()
	h.ListCirculationSpeedImprovements(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["items"] == nil {
		t.Fatal("expected non-null items slice")
	}
}

// --- GetAnnualSurplusPenalty ------------------------------------------------

func TestGetAnnualSurplusPenalty_MissingPeriod(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	req := httptest.NewRequest("GET", "/v1/turnover-time/tt/annual-surplus-penalty", nil)
	req.SetPathValue("id", "tt")
	w := httptest.NewRecorder()
	h.GetAnnualSurplusPenalty(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetAnnualSurplusPenalty_NotFoundTurnover(t *testing.T) {
	t.Parallel()
	h := newV2Handler()
	req := httptest.NewRequest("GET", "/v1/turnover-time/missing/annual-surplus-penalty?period=1871", nil)
	req.SetPathValue("id", "missing-id")
	w := httptest.NewRecorder()
	h.GetAnnualSurplusPenalty(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestUpgradeBuyingPhase_PhaseOfAnotherTurnover_Returns404(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, true, 30*24*time.Hour)
	f.ttID = "000000000000000000000000"

	w := f.post(t, true, buying1870Spans())

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeBuyingPhase_SpansDisagreeWithDerivedTotal(t *testing.T) {
	t.Parallel()
	// Sub-spans sum to 30 days but the phase lasted a year.
	f := newPhaseFixture(t, true, year)

	w := f.post(t, true, buying1870Spans())

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestUpgradeSellingPhase_CapitalTakenFromPhase(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, year)
	body := englandIndia1850Spans()
	delete(body, "industrial_capital_id")

	w := f.post(t, false, body)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["industrial_capital_id"] != "ic-001" {
		t.Fatalf("industrial_capital_id = %v, want the phase's ic-001", resp["industrial_capital_id"])
	}
}

func TestUpgradeSellingPhase_CapitalDisagreesWithPhase(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, year)
	body := englandIndia1850Spans()
	body["industrial_capital_id"] = "ic-other"

	w := f.post(t, false, body)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
}

// Marx's India shipment (Ch. 14): four months in transit with the selling
// time proper zero, so the detail is all transit (#526, R-ee9ff6).
func TestUpgradeSellingPhase_IndiaTransitFourMonths(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, false, 120*24*time.Hour)

	w := f.post(t, false, map[string]any{"transit_minutes": 172800})

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["transit_minutes"] != float64(172800) || resp["total_minutes"] != float64(172800) {
		t.Fatalf("transit/total = %v/%v, want 172800/172800", resp["transit_minutes"], resp["total_minutes"])
	}
}

func TestUpgradeBuyingPhase_IndiaMoneyReturnFourMonths(t *testing.T) {
	t.Parallel()
	f := newPhaseFixture(t, true, 120*24*time.Hour)

	w := f.post(t, true, map[string]any{"transit_minutes": 172800})

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}
