// Package rent — Ch. 43 types: Differential Rent II, Third Case (Rising Price
// of Production). Engels-completed (Tables XI–XXIV). Price rises when added
// capital yields below average or a new inferior soil enters. Differential rent
// is an arithmetic progression of rent differences from the rentless regulating
// soil. THIS CHAPTER USES ENGELS'S SHILLINGS + BUSHELS, kept distinct from the
// quarter types of earlier chapters. Capital is in whole shillings; rent and price
// are in old pence, 12 to the shilling, since Table XXIV has rents of 33¾s steps
// and a total of 581¼s.
//
// Engels Table XI: base=0, increment=12, grades=5 → [0,12,24,36,48] sum=120s.
package rent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// RisingPriceVariant enumerates the DR II rising-price sub-cases. Engels gives
// each eventuality "all three variants"; under A he names Tables XIX, XX and XXI
// though the subheads set out only two, so the third (rising productivity) is
// numbered after the older five.
type RisingPriceVariant int

const (
	RisingPriceEventualityAVariant1 RisingPriceVariant = 1 // A regulates, constant productivity 2nd investment
	RisingPriceEventualityAVariant2 RisingPriceVariant = 2 // A regulates, falling productivity 2nd investment
	RisingPriceEventualityBVariant1 RisingPriceVariant = 3 // inferior soil 'a' regulates, constant productivity
	RisingPriceEventualityBVariant2 RisingPriceVariant = 4 // inferior soil 'a' regulates, falling productivity
	RisingPriceEventualityBVariant3 RisingPriceVariant = 5 // inferior soil 'a' regulates, rising productivity
	RisingPriceEventualityAVariant3 RisingPriceVariant = 6 // A regulates, rising productivity 2nd investment
)

// IsValid reports whether v is a defined RisingPriceVariant.
func (v RisingPriceVariant) IsValid() bool {
	return v >= RisingPriceEventualityAVariant1 && v <= RisingPriceEventualityAVariant3
}

// RegulatingLabel is the soil that regulates the price, and so yields no rent,
// in the variant's eventuality: A under eventuality A, the inferior a under B.
func (v RisingPriceVariant) RegulatingLabel() string {
	switch v {
	case RisingPriceEventualityBVariant1, RisingPriceEventualityBVariant2, RisingPriceEventualityBVariant3:
		return "a"
	default:
		return "A"
	}
}

// Ch. 43 errors.
var (
	ErrNoRegulatingSoil   = errors.New("rent: the soils do not include the regulating soil of the variant")
	ErrSoilBelowRegulator = errors.New("rent: a soil yields less for its capital than the regulating soil, so that soil cannot regulate the price")
)

// RisingPriceSoil is one acre of a rising-price table.
type RisingPriceSoil struct {
	Label            string `json:"label"`
	OutputBushels    int64  `json:"output_bushels"`
	CapitalShillings int64  `json:"capital_shillings"`
}

// ComputeRisingPriceRents derives each soil's rent, in pence, from the
// differences in yield against the rentless regulating soil, at the price of a
// bushel: rent is (output − the regulator's output for the same capital) × price.
// Absolute yield does not enter. The regulating soil's own rent is 0.
func ComputeRisingPriceRents(soils []RisingPriceSoil, regulatingLabel string, pricePerBushelPence int64) ([]int64, int64, error) {
	var reg *RisingPriceSoil
	for i := range soils {
		if soils[i].Label == regulatingLabel {
			reg = &soils[i]
			break
		}
	}
	if reg == nil || reg.CapitalShillings <= 0 {
		return nil, 0, ErrNoRegulatingSoil
	}
	rents := make([]int64, len(soils))
	var total int64
	for i, s := range soils {
		excess := s.OutputBushels*reg.CapitalShillings - reg.OutputBushels*s.CapitalShillings
		if excess < 0 {
			return nil, 0, ErrSoilBelowRegulator
		}
		rents[i] = roundHalfUp(excess*pricePerBushelPence, reg.CapitalShillings)
		total += rents[i]
	}
	return rents, total, nil
}

// RisingPriceDR2OutcomeID identifies a rising-price DR II outcome.
type RisingPriceDR2OutcomeID string

// NewRisingPriceDR2OutcomeID returns a fresh 96-bit hex ID.
func NewRisingPriceDR2OutcomeID() RisingPriceDR2OutcomeID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return RisingPriceDR2OutcomeID(hex.EncodeToString(b[:]))
}

// RisingPriceDR2Outcome tabulates a rising-price scenario in shillings + bushels.
// Rent and price are in old pence, 12 to the shilling, because Engels's figures
// are not all whole shillings: Table XXII has 7½s (90d) a bushel.
type RisingPriceDR2Outcome struct {
	ID                    RisingPriceDR2OutcomeID `json:"id"`
	Variant               RisingPriceVariant      `json:"variant"`
	TotalCapitalShillings int64                   `json:"total_capital_shillings"`
	TotalRentPence        int64                   `json:"total_rent_pence"`
	TotalOutputBushels    int64                   `json:"total_output_bushels"`
	PricePerBushelPence   int64                   `json:"price_per_bushel_pence"`
	CreatedAt             time.Time               `json:"created_at"`
}

// RentSequenceID identifies a rent-sequence record.
type RentSequenceID string

// NewRentSequenceID returns a fresh 96-bit hex ID.
func NewRentSequenceID() RentSequenceID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return RentSequenceID(hex.EncodeToString(b[:]))
}

// RentSequence is the arithmetic progression of rents across soil grades:
// rent[g] = BaseRent + (g-1)*Increment for g in 1..NumGrades.
type RentSequence struct {
	ID        RentSequenceID `json:"id"`
	BaseRent  int64          `json:"base_rent"`
	Increment int64          `json:"increment"`
	NumGrades int            `json:"num_grades"`
	CreatedAt time.Time      `json:"created_at"`
}

// EngelsTableEntryID identifies one Engels-table row.
type EngelsTableEntryID string

// NewEngelsTableEntryID returns a fresh 96-bit hex ID.
func NewEngelsTableEntryID() EngelsTableEntryID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("rent: rand: %w", err))
	}
	return EngelsTableEntryID(hex.EncodeToString(b[:]))
}

// EngelsTableEntry is one soil-grade row from an Engels Ch. 43 table
// (Tables XI–XXIV), in bushels, capital in shillings, rent in pence, with a string grade label (A–E, 'a').
type EngelsTableEntry struct {
	ID               EngelsTableEntryID `json:"id"`
	TableNumber      int                `json:"table_number"`
	SoilGradeLabel   string             `json:"soil_grade_label"`
	OutputBushels    int64              `json:"output_bushels"`
	RentPence        int64              `json:"rent_pence"`
	CapitalShillings int64              `json:"capital_shillings"`
	CreatedAt        time.Time          `json:"created_at"`
}

// ComputeRentSequence returns the rents for grades 1..numGrades where
// rent[g] = baseRent + (g-1)*increment. numGrades <= 0 returns a non-nil
// empty slice. Deterministic.
//
// Engels Table XI: ComputeRentSequence(0, 12, 5) == [0,12,24,36,48] (sum 120).
func ComputeRentSequence(baseRent, increment int64, numGrades int) []int64 {
	capacity := numGrades
	if capacity < 0 {
		capacity = 0
	}
	out := make([]int64, 0, capacity)
	for g := 1; g <= numGrades; g++ {
		out = append(out, baseRent+int64(g-1)*increment)
	}
	return out
}
