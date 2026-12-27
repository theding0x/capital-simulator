package store

import (
	"cmp"
	"context"
	"slices"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
)

func (m *Memory) CreateCirculationCapital(_ context.Context, c circulation.CirculationCapital) (circulation.CirculationCapital, error) {
	if err := c.Validate(); err != nil {
		return circulation.CirculationCapital{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if c.ID == "" {
		c.ID = circulation.NewCirculationCapitalID()
	}
	if _, ok := m.circulationCapitals[c.ID]; ok {
		return circulation.CirculationCapital{}, ErrAlreadyExists
	}
	c.CreatedAt = m.now().UTC()
	m.circulationCapitals[c.ID] = c
	return c, nil
}

func (m *Memory) GetCirculationCapital(_ context.Context, id circulation.CirculationCapitalID) (circulation.CirculationCapital, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.circulationCapitals[id]
	if !ok {
		return circulation.CirculationCapital{}, ErrNotFound
	}
	return c, nil
}

func (m *Memory) ListCirculationCapitals(_ context.Context) ([]circulation.CirculationCapital, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []circulation.CirculationCapital{}
	for _, c := range m.circulationCapitals {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b circulation.CirculationCapital) int {
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}
