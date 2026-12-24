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

	// ErrClaimExceedsSurplus: a claim, together
	// with those already recorded, would exceed the surplus-value realised at
	// M′. All are deductions from one realised s, not additions to it
	// (Vol. III Ch. 17, Ch. 19, Ch. 21, Ch. 37).
	ErrClaimExceedsSurplus = errors.New("httpapi: claim exceeds the surplus-value produced in the money circuit's P-node")

	// ErrSurplusUnrealised: the circuit's commodity-capital has not completed
	// C′—M′, so no surplus-value has yet become distributable profit.
	ErrSurplusUnrealised = errors.New("httpapi: surplus-value not yet realised in the money circuit")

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

// checkClaimAgainstSurplus verifies that claim (interest, the money-dealer's
// profit, the merchant's share or ground rent) fits within the surplus-value realised in the named circuit, taken
// together with the claims already recorded against it. An empty circuit id
// means no bound was requested.
//
// Theory (Vol. III Ch. 21, Ch. 19; Vol. II Ch. 1). Surplus-value s is produced
// in P and embodied in C′, but it becomes profit, and so distributable, only
// when C′ has been sold and the circuit has returned to money-form at M′.
// Interest and the money-dealer's profit are portions of that realised profit,
// itself a portion of s; they add nothing to it. So the bound is the
// realised surplus (M′ − M), not the surplus merely produced, and it is shared
// by every claim naming the circuit: existing + claim must not exceed it. A
// circuit that has not closed has realised nothing, and any claim is refused
// (ErrSurplusUnrealised).
//
// The check is a ceiling, not a ledger. It reads simulation-engine and the
// store in two steps with no transaction spanning them (and none can span the
// two services), so two concurrent requests may each pass and jointly exceed
// the bound (time-of-check to time-of-use). It also takes the circuit's state
// at the moment of the call; a later change to the circuit is not re-checked.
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
		return fmt.Errorf("%w: %w", ErrPNodeFailed, err)
	}
	if !s.Closed {
		return fmt.Errorf("%w: the circuit has produced %d pence of surplus-value but its commodity-capital has not yet completed C′—M′",
			ErrSurplusUnrealised, s.Produced)
	}
	existing, err := h.Store.ClaimsOnCircuit(ctx, circuitID)
	if err != nil {
		return err
	}
	if claim > s.Pence-existing {
		return fmt.Errorf("%w: claim %d pence on top of %d already recorded exceeds the surplus realised %d pence (%d labour-minutes)",
			ErrClaimExceedsSurplus, claim, existing, s.Pence, s.Minutes)
	}
	return nil
}

// writeProvenanceError maps the sourcing and P-node errors to HTTP statuses:
// 404 for a missing stored record or circuit, 422 for a conflict or a claim
// beyond the realised surplus, an unrealised circuit, or a circuit with no C′ yet, 503 when no reader is
// configured, 502 when simulation-engine fails.
func writeProvenanceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, pnode.ErrUnknownCircuit):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrRateSourceConflict), errors.Is(err, ErrClaimExceedsSurplus), errors.Is(err, ErrSurplusUnrealised), errors.Is(err, pnode.ErrNoCommodity):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrPNodeUnavailable):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, ErrPNodeFailed):
		writeError(w, http.StatusBadGateway, err.Error())
	default:
		writeStoreError(w, err)
	}
}
