package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	pkgturnover "github.com/theding0x/capital-simulator/pkg/turnover"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circuits"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
)

// --- request/response types -------------------------------------------------

type createTurnoverTimeRequest struct {
	IndustrialCapitalID string `json:"industrial_capital_id"`
}

type addLabourTimeRequest struct {
	Nanos int64 `json:"nanos"`
}

type addLabourInterruptionRequest struct {
	Nanos int64 `json:"nanos"`
}

type recordLatentMPRequest struct {
	IndustrialCapitalID string `json:"industrial_capital_id"`
	Pence               int64  `json:"pence"`
	HeldAt              string `json:"held_at"`
	// EnteredProductionAt is optional: given, the latent span is already
	// closed and counts at once; omitted, it counts on enter-production.
	EnteredProductionAt string `json:"entered_production_at,omitempty"`
}

type enterLatentProductionRequest struct {
	EnteredProductionAt string `json:"entered_production_at"`
}

type recordNaturalProcessRequest struct {
	IndustrialCapitalID string `json:"industrial_capital_id"`
	Process             string `json:"process"`
	DurationNanos       int64  `json:"duration_nanos"`
	StartedAt           string `json:"started_at"`
}

// sellingPhaseRequest covers both open and close.
// If SellingPhaseID is non-empty, it is a close request.
type sellingPhaseRequest struct {
	// Open fields.
	IndustrialCapitalID string `json:"industrial_capital_id"`
	CommodityCircuitID  string `json:"commodity_circuit_id"`
	CommodityID         string `json:"commodity_id"`
	// CommodityValuePence is optional: omitted, it is W(C′) of the named
	// circuit as simulation-engine reports it, in canonical pence; stated,
	// it must equal that value (#564).
	CommodityValuePence *int64 `json:"commodity_value_pence"`
	OpenedAt            string `json:"opened_at"`
	// Close fields.
	SellingPhaseID string `json:"selling_phase_id"`
	Outcome        string `json:"outcome"`
}

// buyingPhaseRequest covers both open and close.
// If BuyingPhaseID is non-empty, it is a close request.
type buyingPhaseRequest struct {
	// Open fields.
	IndustrialCapitalID string `json:"industrial_capital_id"`
	MoneyCircuitID      string `json:"money_circuit_id"`
	OpenedAt            string `json:"opened_at"`
	MarketLocation      string `json:"market_location"`
	// Close field.
	BuyingPhaseID string `json:"buying_phase_id"`
}

type createPerishabilityRequest struct {
	CommodityID string `json:"commodity_id"`
	WindowNanos int64  `json:"window_nanos"`
}

type createMarketSeparationRequest struct {
	IndustrialCapitalID string `json:"industrial_capital_id"`
	SellingMarketID     string `json:"selling_market_id"`
	BuyingMarketID      string `json:"buying_market_id"`
}

type activeFractionResponse struct {
	TurnoverTimeID         string `json:"turnover_time_id"`
	ProductionTimeNanos    int64  `json:"production_time_nanos"`
	TotalNanos             int64  `json:"total_nanos"`
	ActiveFractionBasisPts int64  `json:"active_fraction_basis_points"`
	// The same record in simulation-engine's whole minutes, and n against
	// the named year (#526, R-824d76). TurnoverNumberBasisPts is 0 while the
	// record has no time.
	circulation.TurnoverMinutes
	YearMinutes            int64 `json:"year_minutes"`
	TurnoverNumberBasisPts int64 `json:"turnover_number_basis_points"`
}

// --- handlers ---------------------------------------------------------------

