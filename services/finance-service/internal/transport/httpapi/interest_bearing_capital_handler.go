package httpapi

import (
	"context"
	"errors"
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// interestBearingCapitalRequest is the body for POST /v1/credit/interest-bearing-capital.
type interestBearingCapitalRequest struct {
	MoneyAdvanced  int64 `json:"money_advanced"`
	InterestRateBP int64 `json:"interest_rate_bp"`
	LoanTermDays   int64 `json:"loan_term_days"`
	// AverageProfitRateBP is required: interest is a part of profit, so the
	// average rate of profit that bounds it must be named (R-4d5520).
	AverageProfitRateBP int64 `json:"average_profit_rate_bp"`
	// Optional sourcing and bounds (#579). general_rate_id reads the average rate
	// of profit from the stored general rate; rate_of_interest_id reads the
	// interest rate (and, when no other bound is given, the average profit it was
	// observed against) from a stored RateOfInterest; a non-zero explicit value
	// that disagrees with its record is 422; a rate of 0 means "unset" (it
	// cannot be asserted as zero). money_circuit_id bounds the interest, jointly
	// with every claim already recorded on it, by the surplus-value realised
	// (M′ − M) in that simulation-engine circuit: 422 while C′—M′ is incomplete.
	GeneralRateID    string `json:"general_rate_id"`
	RateOfInterestID string `json:"rate_of_interest_id"`
	MoneyCircuitID   string `json:"money_circuit_id"`
}

// CreateInterestBearingCapital handles POST /v1/credit/interest-bearing-capital.
// Returns 400 on bad JSON, 422 on validation errors, 201 + Location on success.
func (h *Handler) CreateInterestBearingCapital(w http.ResponseWriter, r *http.Request) {
	var req interestBearingCapitalRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	rateBP, avgBP, err := h.sourceIBCRates(r.Context(), req)
	if err != nil {
		writeProvenanceError(w, err)
		return
	}

	ibc, err := credit.NewInterestBearingCapital(decpence.Pence(req.MoneyAdvanced), rateBP, req.LoanTermDays, avgBP)
	if err != nil {
		if errors.Is(err, credit.ErrNonPositiveMoney) ||
			errors.Is(err, credit.ErrNonPositiveRate) ||
			errors.Is(err, credit.ErrNonPositiveTerm) ||
			errors.Is(err, credit.ErrNonPositiveAverageProfit) ||
			errors.Is(err, credit.ErrInterestExceedsProfit) ||
			errors.Is(err, credit.ErrAmountOverflow) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.checkClaimAgainstSurplus(r.Context(), req.MoneyCircuitID, ibc.InterestEarned); err != nil {
		writeProvenanceError(w, err)
		return
	}
	ibc.MoneyCircuitID = req.MoneyCircuitID
	ibc.GeneralRateID = req.GeneralRateID
	ibc.RateOfInterestID = req.RateOfInterestID

	saved, err := h.Store.CreateInterestBearingCapital(r.Context(), ibc)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/credit/interest-bearing-capital/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// ListInterestBearingCapitals handles GET /v1/credit/interest-bearing-capital.
// Returns a JSON object with an "items" array — never null.
func (h *Handler) ListInterestBearingCapitals(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.ListInterestBearingCapitals(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if items == nil {
		items = []credit.InterestBearingCapital{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// GetInterestBearingCapital handles GET /v1/credit/interest-bearing-capital/{id}.
func (h *Handler) GetInterestBearingCapital(w http.ResponseWriter, r *http.Request) {
	id := credit.InterestBearingCapitalID(r.PathValue("id"))
	ibc, err := h.Store.GetInterestBearingCapital(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ibc)
}

// sourceIBCRates resolves the interest rate and the average rate of profit of
// an interest-bearing-capital request from its optional record ids. The
// average rate comes from general_rate_id when given; otherwise, if the
// request names a rate_of_interest_id and states no average rate, from that
// record's own bound. Everything else is the caller's explicit figure.
func (h *Handler) sourceIBCRates(ctx context.Context, req interestBearingCapitalRequest) (rateBP, avgBP int64, err error) {
	rateBP = req.InterestRateBP
	avgBP = req.AverageProfitRateBP
	if req.RateOfInterestID != "" {
		roi, err := h.sourceRateOfInterest(ctx, req.RateOfInterestID)
		if err != nil {
			return 0, 0, err
		}
		if rateBP, err = agreeWithRecord(roi.RateBP, req.InterestRateBP); err != nil {
			return 0, 0, err
		}
		if req.GeneralRateID == "" && req.AverageProfitRateBP == 0 {
			avgBP = roi.AverageProfitRateBP
		}
	}
	if avgBP, err = h.sourceGeneralRate(ctx, req.GeneralRateID, avgBP); err != nil {
		return 0, 0, err
	}
	return rateBP, avgBP, nil
}
