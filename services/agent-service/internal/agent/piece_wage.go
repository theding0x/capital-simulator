package agent

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"time"
)

// PieceWageID is a 96-bit hex identifier for PieceWage records.
type PieceWageID string

func (id PieceWageID) IsZero() bool { return id == "" }

func NewPieceWageID() PieceWageID {
	b := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return PieceWageID(hex.EncodeToString(b))
}

// SubContractID is a 96-bit hex identifier for SubContract records.
type SubContractID string

func (id SubContractID) IsZero() bool { return id == "" }

func NewSubContractID() SubContractID {
	b := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic(err)
	}
	return SubContractID(hex.EncodeToString(b))
}

// QualityOutcome records whether a piece-work session was accepted or rejected.
type QualityOutcome string

const (
	QualityAccepted QualityOutcome = "accepted"
	QualityRejected QualityOutcome = "rejected"
)

// Farthings is a quarter-penny, the unit of every piece-wage price. Ch. 21's
// piece prices (1½d. = 6f.) are not whole pence, so piece wages count in
// farthings while Ch. 19/20 wages count in Pence (#526, R-5c0c83).
type Farthings int64

// FarthingsPerPenny is the number of farthings in one penny.
const FarthingsPerPenny = 4

// PenceToFarthings converts a whole-pence amount to farthings exactly.
func PenceToFarthings(p Pence) Farthings { return Farthings(int64(p) * FarthingsPerPenny) }

// ErrPiecePriceNotExact is returned when a daily wage does not divide into
// whole farthings per piece. Truncating would make the implied daily wage
// (price × normal output) fall below the wage it was derived from.
var ErrPiecePriceNotExact = errors.New("piece_wage: daily wage does not divide into whole farthings per piece")

// ExactPiecePrice returns dailyWage / normalOutput in farthings, refusing a
// remainder.
func ExactPiecePrice(dailyWage Farthings, normalOutput int64) (Farthings, error) {
	if normalOutput <= 0 {
		return 0, ErrPieceWageNormalOutput
	}
	if dailyWage <= 0 {
		return 0, ErrPieceWagePriceFarthings
	}
	if int64(dailyWage)%normalOutput != 0 {
		return 0, fmt.Errorf("%w: %df over %d pieces", ErrPiecePriceNotExact, dailyWage, normalOutput)
	}
	return dailyWage / Farthings(normalOutput), nil
}

// PieceWage is a piece-rate wage contract: the price per accepted piece and the
// number of pieces socially expected in one working day. PriceFarthings is
// in farthings (Farthings).
type PieceWage struct {
	ID             PieceWageID `json:"id"`
	AgentID        AgentID     `json:"agent_id"`
	WageFormID     WageFormID  `json:"wage_form_id,omitempty"`
	PriceFarthings Farthings   `json:"price_farthings"`
	NormalOutput   int64       `json:"normal_output"`
	CreatedAt      time.Time   `json:"created_at"`
}

// PieceSession holds the output of a piece-work session for earnings calculation.
type PieceSession struct {
	PiecesProduced int64          `json:"pieces_produced"`
	QualityOutcome QualityOutcome `json:"quality_outcome"`
}

// SubContract models the sweating system: a head labourer contracts with the
// capitalist at PieceRateFarthings and pays assistants AssistantRateFarthings, keeping
// the spread.
type SubContract struct {
	ID                     SubContractID `json:"id"`
	HeadLabourerID         AgentID       `json:"head_labourer_id"`
	AssistantIDs           []AgentID     `json:"assistant_ids"`
	PieceRateFarthings     Farthings     `json:"piece_rate_farthings"`
	AssistantRateFarthings Farthings     `json:"assistant_rate_farthings"`
	CreatedAt              time.Time     `json:"created_at"`
}

var (
	ErrPieceWageNormalOutput   = errors.New("piece_wage: normal_output must be positive")
	ErrPieceWagePriceFarthings = errors.New("piece_wage: price_farthings must be positive")
	ErrSubContractNoHead       = errors.New("sub_contract: head_labourer_id is required")
	ErrSubContractSpread       = errors.New("sub_contract: piece_rate_farthings must exceed assistant_rate_farthings")
	ErrSubContractAssistant    = errors.New("sub_contract: assistant_rate_farthings must be positive")
	// ErrPieceWageTooLarge is returned when price × normal_output (the
	// implied daily wage) would overflow int64 farthings.
	ErrPieceWageTooLarge = errors.New("piece_wage: price_farthings × normal_output is too large")
)

func (pw PieceWage) Validate() error {
	if pw.AgentID.IsZero() {
		return errors.New("piece_wage: agent_id is required")
	}
	if pw.PriceFarthings <= 0 {
		return ErrPieceWagePriceFarthings
	}
	if pw.NormalOutput <= 0 {
		return ErrPieceWageNormalOutput
	}
	if int64(pw.PriceFarthings) > math.MaxInt64/pw.NormalOutput {
		return ErrPieceWageTooLarge
	}
	return nil
}

func (sc SubContract) Validate() error {
	if sc.HeadLabourerID.IsZero() {
		return ErrSubContractNoHead
	}
	if sc.AssistantRateFarthings <= 0 {
		return ErrSubContractAssistant
	}
	if sc.PieceRateFarthings <= sc.AssistantRateFarthings {
		return ErrSubContractSpread
	}
	return nil
}

// ComputePieceValue returns the piece value as dayValueProduct / normalOutput.
// Always exceeds the ExactPiecePrice when dayValueProduct > dailyWage because
// the day's value product includes the unpaid surplus labour.
func ComputePieceValue(dayValueProduct Farthings, normalOutput int64) Farthings {
	return dayValueProduct / Farthings(normalOutput)
}

// ComputePieceEarnings returns total earnings for a session: accepted pieces
// multiplied by the piece price. Rejected sessions earn nothing — quality
// control is enforced by the wage form itself.
func ComputePieceEarnings(s PieceSession, pw PieceWage) Farthings {
	if s.QualityOutcome != QualityAccepted {
		return 0
	}
	return Farthings(s.PiecesProduced) * pw.PriceFarthings
}

// SubContractSpread returns the earnings per piece the head labourer keeps
// after paying assistants — the "gain of middlemen" Marx identifies.
func SubContractSpread(sc SubContract) Farthings {
	return sc.PieceRateFarthings - sc.AssistantRateFarthings
}
