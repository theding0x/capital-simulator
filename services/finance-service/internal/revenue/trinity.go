// Package revenue — Vol. III Part VII types: the revenues and their sources.
//
// Chapter 48 ("The Trinity Formula") models the ideological surface of
// bourgeois economics: Capital → interest, Land → ground-rent, Labour →
// wages. The formula presents three independent, co-ordinate sources of
// revenue. Marx shows the appearance is a fetish: all surplus-value (profit,
// interest, rent) is pumped from wage-labour and merely partitioned among the
// three claimants, while wages recover only the variable capital. RevenueStream
// records one branch (source → revenue) with both its fetishised apparent yield
// and the portion of surplus-value it really represents; TrinityFormula binds
// the three streams and the undivided surplus-value behind them; RevenueFetishForm
// contrasts the mystified surface relation against the real one.
package revenue

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// ErrSurplusNotConserved is returned when a trinity's streams do not partition
// the one surplus-value: profit after rent and ground-rent must add up to s, so
// that with the wages the three revenues are the newly-created value v + s.
var ErrSurplusNotConserved = errors.New("revenue: trinity does not conserve surplus-value (profit after rent + ground-rent must equal s)")

// RevenueSourceKind enumerates the three apparent sources of the trinity formula.
type RevenueSourceKind int

const (
	RevenueSourceCapital RevenueSourceKind = 1 // yields interest + profit of enterprise
	RevenueSourceLand    RevenueSourceKind = 2 // yields ground-rent
	RevenueSourceLabour  RevenueSourceKind = 3 // yields wages
)

// IsValid reports whether k is a defined RevenueSourceKind.
func (k RevenueSourceKind) IsValid() bool {
	return k >= RevenueSourceCapital && k <= RevenueSourceLabour
}

// RevenueStreamID identifies a revenue-stream record.
type RevenueStreamID string

// NewRevenueStreamID returns a fresh 96-bit hex ID.
func NewRevenueStreamID() RevenueStreamID {
	return RevenueStreamID(newID())
}

// RevenueStream is one branch of the trinity formula: a source and its revenue.
// The amounts here and on TrinityFormula are magnitudes of value (s = 20, wages
// 80, on 100 of new value), not rates.
// ApparentRevenue is the revenue as it appears, the yield of its source
// (capital's is profit after rent); ActualSource is the portion of surplus-value the revenue really represents
// (zero for wages, which recover variable capital, not surplus-value).
type RevenueStream struct {
	ID              RevenueStreamID   `json:"id"`
	Source          RevenueSourceKind `json:"source"`
	ApparentRevenue int64             `json:"apparent_revenue"`
	ActualSource    int64             `json:"actual_source"`
	IsFetishised    bool              `json:"is_fetishised"`
	CreatedAt       time.Time         `json:"created_at"`
}

// TrinityFormulaID identifies a trinity-formula record.
type TrinityFormulaID string

// NewTrinityFormulaID returns a fresh 96-bit hex ID.
func NewTrinityFormulaID() TrinityFormulaID {
	return TrinityFormulaID(newID())
}

// TrinityFormula binds the three revenue streams and the undivided surplus-value
// that actually lies behind them. TotalApparentRevenue is the sum of the three
// streams' apparent yields; TotalSurplusValue is the sum of the portions of
// surplus-value they really represent — the formula partitions surplus-value, it
// does not create it anew.
type TrinityFormula struct {
	ID                   TrinityFormulaID `json:"id"`
	CapitalStreamID      string           `json:"capital_stream_id"`
	LandStreamID         string           `json:"land_stream_id"`
	LabourStreamID       string           `json:"labour_stream_id"`
	TotalSurplusValue    int64            `json:"total_surplus_value"`
	TotalApparentRevenue int64            `json:"total_apparent_revenue"`
	CreatedAt            time.Time        `json:"created_at"`
}

// RevenueFetishFormID identifies a revenue-fetish-form record.
type RevenueFetishFormID string

// NewRevenueFetishFormID returns a fresh 96-bit hex ID.
func NewRevenueFetishFormID() RevenueFetishFormID {
	return RevenueFetishFormID(newID())
}

