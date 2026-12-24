package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/circulation"
	"github.com/theding0x/capital-simulator/services/simulation-engine/internal/store"
)

// circuitForm names one of the three forms of the circuit.
type circuitForm int

const (
	moneyForm circuitForm = iota
	productiveForm
	commodityForm
)

// cPrimeViews collects C′ as each circuit ic names records it, leaving out
// the form skip. A circuit that has recorded no C′ yet contributes nothing.
// missing reports that ic names a circuit that does not exist.
func (h *Handler) cPrimeViews(ctx context.Context, ic circulation.IndustrialCapital, skip ...circuitForm) (views []circulation.CommodityCapitalView, missing bool, err error) {
	skipped := func(f circuitForm) bool { return len(skip) > 0 && skip[0] == f }
	absent := func(e error) error {
		if errors.Is(e, store.ErrNotFound) {
			missing = true
			return nil
		}
		return e
	}
	if !ic.MoneyCircuitID.IsZero() && !skipped(moneyForm) && h.MoneyCircuits != nil {
		mc, e := h.MoneyCircuits.GetMoneyCircuit(ctx, ic.MoneyCircuitID)
		if e != nil {
			if err = absent(e); err != nil {
				return nil, false, err
			}
		} else if c := mc.Commodity; c != nil {
			views = append(views, circulation.CommodityCapitalView{CapitalValuePence: c.ValueOriginal, SurplusPence: c.ValueSurplus})
		}
	}
	if !ic.ProductiveCircuitID.IsZero() && !skipped(productiveForm) && h.ProductiveCircuits != nil {
		pc, e := h.ProductiveCircuits.GetProductiveCircuit(ctx, ic.ProductiveCircuitID)
		if e != nil {
			if err = absent(e); err != nil {
				return nil, false, err
			}
		} else if c := pc.ExitCommodity; c != nil {
			views = append(views, circulation.CommodityCapitalView{CapitalValuePence: c.ValueOriginal, SurplusPence: c.ValueSurplus})
		}
	}
	if !ic.CommodityCircuitID.IsZero() && !skipped(commodityForm) && h.CommodityCircuits != nil {
		cc, e := h.CommodityCircuits.GetCommodityCircuit(ctx, ic.CommodityCircuitID)
		if e != nil {
			if err = absent(e); err != nil {
				return nil, false, err
			}
		} else if !cc.IsFirstInvestment || cc.Initial.SurplusPence != 0 {
			// A first investment without s opens on C: it records no C′.
			views = append(views, circulation.CommodityCapitalView{CapitalValuePence: cc.Initial.ValueOriginalPence(), SurplusPence: cc.Initial.SurplusPence})
		}
	}
	return views, missing, nil
}

// refuseDivergentCircuits guards the creation of an industrial capital: every
// circuit it names must exist, and those that have recorded a C′ must have
// recorded the same one (#599, R-ea5ea2).
func (h *Handler) refuseDivergentCircuits(w http.ResponseWriter, r *http.Request, ic circulation.IndustrialCapital) bool {
	views, missing, err := h.cPrimeViews(r.Context(), ic)
	switch {
	case err != nil:
		h.writeServerError(w, err)
	case missing:
		writeError(w, http.StatusBadRequest, "industrial capital names a circuit that does not exist")
	default:
		if err := circulation.CheckOneCommodityCapital(views...); err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return true
		}
		return false
	}
	return true
}

// refuseDivergentCPrime guards the record of C′ on a money or productive
// circuit: it must be the C′ the other circuits of the same industrial
// capital carry.
func (h *Handler) refuseDivergentCPrime(w http.ResponseWriter, r *http.Request, form circuitForm, id string, incoming circulation.CommodityCapitalView) bool {
	if h.IndustrialCapitals == nil {
		return false
	}
	ics, err := h.IndustrialCapitals.ListIndustrialCapitals(r.Context(), "", "", "")
	if err != nil {
		h.writeServerError(w, err)
		return true
	}
	for _, ic := range ics {
		// MySQL matches ids without regard to case, so this must too.
		if form == moneyForm && !strings.EqualFold(string(ic.MoneyCircuitID), id) ||
			form == productiveForm && !strings.EqualFold(string(ic.ProductiveCircuitID), id) {
			continue
		}
		views, _, err := h.cPrimeViews(r.Context(), ic, form)
		if err != nil {
			h.writeServerError(w, err)
			return true
		}
		if err := circulation.CheckOneCommodityCapital(append(views, incoming)...); err != nil {
			writeError(w, http.StatusConflict, err.Error())
			return true
		}
	}
	return false
}
