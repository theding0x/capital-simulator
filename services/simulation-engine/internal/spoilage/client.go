// Package spoilage asks market-service whether the C′ of a commodity circuit
// spoiled in circulation (#564).
//
// C′ is one thing seen from two sides: simulation-engine holds its value and
// records its realisation, market-service holds the body in circulation and
// records its spoilage. "The limit of the circulation time of a
// commodity-capital imposed by the spoiling of the body of the commodity is
// the absolute limit of this part of the time of circulation" (Vol. II
// Ch. 5): a C′ whose body spoiled was never turned into money, so
// simulation-engine must not record its realisation. market-service is the
// authority for spoilage; simulation-engine reads it rather than holding a
// copy that could disagree.
package spoilage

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

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

// Client calls market-service's GET /v1/value-losses.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// New returns a Client for the market-service at baseURL.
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

// Spoiled reports whether market-service holds a value-loss for a selling
// phase that sold the C′ of commodity circuit id. Any failure is an error,
// never "not spoiled".
func (c *Client) Spoiled(ctx context.Context, id circulation.CommodityCircuitID) (bool, error) {
	if id.IsZero() {
		return false, errors.New("spoilage: commodity circuit id is required")
	}
	u := c.BaseURL + "/v1/value-losses?commodity_circuit_id=" + url.QueryEscape(string(id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return false, err
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("spoilage: market-service: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return false, fmt.Errorf("spoilage: market-service status %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var losses []json.RawMessage
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&losses); err != nil {
		return false, fmt.Errorf("spoilage: decode market-service response: %w", err)
	}
	return len(losses) > 0, nil
}
