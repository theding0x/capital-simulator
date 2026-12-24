package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// Vol. II Ch. 3 — The Circuit of Commodity-Capital.

type openingCommodityCapitalResponse struct {
	ConstantPence      int64 `json:"constant_pence"`
	VariablePence      int64 `json:"variable_pence"`
	SurplusPence       int64 `json:"surplus_pence"`
	ValueOriginalPence int64 `json:"value_original_pence"`
	Total              int64 `json:"total"`
	PoundsTotal        int64 `json:"pounds_total"`

	LivingLabourMinutes int64 `json:"living_labour_minutes"`
}

type commodityAugmentedResponse struct {
	CommodityCircuitID string `json:"commodity_circuit_id"`
	ConstantPence      int64  `json:"constant_pence"`
	VariablePence      int64  `json:"variable_pence"`
	SurplusPence       int64  `json:"surplus_pence"`
	CapitalisedPence   int64  `json:"capitalised_pence"`
	Total              int64  `json:"total"`
	PoundsTotal        int64  `json:"pounds_total"`
	IsExtended         bool   `json:"is_extended"`
	ClosedAt           string `json:"closed_at"`

	LivingLabourMinutes int64 `json:"living_labour_minutes"`
}

type valueCompositionResponse struct {
	ConstantShare int64 `json:"constant_share"`
	VariableShare int64 `json:"variable_share"`
	SurplusShare  int64 `json:"surplus_share"`
	Total         int64 `json:"total"`
}

type successivePartialSaleResponse struct {
	CommodityCircuitID   string                   `json:"commodity_circuit_id"`
	Quantity             int64                    `json:"quantity"`
	RealisedPence        int64                    `json:"realised_pence"`
	Decomposition        valueCompositionResponse `json:"decomposition"`
	PriceValueDivergence int64                    `json:"price_value_divergence"`
	SoldAt               string                   `json:"sold_at"`
}

// toSuccessivePartialSaleResponse renders a sale. Decomposition.Total is the
// value the tranche contains; PriceValueDivergence is what its price departs
// from that value, a transfer between buyer and seller, not surplus-value.
func toSuccessivePartialSaleResponse(s circulation.SuccessivePartialSale) successivePartialSaleResponse {
	return successivePartialSaleResponse{
		CommodityCircuitID: string(s.CommodityCircuitID),
		Quantity:           s.Quantity,
		RealisedPence:      int64(s.RealisedPence),
		Decomposition: valueCompositionResponse{
			ConstantShare: int64(s.Decomposition.ConstantShare),
			VariableShare: int64(s.Decomposition.VariableShare),
			SurplusShare:  int64(s.Decomposition.SurplusShare),
			Total:         int64(s.Decomposition.Total()),
		},
		PriceValueDivergence: int64(s.PriceValueDivergence()),
		SoldAt:               s.SoldAt.UTC().Format(time.RFC3339),
	}
}

type meansOfProductionSourceResponse struct {
	CommodityCircuitID       string `json:"commodity_circuit_id"`
	SourceCommodityCircuitID string `json:"source_commodity_circuit_id,omitempty"`
	SourceKind               string `json:"source_kind"`
	AdditionalMeansPence     int64  `json:"additional_means_pence"`
}

func toMeansOfProductionSourceResponse(src circulation.MeansOfProductionSource) meansOfProductionSourceResponse {
	return meansOfProductionSourceResponse{
		CommodityCircuitID:       string(src.CommodityCircuitID),
		SourceCommodityCircuitID: src.SourceCommodityCircuitID,
		SourceKind:               string(src.SourceKind),
		AdditionalMeansPence:     int64(src.AdditionalMeansPence),
	}
}

type commodityCircuitResponse struct {
	ID                string                            `json:"id"`
	AgentID           string                            `json:"agent_id,omitempty"`
	Initial           openingCommodityCapitalResponse   `json:"initial"`
	Mode              string                            `json:"mode"`
	IsFirstInvestment bool                              `json:"is_first_investment"`
	SocialCapitalLens bool                              `json:"social_capital_lens"`
	PartialSales      []successivePartialSaleResponse   `json:"partial_sales"`
	MPSources         []meansOfProductionSourceResponse `json:"mp_sources"`
	Terminal          *commodityAugmentedResponse       `json:"terminal,omitempty"`
	Realisation       commodityRealisationResponse      `json:"realisation"`
	CreatedAt         string                            `json:"created_at"`
}

