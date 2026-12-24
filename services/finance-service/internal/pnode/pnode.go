// Package pnode lets finance-service read the surplus-value actually produced
// in the productive process P, as simulation-engine records it on a
// money-circuit's commodity-capital C′ (Vol. II Ch. 1, R-4a1fcc).
//
// Interest and the money-dealer's profit are distributions of surplus-value,
// not additions to it: the value is produced in P and only parcelled out at M
// (Vol. III Ch. 21 and Ch. 19). The distribution layer therefore needs a
// handle on the produced magnitude so that a claim upon it can be checked
// against what P actually yielded, rather than against a figure asserted by
// the caller. The surplus is converted through the MELT (ADR 0001) so that it
// is available both as money and as labour-time.
package pnode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// simulationPencePerPound is the scale of simulation-engine's money-circuit
// amounts (circulation.Pence). It is named here so that a change of scale on
// either side of the seam is made as a conversion, not assumed away.
const simulationPencePerPound = 100

// fromScale converts an amount reckoned at perPound units to the pound into
// decimal pence, rounding half up. Amounts here are never negative.
func fromScale(amount, perPound int64) decpence.Pence {
	whole, rest := amount/perPound, amount%perPound
	return decpence.Pence(whole*decpence.PerPound + (rest*decpence.PerPound+perPound/2)/perPound)
}

// ErrUnknownCircuit is returned when simulation-engine has no money-circuit
// with the given ID.
var ErrUnknownCircuit = errors.New("pnode: money circuit not found in simulation-engine")

// ErrNoCommodity is returned when the circuit has not yet reached C′: until
// the productive process has issued in commodity-capital, no surplus-value
// has been produced for anyone to claim.
var ErrNoCommodity = errors.New("pnode: money circuit has no commodity-capital C′ yet; no surplus-value has been produced")

// Surplus is the surplus-value of a money-circuit in its two stages: produced
// in P and embodied in C′, and realised in money at M′ (Vol. II Ch. 1).
// Surplus-value becomes distributable profit only at M′: until C′ has been
// sold in full, interest and the money-dealer's profit have nothing to be
// paid out of.
type Surplus struct {
	// Produced is value_surplus of C′: the surplus-value embodied in the
	// commodity-capital, in decimal pence.
	Produced decpence.Pence
	// Pence is the surplus-value realised in money, M′ − M, which is zero until
	// the circuit has closed. It is the ceiling on distributable profit.
	Pence decpence.Pence
	// Minutes is Pence converted at the MELT (ADR 0001).
	Minutes value.LabourMinutes
	// Closed reports that C′—M′ is complete: the circuit has returned to money-form.
	Closed bool
}

// Reader reads the P-node surplus of a money-circuit.
type Reader interface {
	SurplusOf(ctx context.Context, moneyCircuitID string) (Surplus, error)
}

// Client is a Reader over simulation-engine's GET /v1/money-circuits/{id}.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// New returns a Client for the simulation-engine at baseURL.
func New(baseURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTP: &http.Client{
			Timeout: 5 * time.Second,
			// Never follow a redirect: any non-200 is a failed read.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// circuitResponse is the part of simulation-engine's money-circuit body that
// finance-service reads: the commodity-capital C′ and the realisation of C′—M′.
type circuitResponse struct {
	Commodity *struct {
		ValueSurplus int64 `json:"value_surplus"`
	} `json:"commodity"`
	Realisation *struct {
		SurplusRealised int64 `json:"surplus_realised"`
		UnrealisedPence int64 `json:"unrealised_pence"`
		Closed          bool  `json:"closed"`
	} `json:"realisation"`
}

// SurplusOf returns the surplus-value of the circuit: produced (C′) and, once
// the circuit has closed at M′, realised.
func (c *Client) SurplusOf(ctx context.Context, moneyCircuitID string) (Surplus, error) {
	if moneyCircuitID == "" || moneyCircuitID == "." || moneyCircuitID == ".." {
		return Surplus{}, errors.New("pnode: money circuit id is required")
	}
	u := c.BaseURL + "/v1/money-circuits/" + url.PathEscape(moneyCircuitID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Surplus{}, err
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return Surplus{}, fmt.Errorf("pnode: simulation-engine: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Surplus{}, fmt.Errorf("%w: %q", ErrUnknownCircuit, moneyCircuitID)
	}
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return Surplus{}, fmt.Errorf("pnode: simulation-engine status %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var out circuitResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return Surplus{}, fmt.Errorf("pnode: decode simulation-engine response: %w", err)
	}
	if out.Commodity == nil {
		return Surplus{}, ErrNoCommodity
	}
	if out.Commodity.ValueSurplus < 0 {
		return Surplus{}, fmt.Errorf("pnode: simulation-engine returned a negative value_surplus %d", out.Commodity.ValueSurplus)
	}
	s := Surplus{Produced: fromScale(out.Commodity.ValueSurplus, simulationPencePerPound)}
	if rl := out.Realisation; rl != nil && rl.Closed {
		realised := rl.SurplusRealised
		if realised < 0 {
			realised = 0 // M′ below M: nothing was valorised, nothing is distributable
		}
		s.Closed = true
		s.Pence = fromScale(realised, simulationPencePerPound)
		s.Minutes = s.Pence.LabourMinutes()
	}
	return s, nil
}
