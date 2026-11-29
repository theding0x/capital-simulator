package httpapi

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// maxLabourScenarioCompareBody caps the request: two scenarios of four numbers
// each, well under 1 KiB when written out, and the endpoint is open to guests.
const maxLabourScenarioCompareBody = 4 << 10

// compareScenarioRequest is one side of the comparison, in the flat shape
// POST /v1/labour-scenarios takes, without its reserve-army fields: a
// reserve army is not one of Ch. 17's three magnitudes, so a field for one is
// an unknown field and refused. Every field is a pointer so that an omitted (or
// null) one is told apart from a genuine zero.
type compareScenarioRequest struct {
	WorkingDayMinutes      *int64   `json:"working_day_minutes"`
	NecessaryLabourMinutes *int64   `json:"necessary_labour_minutes"`
	IntensityFactor        *float64 `json:"intensity_factor"`
	ProductivityFactor     *float64 `json:"productivity_factor"`
}

type labourScenarioCompareRequest struct {
	Before *compareScenarioRequest `json:"before"`
	After  *compareScenarioRequest `json:"after"`
}

func (s *compareScenarioRequest) complete() bool {
	return s != nil && s.WorkingDayMinutes != nil && s.NecessaryLabourMinutes != nil &&
		s.IntensityFactor != nil && s.ProductivityFactor != nil
}

// checkMinutes refuses minutes from which the surplus (working day minus
// necessary labour) cannot be formed safely: with both positive and the
// necessary labour no larger than the day, the subtraction cannot overflow.
func (s *compareScenarioRequest) checkMinutes() error {
	working, necessary := *s.WorkingDayMinutes, *s.NecessaryLabourMinutes
	switch {
	case working <= 0:
		return errors.New("working_day_minutes must be positive")
	// Defence in depth: WorkingDay.Validate also refuses necessary <= 0, but scenario's surplus subtraction must never see a non-positive value.
	case necessary <= 0:
		return errors.New("necessary_labour_minutes must be positive")
	case necessary > working:
		return errors.New("necessary_labour_minutes must be <= working_day_minutes")
	}
	return nil
}

// scenario builds the LabourScenario for a side whose fields are all present and
// whose minutes passed checkMinutes. The factors are passed on exactly as sent:
// unlike POST /v1/labour-scenarios, which reads a zero factor as 1, a zero here
// is left for the scenario's own validation to refuse.
func (s *compareScenarioRequest) scenario() agent.LabourScenario {
	return agent.LabourScenario{
		WorkingDay: agent.WorkingDay{
			NecessaryLabourMinutes: agent.NecessaryLabourMinutes(*s.NecessaryLabourMinutes),
			SurplusLabourMinutes:   agent.SurplusLabourMinutes(*s.WorkingDayMinutes - *s.NecessaryLabourMinutes),
		},
		Intensity:    agent.LabourIntensity{Factor: *s.IntensityFactor},
		Productivity: agent.LabourProductivity{Factor: *s.ProductivityFactor},
	}
}

// compareSide turns one side of the request into a scenario, or says what is
// wrong with it in the same "<side> scenario: ..." form AttributeChange gives
// its own errors.
func compareSide(side string, req *compareScenarioRequest) (agent.LabourScenario, error) {
	if !req.complete() {
		return agent.LabourScenario{}, fmt.Errorf("%s scenario: working_day_minutes, necessary_labour_minutes, intensity_factor and productivity_factor are required", side)
	}
	if err := req.checkMinutes(); err != nil {
		return agent.LabourScenario{}, fmt.Errorf("%s scenario: %w", side, err)
	}
	return req.scenario(), nil
}

// CompareLabourScenarios handles POST /v1/labour-scenarios/compare [Ch.17] —
// stateless: which of the three magnitudes (productiveness, intensity, length of
// the working day) differ between two scenarios, and in what order the value
// created, the value of labour-power and surplus-value follow from the one that
// moved.
//
// Shape errors (a missing field, minutes that do not fit together) are reported
// before domain errors, the before side first. Every refusal is a 400.
func (h *Handler) CompareLabourScenarios(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLabourScenarioCompareBody)
	result, err := attributeRequestedChange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// attributeRequestedChange decodes the request and compares its two scenarios.
// Every error it returns is the caller's to correct.
func attributeRequestedChange(r *http.Request) (agent.ChangeAttribution, error) {
	var req labourScenarioCompareRequest
	if err := decodeJSON(r, &req); err != nil {
		return agent.ChangeAttribution{}, err
	}
	before, err := compareSide("before", req.Before)
	if err != nil {
		return agent.ChangeAttribution{}, err
	}
	after, err := compareSide("after", req.After)
	if err != nil {
		return agent.ChangeAttribution{}, err
	}
	return agent.AttributeChange(before, after)
}
