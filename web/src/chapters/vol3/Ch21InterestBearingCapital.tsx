import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type { InterestBearingCapital } from "../../types";
import "./Ch21InterestBearingCapital.css";

function pence(p: number): string {
  return `£${(p / 100).toFixed(2)}`;
}

function bpToPercent(bp: number): string {
  return `${(bp / 100).toFixed(2)}%`;
}

// Exemplars of the M—M' circuit. The first is Marx's (Vol. III Ch. 21): with an
// average rate of profit of 20%, a £100 machine yields £20, and £5 at the close
// of the year is paid to the owner of the £100. The second is a generic loan,
// illustrative: the chapter gives no £5,000 at 15%. (£1,000 at 5% is Ch. 24's.)
const SEED_EXEMPLARS = [
  {
    label: "£100, average profit 20%, £5 interest for the year (Marx, Ch. 21)",
    money_advanced: 10000,
    interest_rate_bp: 500,
    average_profit_rate_bp: 2000,
    loan_term_days: 365,
    interest_earned: 500,
    money_returned: 10500,
  },
  {
    label: "£5,000 at 15% for 180 days (illustrative)",
    money_advanced: 500000,
    interest_rate_bp: 1500,
    average_profit_rate_bp: 2000,
    loan_term_days: 180,
    interest_earned: 36986,
    money_returned: 536986,
  },
];

// Interest accrues pro rata over the term on an actual/365 basis, rounded half up.
// Mirrors credit.NewInterestBearingCapital.
function accrueInterest(advanced: number, rateBP: number, termDays: number): number {
  const n = BigInt(advanced) * BigInt(rateBP) * BigInt(termDays);
  const denom = 10000n * 365n;
  return Number((n + denom / 2n) / denom);
}

