// Package moneycircuit reads completed money circuits (Vol. II Ch. 1) from
// simulation-engine.
package moneycircuit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

var (
	// ErrNotFound: simulation-engine has no such circuit.
	ErrNotFound = errors.New("moneycircuit: no such money circuit")
	// ErrInvalidID: the id is not 96-bit hex.
	ErrInvalidID = errors.New("moneycircuit: money_circuit_id must be 24 hex characters")
)

// closedMoment is simulation-engine's CircuitMoment for a circuit at M′.
const closedMoment = "M-prime"

var hexID = regexp.MustCompile(`^[0-9a-f]{24}$`)

// Client fetches money circuits from simulation-engine.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// New returns a Client with a short timeout.
func New(baseURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTP: &http.Client{
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// GetCompleted reads GET /v1/money-circuits/{id} and returns the circuit's M
// and M′; agent.ErrMoneyCircuitOpen if it has not closed.
func (c *Client) GetCompleted(ctx context.Context, id string) (agent.CompletedMoneyCircuit, error) {
	var none agent.CompletedMoneyCircuit
	if !hexID.MatchString(id) {
		return none, ErrInvalidID
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/v1/money-circuits/"+url.PathEscape(id), nil)
	if err != nil {
		return none, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return none, fmt.Errorf("moneycircuit: get: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return none, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return none, fmt.Errorf("moneycircuit: get: status %d", resp.StatusCode)
	}
	var body struct {
		ID      string `json:"id"`
		Moment  string `json:"moment"`
		Advance struct {
			Amount  agent.Pence `json:"amount"`
			AgentID agent.ID    `json:"agent_id"`
		} `json:"advance"`
		Realisation *struct {
			RealisedPence agent.Pence `json:"realised_pence"`
		} `json:"realisation"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil {
		return none, fmt.Errorf("moneycircuit: decode: %w", err)
	}
	// The id is what makes a money circuit count once, so it must be the one
	// asked for.
	if body.ID != id {
		return none, fmt.Errorf("moneycircuit: asked for %s, got %q", id, body.ID)
	}
	if body.Moment != closedMoment || body.Realisation == nil {
		return none, agent.ErrMoneyCircuitOpen
	}
	return agent.CompletedMoneyCircuit{
		ID:        body.ID,
		AgentID:   body.Advance.AgentID,
		MAdvanced: body.Advance.Amount,
		MReturned: body.Realisation.RealisedPence,
	}, nil
}
