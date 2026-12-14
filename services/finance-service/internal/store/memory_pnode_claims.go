package store

import (
	"context"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// ClaimsOnCircuit sums the claims already recorded against the named
// simulation-engine money circuit: the interest_earned of every
// interest-bearing capital plus the money_dealing_profit of every
// money-dealing capital that names it (#579, R-4a1fcc). Both are deductions
// from one and the same surplus-value (Vol. III Ch. 21, Ch. 19).
func (m *Memory) ClaimsOnCircuit(_ context.Context, circuitID string) (decpence.Pence, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var sum decpence.Pence
	for _, ibc := range m.interestBearingCapitals {
		if ibc.MoneyCircuitID == circuitID {
			sum += ibc.InterestEarned
		}
	}
	for _, md := range m.moneyDealingCapitals {
		if md.MoneyCircuitID == circuitID {
			sum += md.MoneyDealingProfit
		}
	}
	return sum, nil
}
