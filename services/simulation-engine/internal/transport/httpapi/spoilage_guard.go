package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// SpoilageSource reports whether the C′ of a commodity circuit spoiled in
// circulation in market-service (spoilage.Client in production, a fake in
// tests). Any failure is an error, never "not spoiled".
type SpoilageSource interface {
	Spoiled(ctx context.Context, id circulation.CommodityCircuitID) (bool, error)
}

// spoilageLookupBudget bounds the spoilage lookups of one request.
const spoilageLookupBudget = 5 * time.Second

// refuseSpoiledCPrime guards every C′—M′ write (#564). "Every individual
// industrial capital is present simultaneously in all three circuits"
// (Vol. II Ch. 4), so the C′ a money, productive or commodity circuit
// realises is the C′ its industrial capital throws on the market, and that
// capital names one commodity circuit. market-service opens a selling phase
// only for that circuit, so a spoiled sale is found by asking about it. A
// circuit that belongs to no industrial capital has no C′ in market-service
// and is not checked.
//
// A commodity circuit opens with one C′, so a value-loss on it is final: the
// circuit's C′ is gone, whichever turnover sold it.
//
// It writes the response and returns true when the realisation must not be
// recorded: 409 when C′ spoiled, 503 when market-service is not configured,
// 502 when it cannot be asked. The check and the write are not atomic across
// the two services: a spoilage recorded between them is not seen.
func (h *Handler) refuseSpoiledCPrime(w http.ResponseWriter, r *http.Request, belongs func(circulation.IndustrialCapital) bool) bool {
	if h.IndustrialCapitals == nil {
		return false
	}
	// One budget for every market-service lookup of this request.
	ctx, cancel := context.WithTimeout(r.Context(), spoilageLookupBudget)
	defer cancel()
	ics, err := h.IndustrialCapitals.ListIndustrialCapitals(ctx, "", "", "")
	if err != nil {
		h.writeServerError(w, err)
		return true
	}
	asked := map[circulation.CommodityCircuitID]bool{}
	for _, ic := range ics {
		cc := ic.CommodityCircuitID
		if !belongs(ic) || cc.IsZero() || asked[cc] {
			continue
		}
		asked[cc] = true
		if h.Spoilage == nil {
			writeError(w, http.StatusServiceUnavailable, "market-service is unavailable; whether this C′ spoiled in circulation cannot be checked")
			return true
		}
		spoiled, err := h.Spoilage.Spoiled(ctx, cc)
		if err != nil {
			h.Logger.Warn("market-service spoilage lookup failed", "commodity_circuit_id", cc, "err", err)
			writeError(w, http.StatusBadGateway, "market-service spoilage lookup failed")
			return true
		}
		if spoiled {
			writeError(w, http.StatusConflict, circulation.ErrCommodityCapitalSpoiled.Error())
			return true
		}
	}
	return false
}