export function Ch21InterestBearingCapital() {
  const [items, setItems] = useState<InterestBearingCapital[]>([]);
  const [listError, setListError] = useState<string | null>(null);

  // Create-form state.
  const [moneyAdvanced, setMoneyAdvanced] = useState(100000);
  const [interestRateBP, setInterestRateBP] = useState(500);
  const [loanTermDays, setLoanTermDays] = useState(365);
  const [averageProfitRateBP, setAverageProfitRateBP] = useState(2000);
  // Optional sourcing (#579). A record id replaces its number, which is then not sent.
  const [generalRateId, setGeneralRateId] = useState("");
  const [rateOfInterestId, setRateOfInterestId] = useState("");
  const [moneyCircuitId, setMoneyCircuitId] = useState("");
  const [createError, setCreateError] = useState<string | null>(null);

  // Live-preview derived values.
  const inputsValid =
    moneyAdvanced > 0 && interestRateBP > 0 && loanTermDays > 0 && averageProfitRateBP > 0;
  const interestBelowProfit = interestRateBP < averageProfitRateBP;
  const previewInterest = inputsValid
    ? accrueInterest(moneyAdvanced, interestRateBP, loanTermDays)
    : 0;
  const previewReturned = moneyAdvanced + previewInterest;
  // Interest as a share of the profit the same capital yields over the same term.
  const interestShareOfProfit = averageProfitRateBP > 0 ? interestRateBP / averageProfitRateBP : 0;

  async function refreshItems() {
    try {
      const data = await financeApi.listInterestBearingCapitals();
      setItems(data);
    } catch (e) {
      setListError(String(e));
    }
  }

  useEffect(() => {
    refreshItems().catch(() => {});
  }, []);

  async function handleCreate() {
    setCreateError(null);
    try {
      await financeApi.createInterestBearingCapital({
        money_advanced: moneyAdvanced,
        interest_rate_bp: rateOfInterestId ? 0 : interestRateBP,
        loan_term_days: loanTermDays,
        average_profit_rate_bp: generalRateId ? 0 : averageProfitRateBP,
        ...(generalRateId ? { general_rate_id: generalRateId } : {}),
        ...(rateOfInterestId ? { rate_of_interest_id: rateOfInterestId } : {}),
        ...(moneyCircuitId ? { money_circuit_id: moneyCircuitId } : {}),
      });
      await refreshItems();
    } catch (e) {
      setCreateError(String(e));
    }
  }

  return (
    <div className="v3-ch21">
      <section className="v3-ch21-intro">
        <p>
          Interest-bearing capital is money-capital advanced to a functioning capitalist and
          returned with interest: the <strong>M—M′</strong> circuit. Interest is a portion of
          the average profit earned on the borrowed capital, paid by the borrower (functioning
          capitalist) to the lender (money capitalist). The money-capitalist creates{" "}
          <em>no new value</em> — interest is a redistribution of already-produced
          surplus-value. The functioning capitalist retains the{" "}
          <strong>profit of enterprise</strong> (average profit minus interest).
        </p>
      </section>

      {/* Canonical Marx exemplars */}
      <section className="v3-ch21-section" aria-label="M—M′ circuit exemplars">
        <h4>M—M′ circuit — exemplars</h4>
        <p className="v3-ch21-subintro">
          InterestEarned = roundHalfUp(MoneyAdvanced &times; InterestRateBP &times; LoanTermDays,
          10000 &times; 365): a simple annual rate, accruing pro rata over the term.
          Interest is a part of profit, so InterestRateBP &lt; AverageProfitRateBP.
          NewValueCreated = 0 always.
        </p>
        <div className="v3-ch21-cards">
          {SEED_EXEMPLARS.map((ex) => (
            <div key={ex.label} className="v3-ch21-card">
              <div className="v3-ch21-card-label">{ex.label}</div>
              <div className="v3-ch21-circuit">
                <span className="v3-ch21-node v3-ch21-node--m">
                  M {pence(ex.money_advanced)}
                </span>
                <span className="v3-ch21-arrow">&#8594;</span>
                <span className="v3-ch21-node v3-ch21-node--mprime">
                  M′ {pence(ex.money_returned)}
                </span>
              </div>
              <div className="v3-ch21-meta">
                <span>Rate: {bpToPercent(ex.interest_rate_bp)}</span>
                <span>Average profit: {bpToPercent(ex.average_profit_rate_bp)}</span>
                <span>Term: {ex.loan_term_days} days</span>
                <span>Interest: {pence(ex.interest_earned)}</span>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Create form */}
      <section className="v3-ch21-section" aria-label="Record an interest-bearing loan">
        <h4>Record an interest-bearing loan</h4>
        <div className="v3-ch21-form">
          <label>
            Money advanced (pence)
            <input
              type="number"
              min={1}
              value={moneyAdvanced}
              onChange={(e) => setMoneyAdvanced(Number(e.target.value))}
            />
            <span className="v3-ch21-hint">{pence(moneyAdvanced)}</span>
          </label>
          <label>
            Interest rate (basis points)
            <input
              type="number"
              min={1}
              value={interestRateBP}
              onChange={(e) => setInterestRateBP(Number(e.target.value))}
            />
            <span className="v3-ch21-hint">{bpToPercent(interestRateBP)}</span>
          </label>
          <label>
            Average rate of profit (basis points)
            <input
              type="number"
              min={1}
              value={averageProfitRateBP}
              onChange={(e) => setAverageProfitRateBP(Number(e.target.value))}
            />
            <span className="v3-ch21-hint">
              {bpToPercent(averageProfitRateBP)} — the average rate of profit that bounds interest
            </span>
          </label>
          <label>
            General rate record (optional id)
            <input
              type="text"
              value={generalRateId}
              onChange={(e) => setGeneralRateId(e.target.value.trim())}
              placeholder="stored general-rate id; replaces the average rate above"
            />
          </label>
          <label>
            Rate-of-interest record (optional id)
            <input
              type="text"
              value={rateOfInterestId}
              onChange={(e) => setRateOfInterestId(e.target.value.trim())}
              placeholder="stored rate-of-interest id; replaces the interest rate above"
            />
          </label>
          <label>
            Money circuit (Vol. II Ch. 1, optional id)
            <input
              type="text"
              value={moneyCircuitId}
              onChange={(e) => setMoneyCircuitId(e.target.value.trim())}
              placeholder="interest is a deduction from the surplus produced in P"
            />
          </label>
          <label>
            Loan term (days)
            <input
              type="number"
              min={1}
              value={loanTermDays}
              onChange={(e) => setLoanTermDays(Number(e.target.value))}
            />
          </label>
        </div>

        {/* Live preview */}
        <div className="v3-ch21-preview">
          <div className="v3-ch21-preview-row">
            <span className="v3-ch21-preview-label">Interest earned</span>
            <span className="v3-ch21-preview-value">{pence(previewInterest)}</span>
          </div>
          <div className="v3-ch21-preview-row">
            <span className="v3-ch21-preview-label">Money returned (M′)</span>
            <span className="v3-ch21-preview-value">{pence(previewReturned)}</span>
          </div>
          <div className="v3-ch21-preview-row">
            <span className="v3-ch21-preview-label">Interest as a share of profit</span>
            <span className="v3-ch21-preview-value">
              {interestBelowProfit
                ? `${(interestShareOfProfit * 100).toFixed(1)}%`
                : "not below profit — refused"}
            </span>
          </div>
          <div className="v3-ch21-preview-row">
            <span className="v3-ch21-preview-label">New value created</span>
            <span className="v3-ch21-preview-value v3-ch21-preview-zero">£0.00</span>
          </div>
        </div>

        <button
          type="button"
          className="v3-ch21-btn"
          disabled={!inputsValid || !interestBelowProfit}
          onClick={handleCreate}
        >
          Record loan
        </button>
        {createError && <p className="v3-ch21-error">{createError}</p>}
      </section>

      {/* List of stored loans */}
      {listError && <p className="v3-ch21-error">{listError}</p>}
      {items.length > 0 && (
        <section className="v3-ch21-section" aria-label="Stored interest-bearing loans">
          <h4>Recorded loans ({items.length})</h4>
          <div className="v3-ch21-cards">
            {items.map((ibc) => (
              <div key={ibc.id} className="v3-ch21-card v3-ch21-card--stored">
                <div className="v3-ch21-circuit">
                  <span className="v3-ch21-node v3-ch21-node--m">
                    M {pence(ibc.money_advanced)}
                  </span>
                  <span className="v3-ch21-arrow">&#8594;</span>
                  <span className="v3-ch21-node v3-ch21-node--mprime">
                    M′ {pence(ibc.money_returned)}
                  </span>
                </div>
                <div className="v3-ch21-meta">
                  <span>Rate: {bpToPercent(ibc.interest_rate_bp)}</span>
                  <span>
                    Average profit:{" "}
                    {ibc.average_profit_rate_bp > 0 ? bpToPercent(ibc.average_profit_rate_bp) : "unrecorded"}
                  </span>
                  <span>Term: {ibc.loan_term_days} days</span>
                  <span>Interest: {pence(ibc.interest_earned)}</span>
                </div>
                <div className="v3-ch21-no-value">
                  New value created: {pence(ibc.new_value_created)}
                </div>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
