package httpapi

import (
	"fmt"
	"net/http"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/avgprofit"
)

// generalRateRequest is the body for POST /v1/avgprofit/general-rate and
// POST /v1/avgprofit/social-aggregate. The caller supplies a slice of spheres;
// each sphere is computed server-side by ComputeProductionSphere.
type generalRateRequest struct {
	Spheres []sphereInput `json:"spheres"`
	// CommercialCapital is merchant's capital, which shares in ΣS without
	// producing any (Ch. 17). Omitted means none.
	CommercialCapital int64 `json:"commercial_capital"`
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
	outlays, err := req.outlays()
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	agg := avgprofit.ComputeOutlayAggregateWithCommercial(outlays, avgprofit.TotalCapital(req.CommercialCapital))
	writeJSON(w, http.StatusOK, agg)
}
