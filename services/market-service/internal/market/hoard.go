package market

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
)

// HoardID uniquely identifies a Hoard.
type HoardID string

// NewHoardID returns a new random 96-bit hex hoard ID.
func NewHoardID() HoardID {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Errorf("market: rand: %w", err))
	}
	return HoardID(hex.EncodeToString(b[:]))
}

// IsZero reports whether the ID is the empty string.
func (id HoardID) IsZero() bool { return id == "" }

// Hoard is money withdrawn from circulation as a store of value.
//
// "Money becomes petrified into a hoard, and the seller of commodities
// becomes a hoarder of money." (Capital Vol. I, Ch. 3 §3.a)
//
// The hoarder breaks the rhythm of C—M—C by stopping at M. The amount in
// pence is the gold-equivalent quantity withheld.
//
// Scale (R-9a2754): every Ch. 3 money magnitude is canonical money.Pence,
// 240 to the pound, the one scale CircuitLeg.Price already uses, so that
// hoards, obligations, prices and MoneyRequired are commensurable.
type Hoard struct {
	ID        HoardID     `json:"id"`
	OwnerID   OwnerID     `json:"owner_id"`
	Amount    money.Pence `json:"amount"`
	CreatedAt time.Time   `json:"created_at"`
}

// Validate checks that h is well-formed.
func (h Hoard) Validate() error {
	if h.OwnerID.IsZero() {
		return errors.New("market: hoard owner_id is required")
	}
	if h.Amount <= 0 {
		return errors.New("market: hoard amount must be positive")
	}
	return nil
}
