package profit

import (
	"errors"
	"fmt"
)

// This file carries the opening of Vol. III Ch. 7: why, even where profit
// equals surplus-value, "the bourgeois will not consider his profit as
// identical with surplus-value, i.e., with unpaid surplus-labour". Marx gives
// two grounds.
//
//  1. "In the process of circulation he forgets the process of production. He
//     thinks that surplus-value is made when he realises the value of
//     commodities." (Engels notes a blank in the manuscript here.)
//  2. Given the same surplus-value on the same variable capital, the rate of
//     profit still differs with the cheapness of materials, the economy of
//     machinery, management and so on, "the individual business acumen of the
//     capitalist". Enterprises A and B exploit the same labourers to the same
//     degree, yet A shows 10% and B 8⅓%, and "this circumstance misleads the
//     capitalist, convinces him that his profits are not due to exploiting
//     labour, but, at least in part, to ... his individual activity".
//
// Each ground is a determinate appearance: the surface form (realisation; the
// rate of profit) is real, but it inverts the relation that produces it. The
// types below hold the appearance and its ground side by side. Both are
// particular cases of the general inversion ProfitSurfaceAppearance records
// (supplementary.go): profit seems to spring from something other than the
// unpaid labour in v.

// ErrUnequalExploitation is returned when the acumen illusion is asked of two
// enterprises that do not exploit labour to the same degree on the same
// variable capital (or employ none). Marx's point presupposes "the same degree
// of exploitation of the same number of labourers".
var ErrUnequalExploitation = errors.New("profit: acumen illusion requires equal s and equal v > 0 in both enterprises")

// ProfitIllusionGround names one of Ch. 7's two grounds for the bourgeois
// failure to recognise profit as surplus-value.
type ProfitIllusionGround string

const (
	// GroundCirculation is point 1: surplus-value seems to be made in C'—M'.
	GroundCirculation ProfitIllusionGround = "circulation"
	// GroundBusinessAcumen is point 2: differences in the rate of profit on the
	// same surplus-value seem due to the capitalist's own activity.
	GroundBusinessAcumen ProfitIllusionGround = "business_acumen"
)

// Valid reports whether g is one of the two grounds.
func (g ProfitIllusionGround) Valid() bool {
	return g == GroundCirculation || g == GroundBusinessAcumen
}

// BourgeoisProfitIllusionGrounds returns Ch. 7's two grounds in Marx's order.
func BourgeoisProfitIllusionGrounds() []ProfitIllusionGround {
	return []ProfitIllusionGround{GroundCirculation, GroundBusinessAcumen}
}

// CirculationIllusion records point 1. The surplus-value realised in C'—M'
// appears, in its entirety, to arise in circulation; in fact circulation
// creates none of it. Selling above or below value shifts surplus-value
// between buyer and seller (TransferredInCirculation, signed) but adds nothing
// to the sum, so Realised = Produced + Transferred. CreatedInCirculation is
// always 0; it is kept on the wire on purpose, as the explicit statement of the
// thesis against the ApparentlyArisingInCirculation beside it.
type CirculationIllusion struct {
	Ground                         ProfitIllusionGround `json:"ground"`
	ProducedSurplusValue           SurplusValue         `json:"produced_surplus_value"`
	RealisedSurplusValue           SurplusValue         `json:"realised_surplus_value"`
	ApparentlyArisingInCirculation SurplusValue         `json:"apparently_arising_in_circulation"`
	CreatedInCirculation           SurplusValue         `json:"created_in_circulation"`
	TransferredInCirculation       SurplusValue         `json:"transferred_in_circulation"`
	ApparentSource                 string               `json:"apparent_source"`
	RealSource                     string               `json:"real_source"`
}

// ComputeCirculationIllusion contrasts the surplus-value produced in P with
// the surplus-value the seller realises in C'—M'. Both must be >= 0.
func ComputeCirculationIllusion(produced, realised SurplusValue) (CirculationIllusion, error) {
	if produced < 0 || realised < 0 {
		return CirculationIllusion{}, fmt.Errorf("%w: produced %d, realised %d", ErrNegativeMagnitude, produced, realised)
	}
	return CirculationIllusion{
		Ground:                         GroundCirculation,
		ProducedSurplusValue:           produced,
		RealisedSurplusValue:           realised,
		ApparentlyArisingInCirculation: realised,
		CreatedInCirculation:           0,
		TransferredInCirculation:       realised - produced,
		ApparentSource:                 "the realisation of the value of commodities in circulation",
		RealSource:                     "the unpaid surplus-labour of the process of production",
	}, nil
}

// AcumenMystification records point 2 on Marx's A/B example. With the same s
// on the same v, the rate of surplus-value and the mass of profit are the
// same in both enterprises; only the constant capital, and so the rate of
// profit, differs. Mystifies is true when that difference is non-zero: the
// capitalist then ascribes it to his acumen rather than to the exploitation
// of labour, which is identical in both.
type AcumenMystification struct {
	Ground             ProfitIllusionGround `json:"ground"`
	SurplusValueRate   int64                `json:"surplus_value_rate"`
	ProfitMassA        SurplusValue         `json:"profit_mass_a"`
	ProfitMassB        SurplusValue         `json:"profit_mass_b"`
	ProfitRateA        int64                `json:"profit_rate_a"`
	ProfitRateB        int64                `json:"profit_rate_b"`
	RateDifference     int64                `json:"rate_difference"`
	ConstantCapitalGap ConstantCapital      `json:"constant_capital_gap"`
	Mystifies          bool                 `json:"mystifies"`
	ApparentCause      string               `json:"apparent_cause"`
	RealCause          string               `json:"real_cause"`
}

// ComputeAcumenMystification derives the acumen illusion from a two-enterprise
// comparison. It rejects negative magnitudes (ErrNegativeMagnitude) and any
// pair whose s or v differ, or whose v is zero (ErrUnequalExploitation).
// Rates are basis points, rounded half-up.
func ComputeAcumenMystification(e OrganicCompositionEffect) (AcumenMystification, error) {
	if err := e.Validate(); err != nil {
		return AcumenMystification{}, err
	}
	if e.SA != e.SB || e.VA != e.VB || e.VA == 0 {
		return AcumenMystification{}, fmt.Errorf("%w: A s=%d v=%d, B s=%d v=%d", ErrUnequalExploitation, e.SA, e.VA, e.SB, e.VB)
	}
	gap := e.RateDifference()
	return AcumenMystification{
		Ground:             GroundBusinessAcumen,
		SurplusValueRate:   roundHalfUp(int64(e.SA)*basisPoints, int64(e.VA)),
		ProfitMassA:        e.SA,
		ProfitMassB:        e.SB,
		ProfitRateA:        e.ProfitRateA(),
		ProfitRateB:        e.ProfitRateB(),
		RateDifference:     gap,
		ConstantCapitalGap: ConstantCapital(absInt64(int64(e.CA) - int64(e.CB))),
		Mystifies:          gap != 0,
		ApparentCause:      "the individual business acumen of the capitalist, his managers and salesmen",
		RealCause:          "the same surplus-value, from the same exploitation of the same labourers, reckoned on a different constant capital",
	}, nil
}
