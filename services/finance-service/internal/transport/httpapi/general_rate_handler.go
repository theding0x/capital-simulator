package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/store"
)

// generalRateRequest is the body for POST /v1/avgprofit/general-rate and
// POST /v1/avgprofit/social-aggregate. The caller supplies a slice of spheres;
// each sphere is computed server-side. A sphere and merchant's capital may be
// taken from stored records instead of stated (see resolveRateSources).
type generalRateRequest struct {
	Spheres []sphereInput `json:"spheres"`
	// CommercialCapital is merchant's capital, which shares in ΣS without
	// producing any (Ch. 17). Omitted means none.
	CommercialCapital int64 `json:"commercial_capital"`
	// CommercialCapitalIDs takes B from stored Ch. 16 advances, their sum.
	CommercialCapitalIDs []string `json:"commercial_capital_ids"`
	// MerchantTurnoverID takes the turnover number n from a stored Ch. 18
	// record; B is then what AnnualPurchases needs at n turnovers a year.
	MerchantTurnoverID string `json:"merchant_turnover_id"`
	AnnualPurchases    int64  `json:"annual_purchases"`
}

// sphereInput carries the user-supplied fields for one production sphere.
type sphereInput struct {
	Name  string `json:"name"`
	C     int64  `json:"c"`
	V     int64  `json:"v"`
	SRate int64  `json:"s_rate"`
	// UsedUpC is the constant capital that passes into the product; omitted
	// means all of it. Only the social aggregate, which sets prices, reads it.
	UsedUpC *int64 `json:"used_up_c"`
	// MoneyCircuitID takes c, v and s from a money circuit, in decimal pence;
	// then c, v and s_rate may not be stated.
	MoneyCircuitID string `json:"money_circuit_id"`
	surplus        *int64 // s read from the circuit
}

// Limits on a set of spheres. Within them ΣS is at most 10¹⁴, so ΣS × 10,000 and
// every sum of values or prices stays inside int64.
const (
	maxSpheres       = 100
	maxSphereCapital = 10_000_000_000
	maxSphereSRateBP = 1_000_000 // 10,000%
)

// outlays checks the input and computes each sphere, with the constant capital
// it uses up.
func (req generalRateRequest) outlays() ([]avgprofit.SphereOutlay, error) {
	if len(req.Spheres) > maxSpheres {
		return nil, fmt.Errorf("at most %d spheres are allowed", maxSpheres)
	}
	if req.CommercialCapital < 0 || req.CommercialCapital > maxSphereCapital {
		return nil, fmt.Errorf("commercial_capital must be between 0 and %d", maxSphereCapital)
	}
	out := make([]avgprofit.SphereOutlay, 0, len(req.Spheres))
	for i, inp := range req.Spheres {
		name := inp.Name
		if name == "" {
			name = fmt.Sprintf("sphere %d", i+1)
		}
		switch {
		case inp.C < 0 || inp.V < 0 || inp.SRate < 0:
			return nil, fmt.Errorf("%s: c, v, and s_rate must be non-negative", name)
		case inp.V > inp.C:
			return nil, fmt.Errorf("%s: variable capital v cannot exceed total capital c", name)
		case inp.C > maxSphereCapital || inp.SRate > maxSphereSRateBP:
			return nil, fmt.Errorf("%s: c may be at most %d and s_rate at most %d", name, maxSphereCapital, maxSphereSRateBP)
		}
		sphere := avgprofit.ComputeProductionSphere(
			inp.Name,
			avgprofit.TotalCapital(inp.C),
			avgprofit.VariableCapital(inp.V),
			avgprofit.RateOfSurplusValue(inp.SRate),
		)
		if inp.surplus != nil {
			// Bounded like a stated rate, so that ΣS keeps within int64.
			s := *inp.surplus
			if s < 0 || (s > 0 && inp.V == 0) || s > inp.V*(maxSphereSRateBP/10000) {
				return nil, fmt.Errorf("%s: the circuit's surplus-value is out of range for its variable capital", name)
			}
			sphere = avgprofit.ComputeProductionSphereFromSurplus(
				inp.Name, avgprofit.TotalCapital(inp.C), avgprofit.VariableCapital(inp.V), avgprofit.SurplusValue(s))
		}
		outlay := avgprofit.SphereOutlay{Sphere: sphere, UsedUpConstant: sphere.ConstantCapital}
		if inp.UsedUpC != nil {
			outlay.UsedUpConstant = avgprofit.ConstantCapital(*inp.UsedUpC)
		}
		if err := outlay.Validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out = append(out, outlay)
	}
	return out, nil
}

// CreateGeneralProfitRate handles POST /v1/avgprofit/general-rate — compute
// the capital-weighted general rate over the supplied spheres and persist it.
// Returns 400 on bad JSON, 422 if any sphere is invalid, 201 + Location on success.
func (h *Handler) CreateGeneralProfitRate(w http.ResponseWriter, r *http.Request) {
	var req generalRateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !h.resolveRateSources(w, r, &req) {
		return
	}
	outlays, err := req.outlays()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	spheres := make([]avgprofit.ProductionSphere, len(outlays))
	for i, o := range outlays {
		spheres[i] = o.Sphere
	}

	g := avgprofit.ComputeGeneralProfitRateWithCommercial(spheres, avgprofit.TotalCapital(req.CommercialCapital))
	saved, err := h.Store.CreateGeneralProfitRate(r.Context(), g)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Location", "/v1/avgprofit/general-rate/"+string(saved.ID))
	writeJSON(w, http.StatusCreated, saved)
}

