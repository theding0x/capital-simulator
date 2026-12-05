package httpapi

import (
	"net/http"
	"strconv"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
)

// queryInt64 reads a required int64 query parameter.
func queryInt64(r *http.Request, name string) (int64, bool) {
	v, err := strconv.ParseInt(r.URL.Query().Get(name), 10, 64)
	return v, err == nil
}

// GetMoneyCapitalAdvance handles GET /v1/money-capital-advance: the
// money-capital a business must hold for M—C and advance against the return
// of its money (Vol. II Ch. 14, #526, R-87a02c). Pure compute; nothing is
// stored.
func (h *Handler) GetMoneyCapitalAdvance(w http.ResponseWriter, r *http.Request) {
	var in circulation.MoneyCapitalAdvance
	for _, p := range []struct {
		name string
		dst  *int64
	}{
		{"wages_pence_per_day", (*int64)(&in.WagesPencePerDay)},
		{"materials_pence_per_day", (*int64)(&in.MaterialsPencePerDay)},
		{"wage_interval_days", &in.WageIntervalDays},
		{"supply_renewal_days", &in.SupplyRenewalDays},
		{"return_days", &in.ReturnDays},
	} {
		v, ok := queryInt64(r, p.name)
		if !ok {
			writeError(w, http.StatusBadRequest, p.name+" must be an integer")
			return
		}
		*p.dst = v
	}
	out, err := in.Compute()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// GetCirculationSpeedEffect handles GET /v1/circulation-speed-effect: the
// money-capital a change in the lag rate sets free or ties up on one route
// (Vol. II Ch. 14, #526, R-f03bc3). Pure compute; nothing is stored.
func (h *Handler) GetCirculationSpeedEffect(w http.ResponseWriter, r *http.Request) {
	var (
		imp      circulation.CirculationSpeedImprovement
		distance int64
		outlay   int64
	)
	for _, p := range []struct {
		name string
		dst  *int64
	}{
		{"old_lag_minutes_per_km", &imp.OldLagMinutesPerKm},
		{"new_lag_minutes_per_km", &imp.NewLagMinutesPerKm},
		{"distance_meters", &distance},
		{"outlay_pence_per_day", &outlay},
	} {
		v, ok := queryInt64(r, p.name)
		if !ok {
			writeError(w, http.StatusBadRequest, p.name+" must be an integer")
			return
		}
		*p.dst = v
	}
	out, err := imp.MoneyCapitalEffect(distance, circulation.Pence(outlay))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}
