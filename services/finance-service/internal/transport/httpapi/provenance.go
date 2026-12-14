package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/credit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/store"
)

// Errors of the distribution layer's two seams (#579).
var (
	// ErrRateSourceConflict: a request named a stored rate (general_rate_id,
	// rate_of_interest_id) and also asserted a different number for the same
	// rate. The stored record is the authority; the two cannot both stand.
	ErrRateSourceConflict = errors.New("httpapi: explicit rate conflicts with the rate of the stored record named by its id")

	// ErrClaimExceedsSurplus: interest or the money-dealer's profit would
	// exceed the surplus-value produced in P. Both are deductions from s, not
	// additions to it (Vol. III Ch. 21, Ch. 19).
	ErrClaimExceedsSurplus = errors.New("httpapi: claim exceeds the surplus-value produced in the money circuit's P-node")

	// ErrPNodeUnavailable: a request named a money circuit but this instance
	// has no simulation-engine reader configured.
	ErrPNodeUnavailable = errors.New("httpapi: P-node reader not configured; cannot check a claim against a money circuit")

	// ErrPNodeFailed wraps a failure to read the circuit from simulation-engine.
	ErrPNodeFailed = errors.New("httpapi: could not read the P-node surplus from simulation-engine")
)

// sourceGeneralRate returns the general rate of profit in bp. With an empty id
// the caller's explicit value stands. With an id, the stored general rate is
// the source (store.ErrNotFound if absent) and a non-zero explicit value that
// differs from it is ErrRateSourceConflict.
func (h *Handler) sourceGeneralRate(ctx context.Context, id string, explicit int64) (int64, error) {
	got, err := h.resolveAverageProfitRate(ctx, id, explicit)
	if err != nil {
		return 0, err
	}
	if id != "" && explicit != 0 && explicit != got {
		return 0, fmt.Errorf("%w: general_rate_id gives %d bp, request says %d bp", ErrRateSourceConflict, got, explicit)
	}
	return got, nil
}

// sourceRateOfInterest returns the stored RateOfInterest named by id, or
// store.ErrNotFound. The caller compares its RateBP with any explicit rate via
// agreeWithRecord.
func (h *Handler) sourceRateOfInterest(ctx context.Context, id string) (credit.RateOfInterest, error) {
	return h.Store.GetRateOfInterest(ctx, credit.RateOfInterestID(id))
}

// agreeWithRecord resolves a rate that may be given both explicitly and by a
// stored record's value: the record is the source, and a non-zero explicit
// value that differs from it is ErrRateSourceConflict.
func agreeWithRecord(recordBP, explicitBP int64) (int64, error) {
	if explicitBP != 0 && explicitBP != recordBP {
		return 0, fmt.Errorf("%w: rate_of_interest_id gives %d bp, request says %d bp", ErrRateSourceConflict, recordBP, explicitBP)
	}
	return recordBP, nil
}

// rateOfInterestBP resolves an interest rate that may be sourced: with an
// empty id the explicit value stands; with an id the stored record's RateBP is
// the source.
func (h *Handler) rateOfInterestBP(ctx context.Context, id string, explicit int64) (int64, error) {
	if id == "" {
		return explicit, nil
	}
	roi, err := h.sourceRateOfInterest(ctx, id)
	if err != nil {
		return 0, err
	}
	return agreeWithRecord(roi.RateBP, explicit)
}

// checkClaimAgainstSurplus verifies that claim (interest, or the money-dealer's
// profit) does not exceed the surplus-value produced in the named circuit. An
// empty circuit id means no bound was requested.
func (h *Handler) checkClaimAgainstSurplus(ctx context.Context, circuitID string, claim decpence.Pence) error {
	if circuitID == "" {
		return nil
	}
	if h.PNode == nil {
		return ErrPNodeUnavailable
	}
	s, err := h.PNode.SurplusOf(ctx, circuitID)
	if err != nil {
		if errors.Is(err, pnode.ErrUnknownCircuit) || errors.Is(err, pnode.ErrNoCommodity) {
			return err
		}
		return fmt.Errorf("%w: %v", ErrPNodeFailed, err)
	}
	if claim > s.Pence {
		return fmt.Errorf("%w: claim %d pence, surplus produced %d pence (%d labour-minutes)",
			ErrClaimExceedsSurplus, claim, s.Pence, s.Minutes)
	}
	return nil
}

// writeProvenanceError maps the sourcing and P-node errors to HTTP statuses:
// 404 for a missing stored record or circuit, 422 for a conflict or a claim
// beyond the surplus (or a circuit with no C′ yet), 503 when no reader is
// configured, 502 when simulation-engine fails.
func writeProvenanceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, pnode.ErrUnknownCircuit):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrRateSourceConflict), errors.Is(err, ErrClaimExceedsSurplus), errors.Is(err, pnode.ErrNoCommodity):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrPNodeUnavailable):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, ErrPNodeFailed):
		writeError(w, http.StatusBadGateway, err.Error())
	default:
		writeStoreError(w, err)
	}
}