// commodityRealisationResponse is the C′—M′ account derived from the recorded
// sales: value realised against W(C′), and the money the sales fetched.
type commodityRealisationResponse struct {
	CommodityValuePence       int64 `json:"commodity_value_pence"`
	ValueRealisedPence        int64 `json:"value_realised_pence"`
	RealisedMoneyPence        int64 `json:"realised_money_pence"`
	PriceValueDivergencePence int64 `json:"price_value_divergence_pence"`
	QuantitySold              int64 `json:"quantity_sold"`
	WhollyRealised            bool  `json:"wholly_realised"`
	EquivalentExchange        bool  `json:"equivalent_exchange"`
}

func toCommodityRealisationResponse(r circulation.CommodityRealisation) commodityRealisationResponse {
	return commodityRealisationResponse{
		CommodityValuePence:       int64(r.CommodityValuePence),
		ValueRealisedPence:        int64(r.ValueRealisedPence),
		RealisedMoneyPence:        int64(r.RealisedMoneyPence),
		PriceValueDivergencePence: int64(r.PriceValueDivergencePence),
		QuantitySold:              r.QuantitySold,
		WhollyRealised:            r.WhollyRealised,
		EquivalentExchange:        r.IsEquivalentExchange(),
	}
}

func toCommodityCircuitResponse(cc circulation.CommodityCircuit) commodityCircuitResponse {
	sales := make([]successivePartialSaleResponse, len(cc.PartialSales))
	for i, s := range cc.PartialSales {
		sales[i] = toSuccessivePartialSaleResponse(s)
	}

	sources := make([]meansOfProductionSourceResponse, len(cc.MPSources))
	for i, src := range cc.MPSources {
		sources[i] = toMeansOfProductionSourceResponse(src)
	}

	resp := commodityCircuitResponse{
		ID:      string(cc.ID),
		AgentID: cc.AgentID,
		Initial: openingCommodityCapitalResponse{
			ConstantPence:      int64(cc.Initial.ConstantPence),
			VariablePence:      int64(cc.Initial.VariablePence),
			SurplusPence:       int64(cc.Initial.SurplusPence),
			ValueOriginalPence: int64(cc.Initial.ValueOriginalPence()),
			Total:              int64(cc.Initial.Total()),
			PoundsTotal:        cc.Initial.PoundsTotal,

			LivingLabourMinutes: cc.Initial.LivingLabourMinutes,
		},
		Mode:              string(cc.Mode),
		IsFirstInvestment: cc.IsFirstInvestment,
		SocialCapitalLens: bool(cc.SocialCapitalLens),
		PartialSales:      sales,
		MPSources:         sources,
		Realisation:       toCommodityRealisationResponse(cc.Realisation()),
		CreatedAt:         cc.CreatedAt.UTC().Format(time.RFC3339),
	}

	if cc.Terminal != nil {
		aug := cc.Terminal
		resp.Terminal = &commodityAugmentedResponse{
			CommodityCircuitID: string(aug.CommodityCircuitID),
			ConstantPence:      int64(aug.ConstantPence),
			VariablePence:      int64(aug.VariablePence),
			SurplusPence:       int64(aug.SurplusPence),
			CapitalisedPence:   int64(aug.CapitalisedPence),
			Total:              int64(aug.Total()),
			PoundsTotal:        aug.PoundsTotal,
			IsExtended:         aug.IsExtended(cc.Initial.Total()),
			ClosedAt:           aug.ClosedAt.UTC().Format(time.RFC3339),

			LivingLabourMinutes: aug.LivingLabourMinutes,
		}
	}

	return resp
}

