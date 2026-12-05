package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/theding0x/capital-simulator/services/finance-service/internal/profit"
)

// Vol. III Ch. 6 §II (#526, R-4f97ab): Marx's appreciation of labour-power,
// 400v + 600s → 500v + 500s with c = 2,000, ties up £100 and drops p' from
// 25% to 20%; at the old outlay only 400 labourers, £400 of surplus-value and
// £1,600 of constant capital.
func TestGetVariableCapitalRevaluation_Marx(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	res, err := http.Get(ts.URL + "/v1/profit/variable-capital-revaluation?labourers=500&constant_capital=2000&value_product=1000&original_variable_capital=400&new_variable_capital=500")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var got profit.VariableCapitalRevaluationResult
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Kind != profit.RevaluationAppreciation || got.Released != -100 || got.OldProfitRateBP != 2500 || got.NewProfitRateBP != 2000 ||
		got.LabourersAtOldOutlay != 400 || got.SurplusValueAtOldOutlay != 400 || got.ConstantCapitalForLabourers != 1600 {
		t.Errorf("got %+v", got)
	}
}

func TestGetVariableCapitalRevaluation_BadInput(t *testing.T) {
	t.Parallel()
	ts, _ := newFinanceTestServer(t)
	for _, q := range []string{
		"labourers=500&constant_capital=2000&value_product=1000&original_variable_capital=400",                        // missing
		"labourers=x&constant_capital=2000&value_product=1000&original_variable_capital=400&new_variable_capital=500", // not a number
		"labourers=0&constant_capital=2000&value_product=1000&original_variable_capital=400&new_variable_capital=500", // invalid
	} {
		res, err := http.Get(ts.URL + "/v1/profit/variable-capital-revaluation?" + q)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", q, res.StatusCode)
		}
	}
}
