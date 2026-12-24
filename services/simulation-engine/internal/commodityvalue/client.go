// Package commodityvalue is simulation-engine's read of commodity-service's
// valuation (#597, R-0a8cac). The money circuit's means leg, and through it
// the c that enters P, is the value of the means of production bought, rather
// than a number the caller states. It is the counterpart of the labourpower
// client, which sources v.
package commodityvalue

import (
	"bytes"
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

	"github.com/theding0x/capital-simulator/pkg/value"
)

var (
	// ErrUnknownCommodity is commodity-service's 404 for the commodity.
	ErrUnknownCommodity = errors.New("commodityvalue: no such commodity in commodity-service")
	// ErrInvalidRequest is an empty commodity id or a quantity that is not a
	// positive number.
	ErrInvalidRequest = errors.New("commodityvalue: means_commodity_id and a positive means_quantity are required")
)

// Client calls commodity-service's POST /v1/commodities/{id}/value.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// New returns a Client with a short timeout.
func New(baseURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTP: &http.Client{
			Timeout: 5 * time.Second,
			// A value is read from the configured commodity-service only.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// ValueOf returns the value, in labour-time, of qty units of the commodity.
func (c *Client) ValueOf(ctx context.Context, id string, qty float64) (value.ConstantCapital, error) {
	if id == "" || id == "." || id == ".." || !(qty > 0) || math.IsInf(qty, 0) {
		return 0, ErrInvalidRequest
	}
	body, err := json.Marshal(struct {
		Quantity float64 `json:"quantity"`
	}{qty})
	if err != nil {
		return 0, err
	}
	u := c.BaseURL + "/v1/commodities/" + url.PathEscape(id) + "/value"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, fmt.Errorf("commodityvalue: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return 0, ErrUnknownCommodity
	}
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return 0, fmt.Errorf("commodityvalue: status %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	var out struct {
		Value int64 `json:"value"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return 0, fmt.Errorf("commodityvalue: decode: %w", err)
	}
	if out.Value < 0 {
		return 0, fmt.Errorf("commodityvalue: negative value %d", out.Value)
	}
	return value.ConstantCapital(out.Value), nil
}
