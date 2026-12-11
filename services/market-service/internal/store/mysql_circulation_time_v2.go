package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
)

// --- SellingPhaseDetailed ---------------------------------------------------

func (m *MySQL) CreateSellingPhaseDetailed(ctx context.Context, d circulation.SellingPhaseDetailed) (circulation.SellingPhaseDetailed, error) {
	if d.ID.IsZero() {
		d.ID = circulation.NewSellingPhaseDetailedID()
	}
	d.CreatedAt = m.now().UTC()
	const q = `
		INSERT INTO selling_phase_details
		    (id, selling_phase_id, turnover_time_id, industrial_capital_id,
		     market_id, market_distance_meters, transit_minutes, communication_lag_minutes,
		     buyer_search_minutes, bargaining_minutes, legal_settlement_minutes,
		     total_minutes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := m.db.ExecContext(ctx, q,
		string(d.ID), string(d.SellingPhaseID), string(d.TurnoverTimeID),
		string(d.IndustrialCapitalID), string(d.MarketID),
		d.MarketDistanceMeters, d.TransitMinutes, d.CommunicationLagMinutes,
		d.BuyerSearchMinutes, d.BargainingMinutes, d.LegalSettlementMinutes,
		d.TotalMinutes, d.CreatedAt,
	)
	if err != nil {
		if isDuplicate(err) {
			return circulation.SellingPhaseDetailed{}, ErrAlreadyExists
		}
		return circulation.SellingPhaseDetailed{}, err
	}
	return d, nil
}

func (m *MySQL) GetSellingPhaseDetailed(ctx context.Context, id circulation.SellingPhaseDetailedID) (circulation.SellingPhaseDetailed, error) {
	const q = `
		SELECT id, selling_phase_id, turnover_time_id, industrial_capital_id,
		       market_id, market_distance_meters, transit_minutes, communication_lag_minutes,
		       buyer_search_minutes, bargaining_minutes, legal_settlement_minutes,
		       total_minutes, created_at
		FROM selling_phase_details WHERE id = ?`
	row := m.db.QueryRowContext(ctx, q, string(id))
	return scanSellingPhaseDetailed(row)
}

func scanSellingPhaseDetailed(row *sql.Row) (circulation.SellingPhaseDetailed, error) {
	var d circulation.SellingPhaseDetailed
	var (
		sellingPhaseID      string
		turnoverTimeID      string
		industrialCapitalID string
		marketID            string
		createdAt           time.Time
	)
	err := row.Scan(
		(*string)(&d.ID), &sellingPhaseID, &turnoverTimeID, &industrialCapitalID,
		&marketID, &d.MarketDistanceMeters, &d.TransitMinutes, &d.CommunicationLagMinutes,
		&d.BuyerSearchMinutes, &d.BargainingMinutes, &d.LegalSettlementMinutes,
		&d.TotalMinutes, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.SellingPhaseDetailed{}, ErrNotFound
	}
	if err != nil {
		return circulation.SellingPhaseDetailed{}, err
	}
	d.SellingPhaseID = circulation.SellingPhaseID(sellingPhaseID)
	d.TurnoverTimeID = circulation.TurnoverTimeID(turnoverTimeID)
	d.IndustrialCapitalID = circulation.IndustrialCapitalID(industrialCapitalID)
	d.MarketID = circulation.MarketID(marketID)
	d.CreatedAt = createdAt
	return d, nil
}

// --- BuyingPhaseDetailed ----------------------------------------------------

func (m *MySQL) CreateBuyingPhaseDetailed(ctx context.Context, d circulation.BuyingPhaseDetailed) (circulation.BuyingPhaseDetailed, error) {
	if d.ID.IsZero() {
		d.ID = circulation.NewBuyingPhaseDetailedID()
	}
	d.CreatedAt = m.now().UTC()
	const q = `
		INSERT INTO buying_phase_details
		    (id, buying_phase_id, turnover_time_id, industrial_capital_id,
		     market_id, market_distance_meters, transit_minutes, communication_lag_minutes,
		     supplier_search_minutes, order_processing_minutes, legal_settlement_minutes,
		     total_minutes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := m.db.ExecContext(ctx, q,
		string(d.ID), string(d.BuyingPhaseID), string(d.TurnoverTimeID),
		string(d.IndustrialCapitalID), string(d.MarketID),
		d.MarketDistanceMeters, d.TransitMinutes, d.CommunicationLagMinutes,
		d.SupplierSearchMinutes, d.OrderProcessingMinutes, d.LegalSettlementMinutes,
		d.TotalMinutes, d.CreatedAt,
	)
	if err != nil {
		if isDuplicate(err) {
			return circulation.BuyingPhaseDetailed{}, ErrAlreadyExists
		}
		return circulation.BuyingPhaseDetailed{}, err
	}
	return d, nil
}

func (m *MySQL) GetBuyingPhaseDetailed(ctx context.Context, id circulation.BuyingPhaseDetailedID) (circulation.BuyingPhaseDetailed, error) {
	const q = `
		SELECT id, buying_phase_id, turnover_time_id, industrial_capital_id,
		       market_id, market_distance_meters, transit_minutes, communication_lag_minutes,
		       supplier_search_minutes, order_processing_minutes, legal_settlement_minutes,
		       total_minutes, created_at
		FROM buying_phase_details WHERE id = ?`
	row := m.db.QueryRowContext(ctx, q, string(id))
	return scanBuyingPhaseDetailed(row)
}

func scanBuyingPhaseDetailed(row *sql.Row) (circulation.BuyingPhaseDetailed, error) {
	var d circulation.BuyingPhaseDetailed
	var (
		buyingPhaseID       string
		turnoverTimeID      string
		industrialCapitalID string
		marketID            string
		createdAt           time.Time
	)
	err := row.Scan(
		(*string)(&d.ID), &buyingPhaseID, &turnoverTimeID, &industrialCapitalID,
		&marketID, &d.MarketDistanceMeters, &d.TransitMinutes, &d.CommunicationLagMinutes,
		&d.SupplierSearchMinutes, &d.OrderProcessingMinutes, &d.LegalSettlementMinutes,
		&d.TotalMinutes, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.BuyingPhaseDetailed{}, ErrNotFound
	}
	if err != nil {
		return circulation.BuyingPhaseDetailed{}, err
	}
	d.BuyingPhaseID = circulation.BuyingPhaseID(buyingPhaseID)
	d.TurnoverTimeID = circulation.TurnoverTimeID(turnoverTimeID)
	d.IndustrialCapitalID = circulation.IndustrialCapitalID(industrialCapitalID)
	d.MarketID = circulation.MarketID(marketID)
	d.CreatedAt = createdAt
	return d, nil
}

// --- DistanceLagRelation ----------------------------------------------------

func (m *MySQL) CreateDistanceLagRelation(ctx context.Context, r circulation.DistanceLagRelation) (circulation.DistanceLagRelation, error) {
	if r.ID.IsZero() {
		r.ID = circulation.NewDistanceLagRelationID()
	}
	// CreatedAt is the moment the rate comes into force; a caller may date a
	// historical rate, otherwise it is now.
	if r.CreatedAt.IsZero() {
		r.CreatedAt = m.now()
	}
	r.CreatedAt = r.CreatedAt.UTC()
	const q = `
		INSERT INTO distance_lag_relations
		    (id, market_id, distance_meters, lag_minutes_per_km, created_at)
		VALUES (?, ?, ?, ?, ?)`
	_, err := m.db.ExecContext(ctx, q,
		string(r.ID), string(r.MarketID), r.DistanceMeters, r.LagMinutesPerKm, r.CreatedAt,
	)
	if err != nil {
		if isDuplicate(err) {
			return circulation.DistanceLagRelation{}, ErrAlreadyExists
		}
		return circulation.DistanceLagRelation{}, err
	}
	return r, nil
}

func (m *MySQL) GetDistanceLagRelation(ctx context.Context, id circulation.DistanceLagRelationID) (circulation.DistanceLagRelation, error) {
	const q = `SELECT id, market_id, distance_meters, lag_minutes_per_km, created_at, superseded_at FROM distance_lag_relations WHERE id = ?`
	row := m.db.QueryRowContext(ctx, q, string(id))
	r, err := scanDistanceLagRelation(row)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.DistanceLagRelation{}, ErrNotFound
	}
	if err != nil {
		return circulation.DistanceLagRelation{}, err
	}
	return r, nil
}

