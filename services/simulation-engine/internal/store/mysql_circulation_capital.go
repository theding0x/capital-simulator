package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

const circulationCapitalColumns = `id, label, weekly_outlay_pence, weekly_variable_pence,
	working_period_minutes, circulation_period_minutes, year_minutes, created_at`

func (m *MySQL) CreateCirculationCapital(ctx context.Context, c circulation.CirculationCapital) (circulation.CirculationCapital, error) {
	if err := c.Validate(); err != nil {
		return circulation.CirculationCapital{}, err
	}
	if c.ID == "" {
		c.ID = circulation.NewCirculationCapitalID()
	}
	c.CreatedAt = m.now().UTC()
	_, err := m.db.ExecContext(ctx, `INSERT INTO circulation_capitals (`+circulationCapitalColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		string(c.ID), c.Label, int64(c.WeeklyOutlayPence), int64(c.WeeklyVariablePence),
		c.WorkingPeriodMinutes, c.CirculationPeriodMinutes, c.YearMinutes, c.CreatedAt)
	if err != nil {
		if isDuplicateKey(err) {
			return circulation.CirculationCapital{}, ErrAlreadyExists
		}
		return circulation.CirculationCapital{}, err
	}
	return c, nil
}

func scanCirculationCapital(scan func(...any) error) (circulation.CirculationCapital, error) {
	var c circulation.CirculationCapital
	var id string
	var outlay, variable int64
	if err := scan(&id, &c.Label, &outlay, &variable,
		&c.WorkingPeriodMinutes, &c.CirculationPeriodMinutes, &c.YearMinutes, &c.CreatedAt); err != nil {
		return circulation.CirculationCapital{}, err
	}
	c.ID = circulation.CirculationCapitalID(id)
	c.WeeklyOutlayPence, c.WeeklyVariablePence = circulation.Pence(outlay), circulation.Pence(variable)
	return c, nil
}

func (m *MySQL) GetCirculationCapital(ctx context.Context, id circulation.CirculationCapitalID) (circulation.CirculationCapital, error) {
	c, err := scanCirculationCapital(m.db.QueryRowContext(ctx,
		`SELECT `+circulationCapitalColumns+` FROM circulation_capitals WHERE id = ?`, string(id)).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.CirculationCapital{}, ErrNotFound
	}
	return c, err
}

func (m *MySQL) ListCirculationCapitals(ctx context.Context) ([]circulation.CirculationCapital, error) {
	rows, err := m.db.QueryContext(ctx,
		`SELECT `+circulationCapitalColumns+` FROM circulation_capitals ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []circulation.CirculationCapital{}
	for rows.Next() {
		c, err := scanCirculationCapital(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
