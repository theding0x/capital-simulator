package store

import (
	"context"
	"database/sql"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/merchant"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/rent"
)

// ClaimsOnCircuit sums every claim on the record naming the money circuit (#579, R-4a1fcc). See Memory.ClaimsOnCircuit.
func (m *MySQL) ClaimsOnCircuit(ctx context.Context, circuitID string) (decpence.Pence, error) {
	const q = `SELECT
		(SELECT COALESCE(SUM(interest_earned), 0) FROM interest_bearing_capitals WHERE money_circuit_id = ?) +
		(SELECT COALESCE(SUM(money_dealing_profit), 0) FROM money_dealing_capitals WHERE money_circuit_id = ?)`
	var total sql.NullInt64
	if err := m.db.QueryRowContext(ctx, q, circuitID, circuitID).Scan(&total); err != nil {
		return 0, err
	}
	sum := decpence.Pence(total.Int64)

	// The merchant's share and the rent in pence are derived by the domain
	// types, so their rounding rules are not restated in SQL.
	profits, err := m.db.QueryContext(ctx,
		`SELECT productive_capital, commercial_capital, surplus_value FROM commercial_profits WHERE money_circuit_id = ?`, circuitID)
	if err != nil {
		return 0, err
	}
	defer profits.Close()
	for profits.Next() {
		var cp merchant.CommercialProfit
		if err := profits.Scan(&cp.ProductiveCapital, &cp.CommercialCapital, &cp.SurplusValue); err != nil {
			return 0, err
		}
		sum += decpence.Pence(cp.MerchantShare())
	}
	if err := profits.Err(); err != nil {
		return 0, err
	}

	rents, err := m.db.QueryContext(ctx,
		`SELECT amount_labour_minutes FROM ground_rents WHERE money_circuit_id = ?`, circuitID)
	if err != nil {
		return 0, err
	}
	defer rents.Close()
	for rents.Next() {
		var g rent.GroundRent
		if err := rents.Scan(&g.AmountLabourMinutes); err != nil {
			return 0, err
		}
		sum += g.ClaimPence()
	}
	return sum, rents.Err()
}
