package store

import (
	"context"
	"sort"
	"sync"

	repro "github.com/theding0x/capital-simulator/services/simulation-engine/internal/reproduction"
)

// memoryExtendedReproduction is the in-memory backing store for Vol. II Ch. 21 types.
type memoryExtendedReproduction struct {
	mu            sync.RWMutex
	schemes       map[repro.ExtendedReproductionSchemeID]extendedReproSchemeRow
	reinvestments map[repro.ExtendedReproductionSchemeID][]repro.Reinvestment
	multiPeriods  map[repro.MultiPeriodSchemeID]repro.MultiPeriodScheme
	compShifts    map[repro.MultiPeriodSchemeID][]repro.CompositionShift
	growthLeads   map[repro.MultiPeriodSchemeID][]repro.DepartmentIGrowthLead
}

// extendedReproSchemeRow stores the scheme root plus the two optional departments.
type extendedReproSchemeRow struct {
	scheme repro.ExtendedReproductionScheme
	deptI  *repro.DepartmentalCapital
	deptII *repro.DepartmentalCapital
}

func newMemoryExtendedReproduction() *memoryExtendedReproduction {
	return &memoryExtendedReproduction{
		schemes:       make(map[repro.ExtendedReproductionSchemeID]extendedReproSchemeRow),
		reinvestments: make(map[repro.ExtendedReproductionSchemeID][]repro.Reinvestment),
		multiPeriods:  make(map[repro.MultiPeriodSchemeID]repro.MultiPeriodScheme),
		compShifts:    make(map[repro.MultiPeriodSchemeID][]repro.CompositionShift),
		growthLeads:   make(map[repro.MultiPeriodSchemeID][]repro.DepartmentIGrowthLead),
	}
}

// assembleExtendedScheme builds an ExtendedReproductionScheme from a row.
// Must be called with the read lock held.
func assembleExtendedScheme(row extendedReproSchemeRow) repro.ExtendedReproductionScheme {
	s := row.scheme
	s.DepartmentI = row.deptI
	s.DepartmentII = row.deptII
	return s
}

// --- ExtendedReproductionScheme ---------------------------------------------

func (m *Memory) CreateExtendedReproductionScheme(_ context.Context, s repro.ExtendedReproductionScheme) (repro.ExtendedReproductionScheme, error) {
	if s.ID == "" {
		s.ID = repro.NewExtendedReproductionSchemeID()
	}
	s.IsBalanced = false
	s.TickCount = 0
	m.extendedRepro.mu.Lock()
	defer m.extendedRepro.mu.Unlock()
	if _, exists := m.extendedRepro.schemes[s.ID]; exists {
		return repro.ExtendedReproductionScheme{}, ErrAlreadyExists
	}
	m.extendedRepro.schemes[s.ID] = extendedReproSchemeRow{scheme: s}
	return s, nil
}

func (m *Memory) GetExtendedReproductionScheme(_ context.Context, id repro.ExtendedReproductionSchemeID) (repro.ExtendedReproductionScheme, error) {
	m.extendedRepro.mu.RLock()
	defer m.extendedRepro.mu.RUnlock()
	row, ok := m.extendedRepro.schemes[id]
	if !ok {
		return repro.ExtendedReproductionScheme{}, ErrNotFound
	}
	return assembleExtendedScheme(row), nil
}

func (m *Memory) ListExtendedReproductionSchemes(_ context.Context, period string) ([]repro.ExtendedReproductionScheme, error) {
	m.extendedRepro.mu.RLock()
	defer m.extendedRepro.mu.RUnlock()
	out := make([]repro.ExtendedReproductionScheme, 0, len(m.extendedRepro.schemes))
	for _, row := range m.extendedRepro.schemes {
		s := assembleExtendedScheme(row)
		if period != "" && s.Period != period {
			continue
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return string(out[i].ID) < string(out[j].ID) })
	return out, nil
}

// --- DepartmentalCapital ----------------------------------------------------

func (m *Memory) AddExtendedDepartmentToScheme(_ context.Context, schemeID repro.ExtendedReproductionSchemeID, dept repro.DepartmentalCapital) (repro.DepartmentalCapital, error) {
	if err := dept.Validate(); err != nil {
		return repro.DepartmentalCapital{}, err
	}
	if dept.ID == "" {
		dept.ID = repro.NewDepartmentalCapitalID()
	}
	m.extendedRepro.mu.Lock()
	defer m.extendedRepro.mu.Unlock()
	row, ok := m.extendedRepro.schemes[schemeID]
	if !ok {
		return repro.DepartmentalCapital{}, ErrNotFound
	}
	switch dept.Department {
	case repro.DepartmentI:
		if row.deptI != nil {
			return repro.DepartmentalCapital{}, ErrAlreadyExists
		}
		row.deptI = &dept
	case repro.DepartmentII:
		if row.deptII != nil {
			return repro.DepartmentalCapital{}, ErrAlreadyExists
		}
		row.deptII = &dept
	default:
		return repro.DepartmentalCapital{}, repro.ErrInvalidDepartment
	}
	m.extendedRepro.schemes[schemeID] = row
	return dept, nil
}