// CreateTurnoverTime handles POST /v1/turnover-time.
func (h *Handler) CreateTurnoverTime(w http.ResponseWriter, r *http.Request) {
	var req createTurnoverTimeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	tt := circulation.TurnoverTime{
		IndustrialCapitalID: circulation.IndustrialCapitalID(req.IndustrialCapitalID),
	}
	if err := tt.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.Store.CreateTurnoverTime(r.Context(), tt)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// GetTurnoverTime handles GET /v1/turnover-time/{id}.
func (h *Handler) GetTurnoverTime(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	tt, err := h.Store.GetTurnoverTime(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tt)
}

// ListTurnoverTimes handles GET /v1/turnover-time.
func (h *Handler) ListTurnoverTimes(w http.ResponseWriter, r *http.Request) {
	out, err := h.Store.ListTurnoverTimes(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if out == nil {
		out = []circulation.TurnoverTime{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// AddLabourTime handles POST /v1/turnover-time/{id}/labour-time.
func (h *Handler) AddLabourTime(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	var req addLabourTimeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	tt, err := h.Store.AddLabourTime(r.Context(), id, req.Nanos)
	if err != nil {
		writeCirculationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tt)
}

// AddLabourInterruption handles POST /v1/turnover-time/{id}/labour-interruption.
func (h *Handler) AddLabourInterruption(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	var req addLabourInterruptionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	tt, err := h.Store.AddLabourInterruption(r.Context(), id, req.Nanos)
	if err != nil {
		writeCirculationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tt)
}

// RecordLatentMP handles POST /v1/turnover-time/{id}/latent-mp.
func (h *Handler) RecordLatentMP(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	var req recordLatentMPRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	heldAt, err := parseRFC3339(req.HeldAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid held_at: "+err.Error())
		return
	}
	lpc := circulation.LatentProductiveCapital{
		TurnoverTimeID:      id,
		IndustrialCapitalID: circulation.IndustrialCapitalID(req.IndustrialCapitalID),
		Pence:               circulation.Pence(req.Pence),
		HeldAt:              heldAt,
	}
	if req.EnteredProductionAt != "" {
		// time.Parse, not parseRFC3339: an empty value means "still latent",
		// not "now".
		entered, err := time.Parse(time.RFC3339, req.EnteredProductionAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid entered_production_at: "+err.Error())
			return
		}
		entered = entered.UTC()
		lpc.EnteredProductionAt = &entered
	}
	created, err := h.Store.RecordLatentMP(r.Context(), lpc)
	if err != nil {
		writeCirculationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// EnterLatentProduction handles
// POST /v1/turnover-time/{id}/latent-mp/{lpc_id}/enter-production: the
// latent capital enters the production process, closing its latent span.
func (h *Handler) EnterLatentProduction(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	lpcID := circulation.LatentProductiveCapitalID(r.PathValue("lpc_id"))
	var req enterLatentProductionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// Required: defaulting to now would add the whole interval since held_at
	// (155 years for the 1871 seed) as latent time.
	if req.EnteredProductionAt == "" {
		writeError(w, http.StatusBadRequest, "entered_production_at is required")
		return
	}
	at, err := time.Parse(time.RFC3339, req.EnteredProductionAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid entered_production_at: "+err.Error())
		return
	}
	lpc, err := h.Store.EnterLatentProduction(r.Context(), id, lpcID, at)
	if err != nil {
		writeCirculationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, lpc)
}

// RecordNaturalProcess handles POST /v1/turnover-time/{id}/natural-process.
func (h *Handler) RecordNaturalProcess(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	var req recordNaturalProcessRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	startedAt, err := parseRFC3339(req.StartedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid started_at: "+err.Error())
		return
	}
	nps := circulation.NaturalProcessSpan{
		TurnoverTimeID:      id,
		IndustrialCapitalID: circulation.IndustrialCapitalID(req.IndustrialCapitalID),
		Process:             circulation.NaturalProcessKind(req.Process),
		DurationNanos:       req.DurationNanos,
		StartedAt:           startedAt,
	}
	created, err := h.Store.RecordNaturalProcess(r.Context(), nps)
	if err != nil {
		writeCirculationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// RecordSellingPhase handles POST /v1/turnover-time/{id}/selling-phase.
// Discriminated by presence of selling_phase_id: close request if set, open otherwise.
func (h *Handler) RecordSellingPhase(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	var req sellingPhaseRequest
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	if req.SellingPhaseID != "" {
		// Close.
		sp, err := h.Store.CloseSellingPhase(r.Context(), id,
			circulation.SellingPhaseID(req.SellingPhaseID),
			circulation.SellingOutcome(req.Outcome))
		if err != nil {
			writeCirculationError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, sp)
		return
	}

	// Open.
	openedAt, err := parseRFC3339(req.OpenedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid opened_at: "+err.Error())
		return
	}
	// A future opened_at makes elapsed selling time negative, which would let
	// the phase slip under any perishability window (#524).
	if openedAt.After(time.Now()) {
		writeError(w, http.StatusBadRequest, "opened_at must not be in the future")
		return
	}
	if req.CommodityValuePence != nil && *req.CommodityValuePence < 0 {
		writeError(w, http.StatusBadRequest, "commodity_value_pence must be >= 0")
		return
	}
	if req.CommodityCircuitID == "" {
		writeError(w, http.StatusBadRequest, "commodity_circuit_id is required: a selling phase sells the C′ of a commodity circuit")
		return
	}
	tt, err := h.Store.GetTurnoverTime(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	sp := circulation.SellingPhase{
		TurnoverTimeID:      id,
		IndustrialCapitalID: circulation.IndustrialCapitalID(req.IndustrialCapitalID),
		CommodityCircuitID:  circulation.CommodityCircuitID(req.CommodityCircuitID),
		CommodityID:         circulation.CommodityID(req.CommodityID),
		OpenedAt:            openedAt,
	}
	if sp.IndustrialCapitalID.IsZero() {
		sp.IndustrialCapitalID = tt.IndustrialCapitalID
	}
	value, ok := h.resolveCommodityCapital(w, r, tt, sp)
	if !ok {
		return
	}
	if req.CommodityValuePence != nil && circulation.Pence(*req.CommodityValuePence) != value {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf(
			"commodity_value_pence %d is not W(C′) of commodity circuit %s, which is %d canonical pence (240 per £1; convert simulation-engine's 100/£ with money.Rescale, or omit the field)",
			*req.CommodityValuePence, sp.CommodityCircuitID, value))
		return
	}
	sp.CommodityValuePence = value
	created, err := h.Store.OpenSellingPhase(r.Context(), sp)
	if err != nil {
		writeCirculationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// circuitLookupBudget bounds the simulation-engine lookups of one request.
const circuitLookupBudget = 5 * time.Second

// resolveCommodityCapital checks that the selling phase sells the C′ of its
// own capital and returns W(C′) from simulation-engine in canonical pence
// (#564). The phase belongs to the turnover's industrial capital; that capital
// names one commodity circuit, "present simultaneously in all three circuits"
// (Vol. II Ch. 4), and the phase must sell that circuit's C′, at the value
// simulation-engine gives it. On failure it writes the response and returns
// false.
func (h *Handler) resolveCommodityCapital(w http.ResponseWriter, r *http.Request, tt circulation.TurnoverTime, sp circulation.SellingPhase) (circulation.Pence, bool) {
	if sp.IndustrialCapitalID != tt.IndustrialCapitalID {
		writeError(w, http.StatusUnprocessableEntity, "industrial_capital_id must be the turnover's own industrial capital")
		return 0, false
	}
	if h.Circuits == nil {
		writeError(w, http.StatusServiceUnavailable, "simulation-engine is unavailable; the C′ a selling phase sells cannot be checked")
		return 0, false
	}
	// One budget for both lookups, so a slow simulation-engine holds the
	// request for at most this long.
	ctx, cancel := context.WithTimeout(r.Context(), circuitLookupBudget)
	defer cancel()
	named, err := h.Circuits.CommodityCircuitOf(ctx, sp.IndustrialCapitalID)
	if err != nil {
		h.writeCircuitError(w, err)
		return 0, false
	}
	if named != sp.CommodityCircuitID {
		writeError(w, http.StatusUnprocessableEntity, "commodity_circuit_id is not the commodity circuit of this industrial capital")
		return 0, false
	}
	value, err := h.Circuits.CommodityCapitalValue(ctx, sp.CommodityCircuitID)
	if err != nil {
		h.writeCircuitError(w, err)
		return 0, false
	}
	return value, true
}

// writeCircuitError maps a simulation-engine lookup failure: a missing record
// is the caller's error (422); anything else is the upstream's (502).
func (h *Handler) writeCircuitError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, circuits.ErrUnknownCommodityCircuit),
		errors.Is(err, circuits.ErrUnknownIndustrialCapital):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		h.Logger.Warn("simulation-engine circuit lookup failed", "err", err)
		writeError(w, http.StatusBadGateway, "simulation-engine circuit lookup failed")
	}
}

// ListValueLossesByCircuit handles GET /v1/value-losses?commodity_circuit_id=:
// the C′ of that circuit destroyed by spoilage before C—M completed. It is
// what simulation-engine asks before it records a realisation of that C′
// (#564). The list is [] when nothing spoiled.
func (h *Handler) ListValueLossesByCircuit(w http.ResponseWriter, r *http.Request) {
	cc := circulation.CommodityCircuitID(r.URL.Query().Get("commodity_circuit_id"))
	if cc == "" {
		writeError(w, http.StatusBadRequest, "commodity_circuit_id is required")
		return
	}
	losses, err := h.Store.ListValueLossesByCommodityCircuit(r.Context(), cc)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if losses == nil {
		losses = []circulation.ValueLoss{}
	}
	writeJSON(w, http.StatusOK, losses)
}

// ListValueLosses handles GET /v1/turnover-time/{id}/value-losses: the
// commodity-capital destroyed by spoilage before C—M completed (#524).
func (h *Handler) ListValueLosses(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	losses, err := h.Store.ListValueLosses(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if losses == nil {
		losses = []circulation.ValueLoss{}
	}
	writeJSON(w, http.StatusOK, losses)
}

// RecordBuyingPhase handles POST /v1/turnover-time/{id}/buying-phase.
func (h *Handler) RecordBuyingPhase(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	var req buyingPhaseRequest
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}

	if req.BuyingPhaseID != "" {
		// Close.
		bp, err := h.Store.CloseBuyingPhase(r.Context(), id,
			circulation.BuyingPhaseID(req.BuyingPhaseID))
		if err != nil {
			writeCirculationError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, bp)
		return
	}

	// Open.
	openedAt, err := parseRFC3339(req.OpenedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid opened_at: "+err.Error())
		return
	}
	bp := circulation.BuyingPhase{
		TurnoverTimeID:      id,
		IndustrialCapitalID: circulation.IndustrialCapitalID(req.IndustrialCapitalID),
		MoneyCircuitID:      circulation.MoneyCircuitID(req.MoneyCircuitID),
		OpenedAt:            openedAt,
		MarketLocation:      req.MarketLocation,
	}
	created, err := h.Store.OpenBuyingPhase(r.Context(), bp)
	if err != nil {
		writeCirculationError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// SetPerishability handles POST /v1/perishability.
func (h *Handler) SetPerishability(w http.ResponseWriter, r *http.Request) {
	var req createPerishabilityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.WindowNanos < 0 {
		writeError(w, http.StatusBadRequest, "window_nanos must be >= 0 (0 = no constraint)")
		return
	}
	p := circulation.Perishability{
		CommodityID: circulation.CommodityID(req.CommodityID),
		WindowNanos: req.WindowNanos,
	}
	created, err := h.Store.SetPerishability(r.Context(), p)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// SetMarketSeparation handles POST /v1/market-separation.
func (h *Handler) SetMarketSeparation(w http.ResponseWriter, r *http.Request) {
	var req createMarketSeparationRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ms := circulation.MarketSeparation{
		IndustrialCapitalID: circulation.IndustrialCapitalID(req.IndustrialCapitalID),
		SellingMarketID:     req.SellingMarketID,
		BuyingMarketID:      req.BuyingMarketID,
	}
	created, err := h.Store.SetMarketSeparation(r.Context(), ms)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// GetActiveFraction handles GET /v1/turnover-time/{id}/active-fraction.
func (h *Handler) GetActiveFraction(w http.ResponseWriter, r *http.Request) {
	id := circulation.TurnoverTimeID(r.PathValue("id"))
	tt, err := h.Store.GetTurnoverTime(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	// n is reckoned against Ch. 7's 365-day year unless the caller names
	// Ch. 16's 50-week year.
	year := pkgturnover.CalendarYear
	if ym := r.URL.Query().Get("year_minutes"); ym != "" {
		parsed, perr := strconv.ParseInt(ym, 10, 64)
		y, yerr := pkgturnover.ParseYear(parsed)
		if perr != nil || yerr != nil {
			writeError(w, http.StatusBadRequest, pkgturnover.ErrUnknownYear.Error())
			return
		}
		year = y
	}
	resp := activeFractionResponse{
		TurnoverTimeID:         string(tt.ID),
		ProductionTimeNanos:    tt.Production.TotalNanos(),
		TotalNanos:             tt.TotalNanos(),
		ActiveFractionBasisPts: tt.ActiveFractionBasisPoints(),
		TurnoverMinutes:        tt.Minutes(),
		YearMinutes:            int64(year),
	}
	if n, err := tt.TurnoverNumberBP(year); err == nil {
		resp.TurnoverNumberBasisPts = n
	}
	writeJSON(w, http.StatusOK, resp)
}

// --- helpers ----------------------------------------------------------------

func writeCirculationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrAlreadyExists):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, circulation.ErrLatentEntryBeforeHeld),
		errors.Is(err, circulation.ErrSpanTooLong),
		errors.Is(err, circulation.ErrNegativeDuration):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, circulation.ErrConcurrentProductionAndCirculation),
		errors.Is(err, circulation.ErrSellingPhaseAlreadyOpen),
		errors.Is(err, circulation.ErrBuyingPhaseAlreadyOpen),
		errors.Is(err, circulation.ErrNoOpenSellingPhase),
		errors.Is(err, circulation.ErrNoOpenBuyingPhase),
		errors.Is(err, circulation.ErrLatentAlreadyEntered):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func parseRFC3339(s string) (time.Time, error) {
	if s == "" {
		return time.Now().UTC(), nil
	}
	return time.Parse(time.RFC3339, s)
}
