package httpapi

import (
	"errors"
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
)

// moneyDealingCapitalRequest is the body for POST /v1/merchant/money-dealing.
// operation_kinds is an array of int values in range 1–5.
type moneyDealingCapitalRequest struct {
	MoneyAdvanced  int64 `json:"money_advanced"`
	GeneralRateBP  int64 `json:"general_rate_bp"`
	OperationKinds []int `json:"operation_kinds"`
	// Optional (#579). general_rate_id reads general_rate_bp from the stored
	// general rate (a non-zero explicit value that disagrees is 422; a rate of
	// 0 means "unset"); money_circuit_id bounds the money-dealer's profit,
	// jointly with every claim already recorded on it, by the surplus-value
	// realised (M′ − M) in that simulation-engine circuit: 422 while C′—M′ is
	// incomplete.
	GeneralRateID  string `json:"general_rate_id"`
	MoneyCircuitID string `json:"money_circuit_id"`
}

// CreateMoneyDealingCapital handles POST /v1/merchant/money-dealing.
// Returns 400 on bad JSON, 422 on validation errors, 201 + Location on success.
func (h *Handler) CreateMoneyDealingCapital(w http.ResponseWriter, r *http.Request) {
	var req moneyDealingCapitalRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	rateBP, err := h.sourceGeneralRate(r.Context(), req.GeneralRateID, req.GeneralRateBP)
	if err != nil {
		writeProvenanceError(w, err)
		return
	}

	kinds := make([]merchant.MoneyOperationKind, len(req.OperationKinds))
	for i, k := range req.OperationKinds {
		kinds[i] = merchant.MoneyOperationKind(k)
	}

	md, err := merchant.NewMoneyDealingCapital(merchant.Pence(req.MoneyAdvanced), rateBP, kinds)
	if err != nil {
		if errors.Is(err, merchant.ErrNonPositiveMoney) ||
			errors.Is(err, merchant.ErrNonPositiveCapital) ||
			errors.Is(err, merchant.ErrNoOperationKinds) ||
			errors.Is(err, merchant.ErrMerchantAmountOverflow) ||
			errors.Is(err, merchant.ErrInvalidOperationKind) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.checkClaimAgainstSurplus(r.Context(), req.MoneyCircuitID, md.MoneyDealingProfit); err != nil {
		writeProvenanceError(w, err)
		return
	}
	md.MoneyCircuitID = req.MoneyCircuitID
	md.GeneralRateID = req.GeneralRateID

	saved, err := h.Store.CreateMoneyDealingCapital(r.Context(), md)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/merchant/money-dealing/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// ListMoneyDealingCapitals handles GET /v1/merchant/money-dealing.
// Returns a JSON object with an "items" array — never null.
func (h *Handler) ListMoneyDealingCapitals(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListMoneyDealingCapitals(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []merchant.MoneyDealingCapital{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// GetMoneyDealingCapital handles GET /v1/merchant/money-dealing/{id}.
func (h *Handler) GetMoneyDealingCapital(w http.ResponseWriter, r *http.Request) {
	id := merchant.MoneyDealingCapitalID(r.PathValue("id"))
	md, err := h.Store.GetMoneyDealingCapital(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, md)
}