// --- Reinvestment -----------------------------------------------------------

func (m *Memory) CreateReinvestment(_ context.Context, schemeID repro.ExtendedReproductionSchemeID, r repro.Reinvestment) (repro.Reinvestment, error) {
	if r.ID == "" {
		r.ID = repro.NewReinvestmentID()
	}
	r.SchemeID = schemeID
	m.extendedRepro.mu.Lock()
	defer m.extendedRepro.mu.Unlock()
	if _, ok := m.extendedRepro.schemes[schemeID]; !ok {
		return repro.Reinvestment{}, ErrNotFound
	}
	m.extendedRepro.reinvestments[schemeID] = append(m.extendedRepro.reinvestments[schemeID], r)
	return r, nil
}

func (m *Memory) ListReinvestments(_ context.Context, schemeID repro.ExtendedReproductionSchemeID) ([]repro.Reinvestment, error) {
	m.extendedRepro.mu.RLock()
	defer m.extendedRepro.mu.RUnlock()
	if _, ok := m.extendedRepro.schemes[schemeID]; !ok {
		return nil, ErrNotFound
	}
	src := m.extendedRepro.reinvestments[schemeID]
	out := make([]repro.Reinvestment, len(src))
	copy(out, src)
	sort.Slice(out, func(i, j int) bool { return out[i].CycleNumber < out[j].CycleNumber })
	return out, nil
}

// --- TickExtendedScheme -----------------------------------------------------

func (m *Memory) TickExtendedScheme(_ context.Context, schemeID repro.ExtendedReproductionSchemeID) (repro.ExtendedReproductionScheme, error) {
	m.extendedRepro.mu.Lock()
	defer m.extendedRepro.mu.Unlock()
	row, ok := m.extendedRepro.schemes[schemeID]
	if !ok {
		return repro.ExtendedReproductionScheme{}, ErrNotFound
	}
	if row.deptI == nil || row.deptII == nil {
		return repro.ExtendedReproductionScheme{}, ErrNotFound
	}

	year, err := repro.AdvanceExtendedYear(assembleExtendedScheme(row))
	if err != nil {
		return repro.ExtendedReproductionScheme{}, err
	}
	m.extendedRepro.reinvestments[schemeID] = append(m.extendedRepro.reinvestments[schemeID],
		year.ReinvestmentI, year.ReinvestmentII)

	row.deptI = year.Next.DepartmentI
	row.deptII = year.Next.DepartmentII
	row.scheme.AccumulationRateIIBps = year.Next.AccumulationRateIIBps
	row.scheme.IsBalanced = year.Next.IsBalanced
	row.scheme.TickCount = year.Next.TickCount

	m.extendedRepro.schemes[schemeID] = row
	return year.Next, nil
}

// --- GetExtendedMoneyRequirement --------------------------------------------

func (m *Memory) GetExtendedMoneyRequirement(_ context.Context, schemeID repro.ExtendedReproductionSchemeID, baseMoneyPence int64) (repro.ExtendedMoneyRequirement, error) {
	m.extendedRepro.mu.RLock()
	defer m.extendedRepro.mu.RUnlock()
	row, ok := m.extendedRepro.schemes[schemeID]
	if !ok {
		return repro.ExtendedMoneyRequirement{}, ErrNotFound
	}
	s := assembleExtendedScheme(row)
	return repro.ComputeExtendedMoneyRequirement(s, baseMoneyPence)
}

// --- MultiPeriodScheme ------------------------------------------------------

func (m *Memory) CreateMultiPeriodScheme(_ context.Context, mp repro.MultiPeriodScheme) (repro.MultiPeriodScheme, error) {
	if mp.ID == "" {
		mp.ID = repro.NewMultiPeriodSchemeID()
	}
	m.extendedRepro.mu.Lock()
	defer m.extendedRepro.mu.Unlock()
	return m.createMultiPeriodLocked(mp)
}

