// Package valuation asks commodity-service for the value of a quantity of a
// commodity, so that market-service can check an exchange of equivalents
// against the commodity's socially necessary labour-time rather than against
// magnitudes the caller asserts (#559, R-9ae730).
//
// The Ch. 2 spec invariant is Exchange.RealisedValue == commodity.Value(QtyA)
// == commodity.Value(QtyB): the value realised in exchange is the value the
// commodity already has, determined in production (Ch. 1), not in the market.
package valuation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
)

// ErrUnknownCommodity is returned when commodity-service has no commodity with
// the given ID: there is no value to realise.
var ErrUnknownCommodity = errors.New("valuation: commodity not found in commodity-service")

// Client calls commodity-service's POST /v1/commodities/{id}/value.
type Client struct {
	CommodityBaseURL string
	HTTP             *http.Client
}

// New returns a Client for the commodity-service at baseURL.
func New(baseURL string) *Client {
	return &Client{
		CommodityBaseURL: strings.TrimRight(baseURL, "/"),
		HTTP: &http.Client{
			Timeout: 5 * time.Second,
			// Never follow a redirect: any non-200 is a failed valuation.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

type valueRequest struct {
	Quantity float64 `json:"quantity"`
}

type valueResponse struct {
	Value int64 `json:"value"`
}

// ValueOf returns the value, in labour-minutes, of qty units of the commodity
// id, as commodity-service computes it from the commodity's SNLT
// (commodity.Value: round(SNLT per unit × qty)).
func (c *Client) ValueOf(ctx context.Context, id market.CommodityID, qty float64) (market.RealisedValue, error) {
	if id.IsZero() || id == "." || id == ".." {
		return 0, errors.New("valuation: commodity id is required")
	}
	if !(qty > 0) {
		return 0, errors.New("valuation: quantity must be positive")
	}
	body, err := json.Marshal(valueRequest{Quantity: qty})
	if err != nil {
		return 0, err
	}
	u := c.CommodityBaseURL + "/v1/commodities/" + url.PathEscape(string(id)) + "/value"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("valuation: commodity-service: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return 0, fmt.Errorf("%w: %q", ErrUnknownCommodity, id)
	}
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return 0, fmt.Errorf("valuation: commodity-service status %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var out valueResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return 0, fmt.Errorf("valuation: decode commodity-service response: %w", err)
	}
	if out.Value < 0 {
		return 0, fmt.Errorf("valuation: commodity-service returned a negative value %d", out.Value)
	}
	return market.RealisedValue(out.Value), nil
}
