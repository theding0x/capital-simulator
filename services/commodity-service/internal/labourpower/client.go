// Package labourpower reads purchases of labour-power from agent-service, so
// that v is read from where the labour-power was bought (#597, R-0a8cac).
package labourpower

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

	"github.com/theding0x/capital-simulator/pkg/value"
)

var (
	// ErrPurchaseNotFound is agent-service's 404 for the purchase.
	ErrPurchaseNotFound = errors.New("labourpower: no such labour-power purchase in agent-service")
	// ErrInvalidPurchaseID is an id that is not a 24-character hex id.
	ErrInvalidPurchaseID = errors.New("labourpower: labour_power_purchase_id must be a 24-character hex id")
)

var hexID = regexp.MustCompile(`^[0-9a-f]{24}$`)

// Purchase is the part of agent-service's LabourPowerPurchase read here: the
// wage of one day in labour-time.
type Purchase struct {
	WageMinutes *value.LabourMinutes `json:"wage_minutes"`
}

// Client fetches purchases from agent-service.
type Client struct {
	baseURL string
	http    *http.Client
}

// New returns a Client with a short timeout that follows no redirects.
func New(agentURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(agentURL, "/"),
		http: &http.Client{
			Timeout:       5 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// GetPurchase reads GET /v1/labour-power/purchases/{id}.
func (c *Client) GetPurchase(ctx context.Context, id string) (Purchase, error) {
	if !hexID.MatchString(id) {
		return Purchase{}, ErrInvalidPurchaseID
	}
	u := c.baseURL + "/v1/labour-power/purchases/" + url.PathEscape(id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Purchase{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return Purchase{}, fmt.Errorf("labourpower: get purchase: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return Purchase{}, ErrPurchaseNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return Purchase{}, fmt.Errorf("labourpower: get purchase: status %d", resp.StatusCode)
	}
	var p Purchase
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&p); err != nil {
		return Purchase{}, fmt.Errorf("labourpower: decode purchase: %w", err)
	}
	if p.WageMinutes == nil {
		return Purchase{}, errors.New("labourpower: purchase carries no wage_minutes")
	}
	return p, nil
}