func (m *Memory) ProjectMultiPeriodScheme(_ context.Context, mp repro.MultiPeriodScheme, initialID repro.ExtendedReproductionSchemeID, years int64) (repro.MultiPeriodScheme, error) {
	if mp.ID == "" {
		mp.ID = repro.NewMultiPeriodSchemeID()
	}
	m.extendedRepro.mu.Lock()
	defer m.extendedRepro.mu.Unlock()
	row, ok := m.extendedRepro.schemes[initialID]
	if !ok {
		return repro.MultiPeriodScheme{}, ErrNotFound
	}
	projected, err := repro.ProjectExtendedYears(assembleExtendedScheme(row), years)
	if err != nil {
		return repro.MultiPeriodScheme{}, err
	}
	mp.SchemeIDs = []repro.ExtendedReproductionSchemeID{initialID}
	for _, y := range projected {
		s := y.Next
		s.DepartmentI, s.DepartmentII = nil, nil
		m.extendedRepro.schemes[s.ID] = extendedReproSchemeRow{scheme: s, deptI: y.Next.DepartmentI, deptII: y.Next.DepartmentII}
		m.extendedRepro.reinvestments[s.ID] = []repro.Reinvestment{y.ReinvestmentI, y.ReinvestmentII}
		mp.SchemeIDs = append(mp.SchemeIDs, s.ID)
	}
	return m.createMultiPeriodLocked(mp)
}

// createMultiPeriodLocked must be called with the write lock held.
func (m *Memory) createMultiPeriodLocked(mp repro.MultiPeriodScheme) (repro.MultiPeriodScheme, error) {
	// Verify all linked schemes exist and collect them.
	schemes := make([]repro.ExtendedReproductionScheme, len(mp.SchemeIDs))
	for i, sid := range mp.SchemeIDs {
		row, ok := m.extendedRepro.schemes[sid]
		if !ok {
			return repro.MultiPeriodScheme{}, ErrNotFound
		}
		schemes[i] = assembleExtendedScheme(row)
	}

	m.extendedRepro.multiPeriods[mp.ID] = mp

	// Compute CompositionShift and DepartmentIGrowthLead for each consecutive pair.
	for i := 1; i < len(schemes); i++ {
		prev := schemes[i-1]
		curr := schemes[i]
		cycle := int64(i)

		var deptIComp, deptIIComp int64
		if curr.DepartmentI != nil {
			deptIComp = repro.ComputeCompositionBps(*curr.DepartmentI)
		}
		if curr.DepartmentII != nil {
			deptIIComp = repro.ComputeCompositionBps(*curr.DepartmentII)
		}

		cs := repro.CompositionShift{
			ID:                   repro.NewCompositionShiftID(),
			MultiPeriodID:        mp.ID,
			CycleNumber:          cycle,
			DeptICompositionBps:  deptIComp,
			DeptIICompositionBps: deptIIComp,
			SocialCompositionBps: repro.ComputeSocialCompositionBps(curr.DepartmentI, curr.DepartmentII),
		}
		m.extendedRepro.compShifts[mp.ID] = append(m.extendedRepro.compShifts[mp.ID], cs)

		gl := repro.ComputeGrowthLead(prev, curr)
		gl.MultiPeriodID = mp.ID
		gl.CycleNumber = cycle
		m.extendedRepro.growthLeads[mp.ID] = append(m.extendedRepro.growthLeads[mp.ID], gl)
	}

	return mp, nil
}

func (m *Memory) GetMultiPeriodScheme(_ context.Context, id repro.MultiPeriodSchemeID) (repro.MultiPeriodScheme, error) {
	m.extendedRepro.mu.RLock()
	defer m.extendedRepro.mu.RUnlock()
	mp, ok := m.extendedRepro.multiPeriods[id]
	if !ok {
		return repro.MultiPeriodScheme{}, ErrNotFound
	}
	return mp, nil
}

func (m *Memory) ListCompositionShifts(_ context.Context, mpID repro.MultiPeriodSchemeID) ([]repro.CompositionShift, error) {
	m.extendedRepro.mu.RLock()
	defer m.extendedRepro.mu.RUnlock()
	if _, ok := m.extendedRepro.multiPeriods[mpID]; !ok {
		return nil, ErrNotFound
	}
	src := m.extendedRepro.compShifts[mpID]
	out := make([]repro.CompositionShift, len(src))
	copy(out, src)
	sort.Slice(out, func(i, j int) bool { return out[i].CycleNumber < out[j].CycleNumber })
	return out, nil
}

func (m *Memory) ListGrowthLeads(_ context.Context, mpID repro.MultiPeriodSchemeID) ([]repro.DepartmentIGrowthLead, error) {
	m.extendedRepro.mu.RLock()
	defer m.extendedRepro.mu.RUnlock()
	if _, ok := m.extendedRepro.multiPeriods[mpID]; !ok {
		return nil, ErrNotFound
	}
	src := m.extendedRepro.growthLeads[mpID]
	out := make([]repro.DepartmentIGrowthLead, len(src))
	copy(out, src)
	sort.Slice(out, func(i, j int) bool { return out[i].CycleNumber < out[j].CycleNumber })
	return out, nil
}
