package pnode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// ErrNoTurnoverNumber is returned when simulation-engine has no turnover
// number for the turnover: it is unknown, or its number was never computed.
var ErrNoTurnoverNumber = errors.New("pnode: no turnover number recorded for that turnover in simulation-engine")

// TurnoverNumber is a recorded Vol. II turnover number, as the two times it
// was reckoned from, so that n is not rounded twice.
type TurnoverNumber struct {
	YearMinutes         int64
	TurnoverTimeMinutes int64
}

// TurnoverReader reads the recorded turnover number of a turnover, so that the
// annual rate of profit is reckoned on it rather than on a figure the caller
// states (#597, R-dee7fc).
type TurnoverReader interface {
	TurnoverNumberOf(ctx context.Context, turnoverID string) (TurnoverNumber, error)
}

// TurnoverNumberOf reads GET /v1/turnovers/{id}/number.
func (c *Client) TurnoverNumberOf(ctx context.Context, turnoverID string) (TurnoverNumber, error) {
	if turnoverID == "" || turnoverID == "." || turnoverID == ".." {
		return TurnoverNumber{}, errors.New("pnode: turnover id is required")
	}
	u := c.BaseURL + "/v1/turnovers/" + url.PathEscape(turnoverID) + "/number"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return TurnoverNumber{}, err
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return TurnoverNumber{}, fmt.Errorf("pnode: simulation-engine: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return TurnoverNumber{}, fmt.Errorf("%w: %q", ErrNoTurnoverNumber, turnoverID)
	}
	if resp.StatusCode != http.StatusOK {
		return TurnoverNumber{}, fmt.Errorf("pnode: simulation-engine status %d", resp.StatusCode)
	}
	var out struct {
		Year int64 `json:"year_reference_minutes"`
		Time int64 `json:"turnover_time_minutes"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return TurnoverNumber{}, fmt.Errorf("pnode: decode simulation-engine response: %w", err)
	}
	return TurnoverNumber{YearMinutes: out.Year, TurnoverTimeMinutes: out.Time}, nil
}
