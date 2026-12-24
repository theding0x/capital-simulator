package store

import (
	"context"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

// ClaimsOnCircuit sums the claims already recorded against the named
// simulation-engine money circuit: interest, the money-dealer's profit, the
// merchant's share and ground rent (#579, #596). All are deductions from one
// and the same surplus-value (Vol. III Ch. 17, Ch. 19, Ch. 21, Ch. 37).
// Differential and absolute rent records decompose a ground rent, and profit of
// enterprise is what remains after interest, so neither is counted again.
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
	for _, cp := range m.commercialProfits {
		if cp.MoneyCircuitID == circuitID {
			sum += decpence.Pence(cp.MerchantShare())
		}
	}
	for _, g := range m.groundRents {
		if g.MoneyCircuitID == circuitID {
			sum += g.ClaimPence()
		}
	}
	return sum, nil
}