func scanDistanceLagRelation(row rowScanner) (circulation.DistanceLagRelation, error) {
	var (
		r          circulation.DistanceLagRelation
		marketID   string
		superseded sql.NullTime
	)
	if err := row.Scan((*string)(&r.ID), &marketID, &r.DistanceMeters, &r.LagMinutesPerKm, &r.CreatedAt, &superseded); err != nil {
		return circulation.DistanceLagRelation{}, err
	}
	r.MarketID = circulation.MarketID(marketID)
	if superseded.Valid {
		t := superseded.Time
		r.SupersededAt = &t
	}
	return r, nil
}

func (m *MySQL) ListDistanceLagRelations(ctx context.Context) ([]circulation.DistanceLagRelation, error) {
	const q = `SELECT id, market_id, distance_meters, lag_minutes_per_km, created_at, superseded_at FROM distance_lag_relations ORDER BY created_at`
	rows, err := m.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []circulation.DistanceLagRelation{}
	for rows.Next() {
		r, err := scanDistanceLagRelation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- CirculationSpeedImprovement --------------------------------------------

// ApplyCirculationSpeedImprovement records the improvement and carries its
// new rate into the market's open relations in one transaction. Every
// relation of the market, closed ones included, is read FOR UPDATE: a
// concurrent improvement on the same market waits, and if its locking read
// then misses the replacement row the first one inserted, it still sees the
// closed row and is refused (ApplyToRelations) rather than recorded alone.
func (m *MySQL) ApplyCirculationSpeedImprovement(ctx context.Context, csi circulation.CirculationSpeedImprovement) (out circulation.SpeedImprovementApplied, err error) {
	if csi.ID.IsZero() {
		csi.ID = circulation.NewCirculationSpeedImprovementID()
	}
	csi.CreatedAt = m.now().UTC()
	csi.EffectiveAt = csi.EffectiveAt.UTC()
	if err := csi.Validate(); err != nil {
		return circulation.SpeedImprovementApplied{}, err
	}

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return circulation.SpeedImprovementApplied{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	const sel = `
		SELECT id, market_id, distance_meters, lag_minutes_per_km, created_at, superseded_at
		FROM distance_lag_relations
		WHERE market_id = ?
		ORDER BY created_at
		FOR UPDATE`
	rows, err := tx.QueryContext(ctx, sel, string(csi.MarketID))
	if err != nil {
		return circulation.SpeedImprovementApplied{}, err
	}
	rels := []circulation.DistanceLagRelation{}
	for rows.Next() {
		r, scanErr := scanDistanceLagRelation(rows)
		if scanErr != nil {
			rows.Close()
			return circulation.SpeedImprovementApplied{}, scanErr
		}
		rels = append(rels, r)
	}
	if err = rows.Close(); err != nil {
		return circulation.SpeedImprovementApplied{}, err
	}
	if err = rows.Err(); err != nil {
		return circulation.SpeedImprovementApplied{}, err
	}

	out, err = csi.ApplyToRelations(rels)
	if err != nil {
		return circulation.SpeedImprovementApplied{}, err
	}

	const ins = `
		INSERT INTO circulation_speed_improvements
		    (id, market_id, old_lag_minutes_per_km, new_lag_minutes_per_km, reason, effective_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	if _, err = tx.ExecContext(ctx, ins,
		string(csi.ID), string(csi.MarketID),
		csi.OldLagMinutesPerKm, csi.NewLagMinutesPerKm,
		string(csi.Reason), csi.EffectiveAt, csi.CreatedAt,
	); err != nil {
		if isDuplicate(err) {
			err = ErrAlreadyExists
		}
		return circulation.SpeedImprovementApplied{}, err
	}
	const closeRel = `UPDATE distance_lag_relations SET superseded_at = ? WHERE id = ? AND superseded_at IS NULL`
	for _, r := range out.Superseded {
		if _, err = tx.ExecContext(ctx, closeRel, *r.SupersededAt, string(r.ID)); err != nil {
			return circulation.SpeedImprovementApplied{}, err
		}
	}
	const insRel = `
		INSERT INTO distance_lag_relations
		    (id, market_id, distance_meters, lag_minutes_per_km, created_at)
		VALUES (?, ?, ?, ?, ?)`
	for _, r := range out.Created {
		if _, err = tx.ExecContext(ctx, insRel,
			string(r.ID), string(r.MarketID), r.DistanceMeters, r.LagMinutesPerKm, r.CreatedAt,
		); err != nil {
			return circulation.SpeedImprovementApplied{}, err
		}
	}
	if err = tx.Commit(); err != nil {
		return circulation.SpeedImprovementApplied{}, err
	}
	return out, nil
}

func (m *MySQL) ListCirculationSpeedImprovements(ctx context.Context, marketID circulation.MarketID) ([]circulation.CirculationSpeedImprovement, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if marketID == "" {
		const q = `SELECT id, market_id, old_lag_minutes_per_km, new_lag_minutes_per_km, reason, effective_at, created_at FROM circulation_speed_improvements ORDER BY effective_at`
		rows, err = m.db.QueryContext(ctx, q)
	} else {
		const q = `SELECT id, market_id, old_lag_minutes_per_km, new_lag_minutes_per_km, reason, effective_at, created_at FROM circulation_speed_improvements WHERE market_id = ? ORDER BY effective_at`
		rows, err = m.db.QueryContext(ctx, q, string(marketID))
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []circulation.CirculationSpeedImprovement{}
	for rows.Next() {
		var csi circulation.CirculationSpeedImprovement
		var mid, reason string
		if err := rows.Scan((*string)(&csi.ID), &mid, &csi.OldLagMinutesPerKm, &csi.NewLagMinutesPerKm, &reason, &csi.EffectiveAt, &csi.CreatedAt); err != nil {
			return nil, err
		}
		csi.MarketID = circulation.MarketID(mid)
		csi.Reason = circulation.CirculationSpeedReason(reason)
		out = append(out, csi)
	}
	return out, rows.Err()
}

// --- AnnualSurplusPenalty ---------------------------------------------------

func (m *MySQL) CreateAnnualSurplusPenalty(ctx context.Context, asp circulation.AnnualSurplusPenalty) (circulation.AnnualSurplusPenalty, error) {
	if err := asp.Validate(); err != nil {
		return circulation.AnnualSurplusPenalty{}, err
	}
	if asp.ID.IsZero() {
		asp.ID = circulation.NewAnnualSurplusPenaltyID()
	}
	asp.PenaltyBasisPoints = asp.ComputePenalty()
	const q = `
		INSERT INTO annual_surplus_penalties
		    (id, industrial_capital_id, period, ideal_annual_rate_basis_points,
		     actual_annual_rate_basis_points, penalty_basis_points)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		    ideal_annual_rate_basis_points  = VALUES(ideal_annual_rate_basis_points),
		    actual_annual_rate_basis_points = VALUES(actual_annual_rate_basis_points),
		    penalty_basis_points            = VALUES(penalty_basis_points)`
	_, err := m.db.ExecContext(ctx, q,
		string(asp.ID), string(asp.IndustrialCapitalID), asp.Period,
		asp.IdealAnnualRateBasisPoints, asp.ActualAnnualRateBasisPoints, asp.PenaltyBasisPoints,
	)
	if err != nil {
		return circulation.AnnualSurplusPenalty{}, err
	}
	return asp, nil
}

func (m *MySQL) GetAnnualSurplusPenalty(ctx context.Context, icID circulation.IndustrialCapitalID, period string) (circulation.AnnualSurplusPenalty, error) {
	const q = `
		SELECT id, industrial_capital_id, period, ideal_annual_rate_basis_points,
		       actual_annual_rate_basis_points, penalty_basis_points
		FROM annual_surplus_penalties
		WHERE industrial_capital_id = ? AND period = ?`
	row := m.db.QueryRowContext(ctx, q, string(icID), period)
	var asp circulation.AnnualSurplusPenalty
	var icIDStr string
	err := row.Scan(
		(*string)(&asp.ID), &icIDStr, &asp.Period,
		&asp.IdealAnnualRateBasisPoints, &asp.ActualAnnualRateBasisPoints, &asp.PenaltyBasisPoints,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.AnnualSurplusPenalty{}, ErrNotFound
	}
	if err != nil {
		return circulation.AnnualSurplusPenalty{}, err
	}
	asp.IndustrialCapitalID = circulation.IndustrialCapitalID(icIDStr)
	return asp, nil
}

// GetSellingPhase returns a selling phase of the given turnover, open or
// closed. The Ch. 14 detail handler derives TotalMinutes from it (#526, R-9a6534).
func (m *MySQL) GetSellingPhase(ctx context.Context, id circulation.TurnoverTimeID, spID circulation.SellingPhaseID) (circulation.SellingPhase, error) {
	const q = `SELECT id, turnover_time_id, industrial_capital_id, commodity_circuit_id,
		commodity_id, commodity_value_pence, opened_at, closed_at, outcome
		FROM selling_phases WHERE id = ? AND turnover_time_id = ?`
	var sp circulation.SellingPhase
	var sid, ttid, capID, ccid, cid, oc string
	var valuePence int64
	err := m.db.QueryRowContext(ctx, q, string(spID), string(id)).
		Scan(&sid, &ttid, &capID, &ccid, &cid, &valuePence, &sp.OpenedAt, &sp.ClosedAt, &oc)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.SellingPhase{}, ErrNotFound
	} else if err != nil {
		return circulation.SellingPhase{}, err
	}
	sp.ID = circulation.SellingPhaseID(sid)
	sp.TurnoverTimeID = circulation.TurnoverTimeID(ttid)
	sp.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
	sp.CommodityCircuitID = circulation.CommodityCircuitID(ccid)
	sp.CommodityID = circulation.CommodityID(cid)
	sp.CommodityValuePence = circulation.Pence(valuePence)
	sp.Outcome = circulation.SellingOutcome(oc)
	return sp, nil
}

// GetBuyingPhase returns a buying phase of the given turnover, open or closed.
func (m *MySQL) GetBuyingPhase(ctx context.Context, id circulation.TurnoverTimeID, bpID circulation.BuyingPhaseID) (circulation.BuyingPhase, error) {
	const q = `SELECT id, turnover_time_id, industrial_capital_id, money_circuit_id,
		opened_at, closed_at, market_location
		FROM buying_phases WHERE id = ? AND turnover_time_id = ?`
	var bp circulation.BuyingPhase
	var bid, ttid, capID, mcid string
	err := m.db.QueryRowContext(ctx, q, string(bpID), string(id)).
		Scan(&bid, &ttid, &capID, &mcid, &bp.OpenedAt, &bp.ClosedAt, &bp.MarketLocation)
	if errors.Is(err, sql.ErrNoRows) {
		return circulation.BuyingPhase{}, ErrNotFound
	} else if err != nil {
		return circulation.BuyingPhase{}, err
	}
	bp.ID = circulation.BuyingPhaseID(bid)
	bp.TurnoverTimeID = circulation.TurnoverTimeID(ttid)
	bp.IndustrialCapitalID = circulation.IndustrialCapitalID(capID)
	bp.MoneyCircuitID = circulation.MoneyCircuitID(mcid)
	return bp, nil
}