// CreateCommodityCircuit handles POST /v1/commodity-circuits.
func (h *Handler) CreateCommodityCircuit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AgentID           string `json:"agent_id,omitempty"`
		ConstantPence     int64  `json:"constant_pence"`
		VariablePence     int64  `json:"variable_pence"`
		SurplusPence      int64  `json:"surplus_pence"`
		PoundsTotal       int64  `json:"pounds_total"`
		Mode              string `json:"mode"`
		IsFirstInvestment bool   `json:"is_first_investment"`
		SocialCapitalLens bool   `json:"social_capital_lens"`

		LivingLabourMinutes int64 `json:"living_labour_minutes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ConstantPence < 0 {
		writeError(w, http.StatusBadRequest, "constant_pence cannot be negative")
		return
	}
	if req.VariablePence < 0 {
		writeError(w, http.StatusBadRequest, "variable_pence cannot be negative")
		return
	}
	if req.SurplusPence < 0 {
		writeError(w, http.StatusBadRequest, "surplus_pence cannot be negative")
		return
	}

	cc := circulation.CommodityCircuit{
		AgentID: req.AgentID,
		Initial: circulation.OpeningCommodityCapital{
			ConstantPence: circulation.Pence(req.ConstantPence),
			VariablePence: circulation.Pence(req.VariablePence),
			SurplusPence:  circulation.Pence(req.SurplusPence),
			PoundsTotal:   req.PoundsTotal,

			LivingLabourMinutes: req.LivingLabourMinutes,
		},
		Mode:              circulation.ReproductionMode(req.Mode),
		IsFirstInvestment: req.IsFirstInvestment,
		SocialCapitalLens: circulation.SocialCapitalLens(req.SocialCapitalLens),
	}
	created, err := h.CommodityCircuits.CreateCommodityCircuit(r.Context(), cc)
	if err != nil {
		if isCommodityCircuitValidationError(err) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeServerError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/commodity-circuits/"+string(created.ID))
	writeJSON(w, http.StatusCreated, toCommodityCircuitResponse(created))
}

// GetCommodityCircuit handles GET /v1/commodity-circuits/{id}.
func (h *Handler) GetCommodityCircuit(w http.ResponseWriter, r *http.Request) {
	id := circulation.CommodityCircuitID(r.PathValue("id"))
	cc, err := h.CommodityCircuits.GetCommodityCircuit(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "commodity circuit not found")
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCommodityCircuitResponse(cc))
}

// ListCommodityCircuits handles GET /v1/commodity-circuits.
func (h *Handler) ListCommodityCircuits(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	list, err := h.CommodityCircuits.ListCommodityCircuits(r.Context(), agentID)
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	out := make([]commodityCircuitResponse, len(list))
	for i, cc := range list {
		out[i] = toCommodityCircuitResponse(cc)
	}
	writeJSON(w, http.StatusOK, out)
}

// maxRealisedPence is 2^53 − 1, the largest integer a JSON number holds exactly.
const maxRealisedPence = 1<<53 - 1

// RecordCommodityPartialSale handles POST /v1/commodity-circuits/{id}/partial-sales.
// Decomposition is computed server-side from the circuit's per-pound ratios and
// is the value of the quantity sold, independent of realised_pence. A price off
// value is accepted and reported as price_value_divergence, never booked as
// surplus-value (Vol. II Ch. 3, L-CM2).
func (h *Handler) RecordCommodityPartialSale(w http.ResponseWriter, r *http.Request) {
	id := circulation.CommodityCircuitID(r.PathValue("id"))
	var req struct {
		Quantity      int64  `json:"quantity"`
		RealisedPence int64  `json:"realised_pence"`
		SoldAt        string `json:"sold_at,omitempty"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "quantity must be positive")
		return
	}
	if req.RealisedPence <= 0 {
		writeError(w, http.StatusBadRequest, "realised_pence must be positive")
		return
	}
	// Bounded to the integers a JSON number carries exactly, so that summing
	// the tranches of a C′ into realised money cannot overflow int64.
	if req.RealisedPence > maxRealisedPence {
		writeError(w, http.StatusBadRequest, "realised_pence is too large")
		return
	}

	cc, err := h.CommodityCircuits.GetCommodityCircuit(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "commodity circuit not found")
			return
		}
		h.writeServerError(w, err)
		return
	}

	// An early 400 for the common case; the store recomputes the decomposition
	// under its lock, and that recomputation is the one recorded.
	decomp, err := cc.ComputeDecomposition(req.Quantity)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sale := circulation.SuccessivePartialSale{
		Quantity:      req.Quantity,
		RealisedPence: circulation.Pence(req.RealisedPence),
		Decomposition: decomp,
	}
	if req.SoldAt != "" {
		t, err := time.Parse(time.RFC3339, req.SoldAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid sold_at: "+err.Error())
			return
		}
		sale.SoldAt = t
	}

	if h.refuseSpoiledCPrime(w, r, func(ic circulation.IndustrialCapital) bool { return ic.CommodityCircuitID == id }) {
		return
	}
	recorded, err := h.CommodityCircuits.RecordPartialSale(r.Context(), id, sale)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "commodity circuit not found")
			return
		}
		// A concurrent tranche may have sold the remainder of C′ between the
		// read above and the store's locked write.
		if errors.Is(err, circulation.ErrSaleExceedsCommodityCapital) || errors.Is(err, circulation.ErrIndivisibleCommodityCapital) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toSuccessivePartialSaleResponse(recorded))
}

