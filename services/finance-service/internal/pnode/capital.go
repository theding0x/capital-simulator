package pnode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/value"
)

// minutesPerSimulationPenny is the MELT at the 100 pence to the pound of
// simulation-engine's money-circuit amounts: 24 labour-minutes, exactly.
const minutesPerSimulationPenny = money.LabourMinutesPerPound / 100

// ErrNoProduction is returned when a money-circuit has no surplus-value to
// measure against its advance: P and C′ must both be recorded.
var ErrNoProduction = errors.New("pnode: money circuit has not produced; c, v and s are not yet all recorded")

// Capital is the decomposition a money-circuit actually advanced and produced,
// in labour-time: the c and v that M—C bought and P consumed, and the s that
// stands in C′ (Vol. II Ch. 1).
type Capital struct {
	C value.LabourMinutes
	V value.LabourMinutes
	S value.LabourMinutes
}

// CapitalReader reads the c, v and s of a money-circuit, so that the rate of
// profit is reckoned on the capital of the circuit it describes rather than on
// figures the caller states (#597, R-dee7fc).
type CapitalReader interface {
	CapitalOf(ctx context.Context, moneyCircuitID string) (Capital, error)
}

// CapitalOf reads the productive state and commodity-capital of the circuit.
func (c *Client) CapitalOf(ctx context.Context, moneyCircuitID string) (Capital, error) {
	if moneyCircuitID == "" || moneyCircuitID == "." || moneyCircuitID == ".." {
		return Capital{}, errors.New("pnode: money circuit id is required")
	}
	u := c.BaseURL + "/v1/money-circuits/" + url.PathEscape(moneyCircuitID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Capital{}, err
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return Capital{}, fmt.Errorf("pnode: simulation-engine: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return Capital{}, fmt.Errorf("%w: %q", ErrUnknownCircuit, moneyCircuitID)
	}
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return Capital{}, fmt.Errorf("pnode: simulation-engine status %d: %s", resp.StatusCode, msg)
	}
	var out struct {
		Productive *struct {
			ConstantPence int64 `json:"constant_pence"`
			VariablePence int64 `json:"variable_pence"`
		} `json:"productive"`
		Commodity *struct {
			ValueSurplus int64 `json:"value_surplus"`
		} `json:"commodity"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return Capital{}, fmt.Errorf("pnode: decode simulation-engine response: %w", err)
	}
	if out.Productive == nil || out.Commodity == nil {
		return Capital{}, ErrNoProduction
	}
	minutes := func(pence int64) (value.LabourMinutes, error) {
		if pence < 0 || pence > math.MaxInt64/minutesPerSimulationPenny {
			return 0, fmt.Errorf("pnode: simulation-engine returned an amount out of range: %d", pence)
		}
		return value.LabourMinutes(pence * minutesPerSimulationPenny), nil
	}
	var cp Capital
	if cp.C, err = minutes(out.Productive.ConstantPence); err != nil {
		return Capital{}, err
	}
	if cp.V, err = minutes(out.Productive.VariablePence); err != nil {
		return Capital{}, err
	}
	if cp.S, err = minutes(out.Commodity.ValueSurplus); err != nil {
		return Capital{}, err
	}
	return cp, nil
}