// RevenueFetishForm contrasts the mystified surface relation of a revenue source
// (SurfaceFormula, e.g. "Capital — Interest") with the real underlying relation
// (RealRelation) and names the kind of mystification at work.
type RevenueFetishForm struct {
	ID                RevenueFetishFormID `json:"id"`
	Source            RevenueSourceKind   `json:"source"`
	SurfaceFormula    string              `json:"surface_formula"`
	RealRelation      string              `json:"real_relation"`
	MystificationKind string              `json:"mystification_kind"`
	CreatedAt         time.Time           `json:"created_at"`
}

// SumApparentRevenue returns the total apparent (fetishised) revenue across streams.
func SumApparentRevenue(streams []RevenueStream) int64 {
	var sum int64
	for _, s := range streams {
		sum += s.ApparentRevenue
	}
	return sum
}

// SumActualSource returns the total surplus-value the streams really represent.
func SumActualSource(streams []RevenueStream) int64 {
	var sum int64
	for _, s := range streams {
		sum += s.ActualSource
	}
	return sum
}

// VariableCapital returns the variable capital recovered by the labour streams —
// the wages, which are not surplus-value. Returns 0 when no labour stream is present.
func VariableCapital(streams []RevenueStream) int64 {
	var v int64
	for _, s := range streams {
		if s.Source == RevenueSourceLabour {
			v += s.ApparentRevenue
		}
	}
	return v
}

// Profit returns the capital streams' actual share of surplus-value — the
// profit of enterprise plus interest the capitalist retains *after* ground-rent
// is deducted. It is a part of the single social surplus-value, not an addition.
func ProfitShare(streams []RevenueStream) int64 {
	var p int64
	for _, s := range streams {
		if s.Source == RevenueSourceCapital {
			p += s.ActualSource
		}
	}
	return p
}

// RentShare returns the land streams' actual share of surplus-value — the portion
// the landed-property barrier redirects to the landlord. Rent is a deduction
// from the single social surplus-value, not value newly created by the land.
func RentShare(streams []RevenueStream) int64 {
	var r int64
	for _, s := range streams {
		if s.Source == RevenueSourceLand {
			r += s.ActualSource
		}
	}
	return r
}

// NewValue returns the newly-created value v + s: the variable capital the
// wages recover plus the undivided surplus-value the streams partition
// (profit + rent). This is all the living labour added — nothing more exists to
// be distributed.
func NewValue(streams []RevenueStream) int64 {
	return VariableCapital(streams) + SumActualSource(streams)
}

// CheckConservation reports whether the streams divide surplusValue, the
// surplus-value produced, without remainder or double count. Returns
// ErrSurplusNotConserved unless
//
//   - capital's and land's apparent revenues each equal the part of
//     surplus-value they really are,
//   - the labour stream claims no surplus-value, and
//   - those parts add up to surplusValue.
//
// The three revenues then sum to v + s. Ch. 48 takes capital's revenue after
// rent: "the deduction of rent is assumed" (#403). So 17 + 3 + 80 = 100 holds
// for s = 20 and 20 + 3 + 80 = 103 does not. The fetish is that parts of one
// value appear to come from three independent sources; it adds nothing to the sum.
func CheckConservation(streams []RevenueStream, surplusValue int64) error {
	for _, s := range streams {
		if s.Source == RevenueSourceLabour {
			if s.ActualSource != 0 {
				return ErrSurplusNotConserved
			}
			continue
		}
		if s.ApparentRevenue != s.ActualSource {
			return ErrSurplusNotConserved
		}
	}
	if SumActualSource(streams) != surplusValue {
		return ErrSurplusNotConserved
	}
	return nil
}

// RateOfSurplusValueBP is the surplus-value the streams divide over the variable
// capital the wages recover, in basis points; 0 when there are no wages. With
// necessary and surplus-labour both 3 it is 100%; with 9 and 3, 33⅓%.
func RateOfSurplusValueBP(streams []RevenueStream) int64 {
	v := VariableCapital(streams)
	if v <= 0 {
		return 0
	}
	return SumActualSource(streams) * 10000 / v
}

// newID returns a fresh 96-bit hex string from crypto/rand.
func newID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("revenue: rand: %w", err))
	}
	return hex.EncodeToString(b[:])
}
