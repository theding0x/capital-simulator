package decpence_test

import (
	"encoding/json"
	"testing"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/pkg/value"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/decpence"
)

func TestPenceCanonical(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   decpence.Pence
		want money.Pence
	}{{500, 1200}, {1, 2}, {-2, -5}}
	for _, c := range cases {
		if got := c.in.Canonical(); got != c.want {
			t.Errorf("Pence(%d).Canonical() = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestPenceLabourMinutes(t *testing.T) {
	t.Parallel()
	// Marx Vol. I Ch. 17 anchor: £5 = 500 decimal pence = 12,000 minutes = 200 hours.
	if got := decpence.Pence(500).LabourMinutes(); got != value.LabourMinutes(12000) {
		t.Errorf("500 -> %d minutes, want 12000", got)
	}
	if got := decpence.Pence(1).LabourMinutes(); got != value.LabourMinutes(24) {
		t.Errorf("1 -> %d minutes, want 24", got)
	}
}

func TestPenceJSONIsPlainNumber(t *testing.T) {
	t.Parallel()
	b, err := json.Marshal(decpence.Pence(500))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "500" {
		t.Errorf("json = %s, want 500", b)
	}
}