// LinkCommodityMPSource handles POST /v1/commodity-circuits/{id}/mp-source.
func (h *Handler) LinkCommodityMPSource(w http.ResponseWriter, r *http.Request) {
	id := circulation.CommodityCircuitID(r.PathValue("id"))
	var req struct {
		SourceCommodityCircuitID string `json:"source_commodity_circuit_id,omitempty"`
		SourceKind               string `json:"source_kind"`
		AdditionalMeansPence     int64  `json:"additional_means_pence"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	source := circulation.MeansOfProductionSource{
		SourceCommodityCircuitID: req.SourceCommodityCircuitID,
		SourceKind:               circulation.MeansOfProductionSourceKind(req.SourceKind),
		AdditionalMeansPence:     circulation.Pence(req.AdditionalMeansPence),
	}
	linked, err := h.CommodityCircuits.LinkMPSource(r.Context(), id, source)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "commodity circuit not found")
			return
		}
		if errors.Is(err, circulation.ErrUnsourcedMeansOfProduction) || errors.Is(err, circulation.ErrMaterialExceedsSurplusProduct) ||
			errors.Is(err, circulation.ErrNegativeAdditionalMeans) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toMeansOfProductionSourceResponse(linked))
}

// CloseCommodityCircuit handles POST /v1/commodity-circuits/{id}/close.
// The store refuses the close (409) until C′ is wholly realised, Σ partial-sale
// value == W(C′), and (400) when the terminal C′ contradicts the reproduction
// mode (Vol. II Ch. 3, L-CM1). A second close is refused (409): the terminal
// C′ of a closed circuit is not rewritten. Capitalised surplus whose material
// elements the MP sources do not furnish is refused (409, #559 R-39f5a6).
func (h *Handler) CloseCommodityCircuit(w http.ResponseWriter, r *http.Request) {
	id := circulation.CommodityCircuitID(r.PathValue("id"))
	var req struct {
		ConstantPence    int64  `json:"constant_pence"`
		VariablePence    int64  `json:"variable_pence"`
		SurplusPence     int64  `json:"surplus_pence"`
		CapitalisedPence int64  `json:"capitalised_pence"`
		PoundsTotal      int64  `json:"pounds_total"`
		ClosedAt         string `json:"closed_at,omitempty"`

		LivingLabourMinutes int64 `json:"living_labour_minutes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ConstantPence < 0 || req.VariablePence < 0 || req.SurplusPence < 0 {
		writeError(w, http.StatusBadRequest, "terminal pence values cannot be negative")
		return
	}

	aug := circulation.CommodityAugmented{
		ConstantPence:    circulation.Pence(req.ConstantPence),
		VariablePence:    circulation.Pence(req.VariablePence),
		SurplusPence:     circulation.Pence(req.SurplusPence),
		CapitalisedPence: circulation.Pence(req.CapitalisedPence),
		PoundsTotal:      req.PoundsTotal,

		LivingLabourMinutes: req.LivingLabourMinutes,
	}
	if req.ClosedAt != "" {
		t, err := time.Parse(time.RFC3339, req.ClosedAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid closed_at: "+err.Error())
			return
		}
		aug.ClosedAt = t
	}

	if h.refuseSpoiledCPrime(w, r, func(ic circulation.IndustrialCapital) bool { return ic.CommodityCircuitID == id }) {
		return
	}
	closed, err := h.CommodityCircuits.CloseCommodityCircuit(r.Context(), id, aug)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "commodity circuit not found")
			return
		}
		if errors.Is(err, circulation.ErrCommodityCapitalUnrealised) || errors.Is(err, circulation.ErrCommodityCircuitClosed) ||
			errors.Is(err, circulation.ErrInsufficientMaterialBase) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, circulation.ErrTerminalModeMismatch) || errors.Is(err, circulation.ErrCapitalisedExceedsSurplus) || errors.Is(err, circulation.ErrTerminalOverflow) ||
			errors.Is(err, circulation.ErrTerminalCapitalUntraced) || errors.Is(err, circulation.ErrSurplusNotFromLabour) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h.writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toCommodityCircuitResponse(closed))
}

