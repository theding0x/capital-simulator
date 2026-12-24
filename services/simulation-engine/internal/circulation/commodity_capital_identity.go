package circulation

import "errors"

// ErrDivergentCommodityCapital: the circuits an industrial capital names must
// carry one and the same C′.
var ErrDivergentCommodityCapital = errors.New("circulation: the circuits of an industrial capital must carry one and the same C′ (the same c + v and the same s)")

// CommodityCapitalView is C′ as one form of the circuit records it: the
// capital-value c + v and the surplus-value s.
type CommodityCapitalView struct {
	CapitalValuePence Pence
	SurplusPence      Pence
}

// CheckOneCommodityCapital enforces that the views are of one C′. The money,
// productive and commodity circuits of an industrial capital are not three
// capitals but one seen from three starting points (Vol. II Ch. 4), so the
// value sold as W(C′) is the value P produced. A difference in either part
// is refused, even where the totals happen to agree (#599, R-ea5ea2).
func CheckOneCommodityCapital(views ...CommodityCapitalView) error {
	for i := 1; i < len(views); i++ {
		if views[i] != views[0] {
			return ErrDivergentCommodityCapital
		}
	}
	return nil
}
