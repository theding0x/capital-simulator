// Package decpence is finance-service's money unit: decimal pence, 100 to the
// pound, the scale its Marx fixtures are written in (£5 = 500). It is not the
// canonical pre-decimal £sd scale of pkg/money (240 to the pound); Canonical
// and LabourMinutes are the bridge to it (ADR 0001, #449, R-ae1bc1). JSON is a
// plain number, so typing a field Pence changes no wire format.
package decpence

import (
	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/value"
)

// PerPound is the number of decimal pence in £1.
const PerPound = 100

// Pence is a money magnitude in decimal pence.
type Pence int64

// Canonical converts to pkg/money pence (240 to the £), rounded half away from zero.
func (p Pence) Canonical() money.Pence { return money.Rescale(int64(p), PerPound) }

// LabourMinutes is the labour-time p stands for at the MELT: £1 = 2,400
// minutes, so one decimal penny is 24. Exact; it never rounds through
// canonical pence.
func (p Pence) LabourMinutes() value.LabourMinutes {
	return value.LabourMinutes(int64(p) * (money.LabourMinutesPerPound / PerPound))
}
