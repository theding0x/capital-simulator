package store

import (
	"context"
	"database/sql"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// ClaimsOnCircuit sums interest_earned and money_dealing_profit over every
// record naming the money circuit (#579, R-4a1fcc). See Memory.ClaimsOnCircuit.
func (m *MySQL) ClaimsOnCircuit(ctx context.Context, circuitID string) (decpence.Pence, error) {
	const q = `SELECT
		(SELECT COALESCE(SUM(interest_earned), 0) FROM interest_bearing_capitals WHERE money_circuit_id = ?) +
		(SELECT COALESCE(SUM(money_dealing_profit), 0) FROM money_dealing_capitals WHERE money_circuit_id = ?)`
	var total sql.NullInt64
	if err := m.db.QueryRowContext(ctx, q, circuitID, circuitID).Scan(&total); err != nil {
		return 0, err
	}
	return decpence.Pence(total.Int64), nil
}
