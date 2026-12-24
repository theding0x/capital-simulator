package circulation

import (
	"errors"
	"math"
	"time"
)

// ExitCommodityCapital is C' as the exit form of one productive circuit's P:
// the commodity-product that carries the capital-value consumed in P plus the
// surplus-value created there (Vol. II Ch. 2 §I). Spinning Mill 1871: 10,000
// lbs of yarn valued at £500 is ValueOriginal 42,200 (8,440 lbs) plus
// ValueSurplus 7,800 (1,560 lbs). It is keyed by ProductiveCircuitID, unlike
// Ch. 1's CommodityCapital, which is keyed by MoneyCircuitID.
type ExitCommodityCapital struct {
	ProductiveCircuitID ProductiveCircuitID `json:"productive_circuit_id"`
	ValueOriginal       Pence               `json:"value_original"`
	ValueSurplus        Pence               `json:"value_surplus"`
	// LivingLabourMinutes is the labour performed in this circuit's P, in
	// labour-minutes (#581, R-6d54cd). ValueSurplus must be the value it adds
	// less v: 307,200 minutes for the Spinning Mill's £78.
	LivingLabourMinutes int64 `json:"living_labour_minutes"`
}

// Total returns the value of C' (C + c): the sum a sale must realise.
func (c ExitCommodityCapital) Total() Pence { return c.ValueOriginal + c.ValueSurplus }

// Validate checks that C' carries a positive capital-value and a non-negative
// surplus-value, and that their sum is representable: a wrapped (negative)
// Total would let a one-penny sale pass the "sold in its entirety" guard.
func (c ExitCommodityCapital) Validate() error {
	if c.ValueOriginal <= 0 {
		return errors.New("circulation: value_original must be positive")
	}
	if c.ValueSurplus < 0 {
		return errors.New("circulation: value_surplus must not be negative")
	}
	if c.ValueOriginal > math.MaxInt64-c.ValueSurplus {
		return errors.New("circulation: value_original + value_surplus overflows")
	}
	if c.LivingLabourMinutes < 0 {
		return errors.New("circulation: living_labour_minutes must not be negative")
	}
	return nil
}

// ExitRealisation is the C'—M' sale that closes a productive circuit's
// circulation phase. It exists only for a full sale: a rejected partial sale
// is never recorded.
type ExitRealisation struct {
	ProductiveCircuitID ProductiveCircuitID `json:"productive_circuit_id"`
	SoldAt              time.Time           `json:"sold_at"`
	RealisedPence       Pence               `json:"realised_pence"`
}

// CheckExitCommodity checks a proposed C' against this circuit (#559,
// R-8de162): first its shape (Validate), then L-Cp1/L-Cp2, that C' carries as
// its capital-value the circuit's own productive capital c + v. "C' … contains
// the capital-value P" (Vol. II Ch. 2 §I); any other value_original would
// let C' carry a capital that was never advanced. Last, its surplus-value must
// be what the living labour of P yields over v (ErrSurplusNotFromLabour,
// #581, R-6d54cd): s is not a figure the caller states but the product of P.
func (p ProductiveCircuit) CheckExitCommodity(c ExitCommodityCapital) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if c.ValueOriginal != p.TotalAdvance() {
		return ErrCapitalValueNotCarried
	}
	return checkSurplusFromLabour(c.LivingLabourMinutes, p.VariablePence, c.ValueSurplus)
}

// ValidateRealisation checks a proposed C'—M' sale against the circuit's
// recorded C'. "C' must be sold at its value and in its entirety" (Vol. II
// Ch. 2 §I), so the sale must realise exactly the value of C': selling only
// the capital-value yarn leaves the surplus-value unrealised, and selling
// above value would book a ΔM greater than the s produced in P (L-CM1,
// L-CM2; #559, R-8de162).
func (p ProductiveCircuit) ValidateRealisation(realised Pence) error {
	return ValidateRealisation(p.ExitCommodity, realised)
}

// ValidateRealisation is the state-free form of
// ProductiveCircuit.ValidateRealisation, for stores that hold C' as columns
// rather than as a ProductiveCircuit value. It returns ErrNoCommodityCapital
// when commodity is nil, ErrPartialRealisation when realised falls short of
// commodity.Total(), and ErrRealisationExceedsValue when it exceeds it.
// Price-value divergence is a Vol. III question; this circuit is sold at value.
func ValidateRealisation(commodity *ExitCommodityCapital, realised Pence) error {
	if commodity == nil {
		return ErrNoCommodityCapital
	}
	if realised < commodity.Total() {
		return ErrPartialRealisation
	}
	if realised > commodity.Total() {
		return ErrRealisationExceedsValue
	}
	return nil
}

// SurplusClaimed is how much of the circuit's surplus-value has been spoken
// for: spent as revenue, hoarded (whether or not since capitalised), or set
// aside in the reserve (whether or not since drawn).
func (p ProductiveCircuit) SurplusClaimed() Pence {
	total := p.LatentMoneyCapital.Accumulated + p.ReserveFund.Balance
	for _, r := range p.RevenueCircuits {
		total += r.Amount
	}
	for _, c := range p.CapitalisationSteps {
		total += c.AmountInjected
	}
	for _, d := range p.ReserveDraws {
		total += d.DrawnPence
	}
	return total
}

// CheckSurplusClaim refuses a further claim of amount on a surplus-value that
// has not been produced, or that the earlier claims have used up (Vol. II
// Ch. 2 §IV: the reserve fund "is a part of the £78 of surplus-value").
func (p ProductiveCircuit) CheckSurplusClaim(amount Pence) error {
	if p.ExitCommodity == nil {
		return ErrNoCommodityCapital
	}
	if amount > p.ExitCommodity.ValueSurplus-p.SurplusClaimed() {
		return ErrSurplusExceeded
	}
	return nil
}
