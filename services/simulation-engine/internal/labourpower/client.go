// Package labourpower is simulation-engine's read of agent-service's
// purchases of labour-power (#526, R-60a603). The money circuit's labour leg,
// and through it the v that enters P, is the v the purchase advanced, rather
// than a number the caller states. It mirrors the piecewage and productivity
// clients, which reach agent-service the same way.
package labourpower

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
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
	// ErrInvalidPurchase is a purchase whose wage bill cannot be v.
	ErrInvalidPurchase = errors.New("labourpower: purchase has a negative wage, no contract days, or a wage bill too large")
)

// Purchase is the part of agent-service's LabourPowerPurchase that the
// circuit reads.
type Purchase struct {
	ID           string              `json:"id"`
	SellerID     string              `json:"seller_id"`
	BuyerID      string              `json:"buyer_id"`
	WageMinutes  value.LabourMinutes `json:"wage_minutes"`
	ContractDays int64               `json:"contract_days"`
	// CapacityMinutesPerDay is the daily labour-time of the labour-power
	// bought, as the purchase recorded it.
	CapacityMinutesPerDay value.LabourMinutes `json:"capacity_minutes_per_day"`
	// SellerValueMinutes is the seller's value of labour-power per day, and
	// Exchange agent-service's reading of the wage against it (at_value,
	// below_value, above_value, value_unknown).
	SellerValueMinutes value.LabourMinutes `json:"seller_value_minutes"`
	Exchange           string              `json:"exchange"`
}

// VariableCapital is the v the purchase advanced: the daily wage over the
// contract, in labour-time.
func (p Purchase) VariableCapital() (value.VariableCapital, error) {
	if p.WageMinutes < 0 || p.ContractDays <= 0 {
		return 0, ErrInvalidPurchase
	}
	if p.WageMinutes > 0 && p.ContractDays > math.MaxInt64/int64(p.WageMinutes) {
		return 0, ErrInvalidPurchase
	}
	return value.VariableCapital(int64(p.WageMinutes) * p.ContractDays), nil
}

// ErrNoLabourHours: the purchase does not fix a whole number of hours of
// labour-power.
var ErrNoLabourHours = errors.New("labourpower: the purchase's capacity_minutes_per_day × contract_days is not a positive whole number of hours")

// LabourPowerHours is the living labour the purchase acquired: the daily
// capacity over the contract (#601, R-0905ef).
func (p Purchase) LabourPowerHours() (int64, error) {
	c := int64(p.CapacityMinutesPerDay)
	if c <= 0 || p.ContractDays <= 0 || p.ContractDays > math.MaxInt64/c || c*p.ContractDays%60 != 0 {
		return 0, ErrNoLabourHours
	}
	return c * p.ContractDays / 60, nil
}

var hexID = regexp.MustCompile(`^[0-9a-f]{24}$`)

// Client fetches purchases from agent-service.
type Client struct {
	AgentBaseURL string
	HTTP         *http.Client
}

// New returns a Client with a short timeout.
func New(agentURL string) *Client {
	return &Client{
		AgentBaseURL: strings.TrimRight(agentURL, "/"),
		HTTP: &http.Client{
			Timeout: 5 * time.Second,
			// A purchase is read from the configured agent-service only.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// GetPurchase reads GET /v1/labour-power/purchases/{id}.
func (c *Client) GetPurchase(ctx context.Context, id string) (Purchase, error) {
	if !hexID.MatchString(id) {
		return Purchase{}, ErrInvalidPurchaseID
	}
	u := c.AgentBaseURL + "/v1/labour-power/purchases/" + url.PathEscape(id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Purchase{}, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Purchase{}, fmt.Errorf("labourpower: get purchase: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return Purchase{}, ErrPurchaseNotFound
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return Purchase{}, fmt.Errorf("labourpower: get purchase: status %d: %s", resp.StatusCode, string(body))
	}
	var p Purchase
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&p); err != nil {
		return Purchase{}, fmt.Errorf("labourpower: decode purchase: %w", err)
	}
	return p, nil
}
