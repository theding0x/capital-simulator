// Package circuits resolves, in simulation-engine, the commodity-capital C′
// that a selling phase throws on the market (#564).
//
// C′ is one thing seen from two sides. simulation-engine holds it as value:
// the circuit of commodity-capital and its W(C′) (Vol. II Ch. 3). market-service
// holds it as a body in circulation, subject to the time of sale and to
// spoilage (Ch. 5). Before this package the two sides were joined only by an
// opaque label, so a selling phase could name a circuit that did not exist and
// assert any value for it. Here market-service asks simulation-engine instead
// of trusting the caller, and converts W(C′) at the boundary from
// simulation-engine's decimal pence (100 per £1) to canonical pence (240 per
// £1).
package circuits

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
)

// simulationPencePerPound is the scale of simulation-engine's circulation.Pence.
const simulationPencePerPound = 100

var (
	// ErrUnknownCommodityCircuit: simulation-engine has no such circuit, so
	// there is no C′ to sell.
	ErrUnknownCommodityCircuit = errors.New("circuits: commodity circuit not found in simulation-engine")
	// ErrUnknownIndustrialCapital: simulation-engine has no such capital.
	ErrUnknownIndustrialCapital = errors.New("circuits: industrial capital not found in simulation-engine")
)

// Client calls simulation-engine's read endpoints for circuits.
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
			// Never follow a redirect: any non-200 is a failed lookup.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

type commodityCircuitResponse struct {
	Realisation struct {
		CommodityValuePence *int64 `json:"commodity_value_pence"`
	} `json:"realisation"`
}

type industrialCapitalResponse struct {
	CommodityCircuitID string `json:"commodity_circuit_id"`
}

// CommodityCapitalValue returns W(C′) of the commodity circuit id, as
// simulation-engine computes it (Initial.Total()), in canonical pence.
func (c *Client) CommodityCapitalValue(ctx context.Context, id circulation.CommodityCircuitID) (circulation.Pence, error) {
	body, err := c.get(ctx, "/v1/commodity-circuits/", string(id), ErrUnknownCommodityCircuit)
	if err != nil {
		return 0, err
	}
	var out commodityCircuitResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return 0, fmt.Errorf("circuits: decode simulation-engine response: %w", err)
	}
	v := out.Realisation.CommodityValuePence
	if v == nil {
		return 0, errors.New("circuits: simulation-engine response has no realisation.commodity_value_pence")
	}
	if *v < 0 || *v > math.MaxInt64/money.PencePerPound {
		return 0, fmt.Errorf("circuits: simulation-engine returned an unrepresentable W(C′) %d", *v)
	}
	return money.Rescale(*v, simulationPencePerPound), nil
}

// SurplusValueOf returns the s of the commodity circuit's opening C′, derived
// by simulation-engine from living labour, in canonical pence.
func (c *Client) SurplusValueOf(ctx context.Context, id circulation.CommodityCircuitID) (circulation.Pence, error) {
	body, err := c.get(ctx, "/v1/commodity-circuits/", string(id), ErrUnknownCommodityCircuit)
	if err != nil {
		return 0, err
	}
	var out struct {
		Initial struct {
			SurplusPence *int64 `json:"surplus_pence"`
		} `json:"initial"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return 0, fmt.Errorf("circuits: decode simulation-engine response: %w", err)
	}
	s := out.Initial.SurplusPence
	if s == nil {
		return 0, errors.New("circuits: simulation-engine response has no initial.surplus_pence")
	}
	if *s < 0 || *s > math.MaxInt64/money.PencePerPound {
		return 0, fmt.Errorf("circuits: simulation-engine returned an unrepresentable s %d", *s)
	}
	return money.Rescale(*s, simulationPencePerPound), nil
}

// CommodityCircuitOf returns the commodity circuit that the industrial
// capital id names: the circuit in which this capital's C′ appears. It is
// empty when the capital names none.
func (c *Client) CommodityCircuitOf(ctx context.Context, id circulation.IndustrialCapitalID) (circulation.CommodityCircuitID, error) {
	body, err := c.get(ctx, "/v1/industrial-capitals/", string(id), ErrUnknownIndustrialCapital)
	if err != nil {
		return "", err
	}
	var out industrialCapitalResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("circuits: decode simulation-engine response: %w", err)
	}
	return circulation.CommodityCircuitID(out.CommodityCircuitID), nil
}

// get returns the body of a 200 answer to GET prefix+id, at most 1 MiB.
func (c *Client) get(ctx context.Context, prefix, id string, notFound error) ([]byte, error) {
	if id == "" || id == "." || id == ".." {
		return nil, errors.New("circuits: id is required")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+prefix+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("circuits: simulation-engine: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w: %q", notFound, id)
	}
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("circuits: simulation-engine status %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
}