// BranchCommodityMoney handles POST /v1/commodity-circuits/{id}/money-branching.
// It forks the realised M′ into reproduction fund, revenue and capitalised
// surplus (Vol. II Ch. 3). Computed on demand, not persisted. 409 while C′ is
// not wholly sold; 400 when the revenue asked for contradicts the surplus
// realised or the reproduction mode.
func (h *Handler) BranchCommodityMoney(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RevenuePence int64 `json:"revenue_pence"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cc, err := h.CommodityCircuits.GetCommodityCircuit(r.Context(), circulation.CommodityCircuitID(r.PathValue("id")))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "commodity circuit not found")
			return
		}
		h.writeServerError(w, err)
		return
	}
	b, err := cc.BranchMoney(circulation.Pence(req.RevenuePence))
	switch {
	case errors.Is(err, circulation.ErrCommodityCapitalUnrealised):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, circulation.ErrBranchingNegative), errors.Is(err, circulation.ErrBranchingCapitalUnreplaced),
		errors.Is(err, circulation.ErrBranchingExceedsSurplus), errors.Is(err, circulation.ErrBranchingModeMismatch):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		h.writeServerError(w, err)
	default:
		writeJSON(w, http.StatusOK, b)
	}
}

// GetCommodityCircuitAggregate handles GET /v1/commodity-circuits/aggregate.
// Returns totals across all circuits for the social-capital lens.
func (h *Handler) GetCommodityCircuitAggregate(w http.ResponseWriter, r *http.Request) {
	list, err := h.CommodityCircuits.ListCommodityCircuits(r.Context(), "")
	if err != nil {
		h.writeServerError(w, err)
		return
	}
	var (
		circuitCount       int
		closedCount        int
		totalInitialPence  int64
		totalTerminalPence int64
	)
	for _, cc := range list {
		circuitCount++
		totalInitialPence += int64(cc.Initial.Total())
		if cc.Terminal != nil {
			totalTerminalPence += int64(cc.Terminal.Total())
			closedCount++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"circuit_count":        circuitCount,
		"closed_count":         closedCount,
		"total_initial_pence":  totalInitialPence,
		"total_terminal_pence": totalTerminalPence,
	})
}

func isCommodityCircuitValidationError(err error) bool {
	return errors.Is(err, circulation.ErrNotCommodityCapital) ||
		errors.Is(err, circulation.ErrNegativeCommodityComponent) ||
		errors.Is(err, circulation.ErrOpeningOverflow) ||
		errors.Is(err, circulation.ErrSurplusNotFromLabour) ||
		errors.Is(err, circulation.ErrInsufficientMaterialBase) ||
		errors.Is(err, circulation.ErrUnsourcedMeansOfProduction) ||
		isValidationError(err)
}
