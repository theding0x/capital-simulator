package agent_test

import (
	"errors"
	"math"
	"testing"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
)

// § 12-hour day, 24 pieces: daily wage 3s. = 144 farthings → piece price = 144/24 = 6 farthings (1½d.)
func TestExactPiecePrice_24Pieces(t *testing.T) {
	t.Parallel()

	got, err := agent.ExactPiecePrice(144, 24)
	if err != nil || got != 6 {
		t.Errorf("ExactPiecePrice(144, 24) = %d, %v; want 6", got, err)
	}
	// invariant: price × normalOutput == dailyWage
	if got*24 != 144 {
		t.Errorf("invariant broken: %d×24 = %d, want 144", got, got*24)
	}
}

// § doubled productiveness, 48 pieces: same daily wage 144 farthings → piece price = 144/48 = 3 farthings (¾d.)
func TestExactPiecePrice_48Pieces(t *testing.T) {
	t.Parallel()

	got, err := agent.ExactPiecePrice(144, 48)
	if err != nil || got != 3 {
		t.Errorf("ExactPiecePrice(144, 48) = %d, %v; want 3", got, err)
	}
	if got*48 != 144 {
		t.Errorf("invariant broken: %d×48 = %d, want 144", got, got*48)
	}
}

// 3s. is 36 pence and 144 farthings (#526, R-5c0c83).
func TestPenceToFarthings(t *testing.T) {
	t.Parallel()
	if got := agent.PenceToFarthings(36); got != 144 {
		t.Errorf("PenceToFarthings(36) = %d, want 144", got)
	}
}

func TestExactPiecePrice_RemainderRefused(t *testing.T) {
	t.Parallel()
	if _, err := agent.ExactPiecePrice(144, 25); !errors.Is(err, agent.ErrPiecePriceNotExact) {
		t.Errorf("ExactPiecePrice(144, 25) err = %v, want ErrPiecePriceNotExact", err)
	}
	if _, err := agent.ExactPiecePrice(0, 24); !errors.Is(err, agent.ErrPieceWagePriceFarthings) {
		t.Errorf("ExactPiecePrice(0, 24) err = %v, want ErrPieceWagePriceFarthings", err)
	}
}

func TestPieceWageValidate_Bounds(t *testing.T) {
	t.Parallel()
	base := agent.PieceWage{AgentID: "5eed00000000000000210001", PriceFarthings: 6, NormalOutput: 24}
	if err := base.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	withForm := base
	withForm.WageFormID = "5eed00000000000000190001"
	withForm.PriceFarthings = 0
	if err := withForm.Validate(); !errors.Is(err, agent.ErrPieceWagePriceFarthings) {
		t.Errorf("zero price with wage form: err = %v, want ErrPieceWagePriceFarthings", err)
	}
	huge := base
	huge.PriceFarthings = agent.Farthings(math.MaxInt64 / 2)
	huge.NormalOutput = 3
	if err := huge.Validate(); !errors.Is(err, agent.ErrPieceWageTooLarge) {
		t.Errorf("overflowing implied wage: err = %v, want ErrPieceWageTooLarge", err)
	}
}

func TestSubContractValidate_AssistantPositive(t *testing.T) {
	t.Parallel()
	sc := agent.SubContract{HeadLabourerID: "5eed00000000000000210001", PieceRateFarthings: math.MaxInt64, AssistantRateFarthings: -1}
	if err := sc.Validate(); !errors.Is(err, agent.ErrSubContractAssistant) {
		t.Errorf("negative assistant rate: err = %v, want ErrSubContractAssistant", err)
	}
}

// § piece value > piece price: day value product = 6s. = 288 farthings, 24 pieces → piece value = 12 farthings (3d.)
func TestComputePieceValue_ExceedsPiecePrice(t *testing.T) {
	t.Parallel()

	piecePrice, _ := agent.ExactPiecePrice(144, 24) // 6 farthings — wage side
	pieceValue := agent.ComputePieceValue(288, 24)  // 12 farthings — value side
	if pieceValue <= piecePrice {
		t.Errorf("piece value %d must exceed piece price %d", pieceValue, piecePrice)
	}
	if pieceValue != 12 {
		t.Errorf("ComputePieceValue(288, 24) = %d, want 12", pieceValue)
	}
}

// § accepted session: 24 pieces × 6 farthings piece price = 144 farthings earnings
func TestComputePieceEarnings_Accepted(t *testing.T) {
	t.Parallel()

	pw := agent.PieceWage{PriceFarthings: 6, NormalOutput: 24}
	s := agent.PieceSession{PiecesProduced: 24, QualityOutcome: agent.QualityAccepted}
	got := agent.ComputePieceEarnings(s, pw)
	if got != 144 {
		t.Errorf("ComputePieceEarnings accepted = %d, want 144", got)
	}
}

// § rejected session earns nothing — quality control enforced by the wage form itself
func TestComputePieceEarnings_Rejected(t *testing.T) {
	t.Parallel()

	pw := agent.PieceWage{PriceFarthings: 6, NormalOutput: 24}
	s := agent.PieceSession{PiecesProduced: 24, QualityOutcome: agent.QualityRejected}
	got := agent.ComputePieceEarnings(s, pw)
	if got != 0 {
		t.Errorf("ComputePieceEarnings rejected = %d, want 0", got)
	}
}

// § sub-contract sweating: head keeps spread = piece_rate - assistant_rate
func TestSubContractSpread(t *testing.T) {
	t.Parallel()

	sc := agent.SubContract{
		HeadLabourerID:         "head-x",
		AssistantIDs:           []agent.AgentID{"assist-a", "assist-b"},
		PieceRateFarthings:     6,
		AssistantRateFarthings: 4,
	}
	got := agent.SubContractSpread(sc)
	if got != 2 {
		t.Errorf("SubContractSpread = %d, want 2", got)
	}
}

// Validate: normal_output zero is rejected
func TestPieceWage_Validate_ZeroOutput(t *testing.T) {
	t.Parallel()

	pw := agent.PieceWage{AgentID: "agent-1", PriceFarthings: 6, NormalOutput: 0}
	if err := pw.Validate(); err == nil {
		t.Error("expected error for zero normal_output, got nil")
	}
}

// Validate: SubContract spread must be positive
func TestSubContract_Validate_InvertedSpread(t *testing.T) {
	t.Parallel()

	sc := agent.SubContract{
		HeadLabourerID:         "head-x",
		PieceRateFarthings:     3,
		AssistantRateFarthings: 6,
	}
	if err := sc.Validate(); err == nil {
		t.Error("expected error for inverted spread, got nil")
	}
}
