package circulation

import "errors"

// Vol. II Ch. 3 — the money-branching at M′ that defines Form III.
//
// "Not until its transformation into money has been accomplished does the
// movement branch out into movements of capital and of revenue." The fork
// occurs after C′—M′ realisation and before the M—C purchase.

var (
	ErrBranchingExceedsSurplus    = errors.New("circulation: revenue cannot exceed the realised surplus-value")
	ErrBranchingModeMismatch      = errors.New("circulation: revenue branch contradicts the reproduction mode")
	ErrBranchingUnbalanced        = errors.New("circulation: reproduction fund + revenue + capitalised must equal the realised money")
	ErrBranchingNegative          = errors.New("circulation: branching components cannot be negative")
	ErrBranchingCapitalUnreplaced = errors.New("circulation: the money realised does not replace the capital-value c + v")
)

// MoneyBranching is the fork of the realised M′ into its three destinations.
//
//   - ReproductionFundPence is the capital-value (c + v) that returns to the
//     circuit as the next M—C(L+MP).
//   - RevenuePence leaves the circuit as individual consumption via c—m—c.
//   - CapitalisedPence is surplus-value re-advanced as additional capital
//     (extended reproduction); it never exceeds s.
//   - PriceTransferPence is what M′ fetched above c + v + s and was not spent
//     as revenue: value passed from the buyer, not surplus-value (L-CM2).
//
// Invariant: ReproductionFundPence + RevenuePence + CapitalisedPence +
// PriceTransferPence == RealisedPence.
type MoneyBranching struct {
	CommodityCircuitID    CommodityCircuitID `json:"commodity_circuit_id"`
	RealisedPence         Pence              `json:"realised_pence"`
	ReproductionFundPence Pence              `json:"reproduction_fund_pence"`
	RevenuePence          Pence              `json:"revenue_pence"`
	CapitalisedPence      Pence              `json:"capitalised_pence"`
	PriceTransferPence    Pence              `json:"price_transfer_pence"`
}

// Validate checks that no component is negative and the branches
// exhaust the realised money exactly.
func (b MoneyBranching) Validate() error {
	if b.RealisedPence < 0 || b.ReproductionFundPence < 0 || b.RevenuePence < 0 || b.CapitalisedPence < 0 || b.PriceTransferPence < 0 {
		return ErrBranchingNegative
	}
	if b.ReproductionFundPence+b.RevenuePence+b.CapitalisedPence+b.PriceTransferPence != b.RealisedPence {
		return ErrBranchingUnbalanced
	}
	return nil
}

// BranchMoney forks the realised M′ into reproduction fund, revenue and
// capitalised surplus.
//
// "Not until its transformation into money has been accomplished does the
// movement branch out": the surplus-value embodied in C′ is not yet realised
// (L-Cp2), so BranchMoney refuses with ErrCommodityCapitalUnrealised until
// the recorded partial sales have realised the whole of C′ (#580, R-90ca43).
// What branches is the money those sales actually fetched, not W(C′): the
// reproduction fund replaces the capital-value c + v, and the rest of M′ is
// the surplus fund that revenuePence and the capitalised remainder divide.
// Where prices departed from values the surplus fund differs from s by the
// price-value divergence, a transfer between buyer and seller (L-CM2). Only s
// can be capitalised, as ValidateTerminal also requires; what remains of an
// above-value surplus fund is PriceTransferPence. A sale so far below value that M′ cannot replace c + v leaves no surplus fund and
// returns ErrBranchingCapitalUnreplaced.
//
// Simple reproduction requires the whole surplus fund to go to revenue,
// extended reproduction none of it; mixed allows any split.
// Revenue may spend the transfer as well as s.
func (c CommodityCircuit) BranchMoney(revenuePence Pence) (MoneyBranching, error) {
	if err := c.EnsureRealised(); err != nil {
		return MoneyBranching{}, err
	}
	if revenuePence < 0 {
		return MoneyBranching{}, ErrBranchingNegative
	}
	realised := c.Realisation().RealisedMoneyPence
	fund := c.Initial.ValueOriginalPence()
	if realised < fund {
		return MoneyBranching{}, ErrBranchingCapitalUnreplaced
	}
	surplus := realised - fund
	if revenuePence > surplus {
		return MoneyBranching{}, ErrBranchingExceedsSurplus
	}
	switch c.Mode {
	case ReproductionSimple:
		if revenuePence != surplus {
			return MoneyBranching{}, ErrBranchingModeMismatch
		}
	case ReproductionExtended:
		if revenuePence != 0 {
			return MoneyBranching{}, ErrBranchingModeMismatch
		}
	}
	capitalised := min(surplus-revenuePence, c.Initial.SurplusPence)
	b := MoneyBranching{
		CommodityCircuitID:    c.ID,
		RealisedPence:         realised,
		ReproductionFundPence: fund,
		RevenuePence:          revenuePence,
		CapitalisedPence:      capitalised,
		PriceTransferPence:    surplus - revenuePence - capitalised,
	}
	return b, b.Validate()
}