// GetGeneralProfitRate handles GET /v1/avgprofit/general-rate/{id}.
func (h *Handler) GetGeneralProfitRate(w http.ResponseWriter, r *http.Request) {
	id := avgprofit.GeneralProfitRateID(r.PathValue("id"))
	g, err := h.Store.GetGeneralProfitRate(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

// ComputeSocialAggregate handles POST /v1/avgprofit/social-aggregate — pure
// compute only (no store). Returns 200 with GeneralRateAggregate, 400 on bad
// JSON, and 422 if any sphere is invalid.
func (h *Handler) ComputeSocialAggregate(w http.ResponseWriter, r *http.Request) {
	var req generalRateRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !h.resolveRateSources(w, r, &req) {
		return
	}
	outlays, err := req.outlays()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	agg := avgprofit.ComputeOutlayAggregateWithCommercial(outlays, avgprofit.TotalCapital(req.CommercialCapital))
	writeJSON(w, http.StatusOK, agg)
}

// resolveRateSources fills the spheres and merchant's capital that name stored
// records (#600, R-c82fc7, R-711772), writing the error response itself when it
// cannot. A record may be counted once, and a figure may not be both named and
// stated. Records are in decimal pence, so stated figures beside them must be.
func (h *Handler) resolveRateSources(w http.ResponseWriter, r *http.Request, req *generalRateRequest) bool {
	refuse := func(msg string) bool {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return false
	}
	if len(req.Spheres) > maxSpheres || len(req.CommercialCapitalIDs) > maxSpheres {
		return refuse(fmt.Sprintf("at most %d spheres and %d commercial_capital_ids are allowed", maxSpheres, maxSpheres))
	}
	sources := 0
	for _, stated := range []bool{req.CommercialCapital != 0, len(req.CommercialCapitalIDs) > 0, req.MerchantTurnoverID != "" || req.AnnualPurchases != 0} {
		if stated {
			sources++
		}
	}
	if sources > 1 {
		return refuse("give one of commercial_capital, commercial_capital_ids, or merchant_turnover_id with annual_purchases")
	}

	seen := map[string]bool{}
	for i := range req.Spheres {
		sp := &req.Spheres[i]
		id := strings.ToLower(sp.MoneyCircuitID)
		if id == "" {
			continue
		}
		// The database compares ids loosely (trailing spaces, width), so only
		// plain ids can be told apart here.
		if strings.ContainsFunc(id, func(c rune) bool { return c <= ' ' || c > '~' }) {
			return refuse("money_circuit_id may hold only printable ASCII, without spaces")
		}
		if sp.C != 0 || sp.V != 0 || sp.SRate != 0 {
			return refuse("give a sphere money_circuit_id or c, v and s_rate, not both")
		}
		if seen[id] {
			return refuse("money circuit " + sp.MoneyCircuitID + " is named by two spheres")
		}
		seen[id] = true
		c, ok := h.circuitCapital(w, r, sp.MoneyCircuitID)
		if !ok {
			return false
		}
		s := int64(circuitPence(c.S))
		sp.V, sp.surplus = int64(circuitPence(c.V)), &s
		sp.C = int64(circuitPence(c.C)) + sp.V
	}

	for _, id := range req.CommercialCapitalIDs {
		cc, err := h.Store.GetCommercialCapital(r.Context(), merchant.CommercialCapitalID(id))
		if err != nil {
			return h.refuseRecord(w, "commercial capital "+id, err)
		}
		// Told apart by the stored id, however the caller spelt it.
		key := "cc:" + string(cc.ID)
		if seen[key] {
			return refuse("commercial capital " + id + " is named twice")
		}
		seen[key] = true
		// Each term and the running sum stay within the bound on B.
		if int64(cc.MoneyAdvanced) > maxSphereCapital-req.CommercialCapital {
			return refuse(fmt.Sprintf("commercial capital may be at most %d", maxSphereCapital))
		}
		req.CommercialCapital += int64(cc.MoneyAdvanced)
	}

	if req.MerchantTurnoverID == "" && req.AnnualPurchases == 0 {
		return true
	}
	if req.MerchantTurnoverID == "" || req.AnnualPurchases <= 0 {
		return refuse("merchant_turnover_id and a positive annual_purchases go together")
	}
	mt, err := h.Store.GetMerchantTurnover(r.Context(), merchant.MerchantTurnoverID(req.MerchantTurnoverID))
	if err != nil {
		return h.refuseRecord(w, "merchant turnover "+req.MerchantTurnoverID, err)
	}
	req.CommercialCapital = int64(avgprofit.MerchantCapitalRequired(req.AnnualPurchases, mt.TurnoverCount))
	return true
}

// refuseRecord answers for a named record that could not be read: 422 when
// there is none, as the request is then wrong rather than the address.
func (h *Handler) refuseRecord(w http.ResponseWriter, what string, err error) bool {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusUnprocessableEntity, what+" not found")
		return false
	}
	writeStoreError(w, err)
	return false
}
