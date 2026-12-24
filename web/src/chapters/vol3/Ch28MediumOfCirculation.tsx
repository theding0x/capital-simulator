import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type { CurrencyObservation } from "../../types";
import "./Ch28MediumOfCirculation.css";

function penceToMillions(pence: number): string {
  return `£${(pence / 100 / 1_000_000).toFixed(1)}m`;
}

function bpToPercent(bp: number): string {
  return `${(bp / 100).toFixed(1)}%`;
}

function coinShareBP(obs: CurrencyObservation): number {
  if (obs.total_currency_outstanding === 0) return 0;
  return Math.floor((obs.coin_function_amount * 10000) / obs.total_currency_outstanding);
}

// Mirror of ClassifyCurrency in the Go domain: Ch. 28 fixes no threshold.
function classifyCurrency(obs: CurrencyObservation): string {
  if (obs.coin_function_amount > obs.capital_transfer_amount) {
    return "revenue expenditure predominates: demand between consumers and dealers";
  }
  if (obs.capital_transfer_amount > obs.coin_function_amount) {
    return "capital transfer predominates: demand between capitalists";
  }
  return "neither revenue expenditure nor capital transfer predominates";
}

export function Ch28MediumOfCirculation() {
  const [observations, setObservations] = useState<CurrencyObservation[]>([]);
  const [listError, setListError] = useState<string | null>(null);

  const [name, setName] = useState("Illustrative bank of issue");
  const [total, setTotal] = useState(2_000_000_000);
  const [coinAmount, setCoinAmount] = useState(1_400_000_000);
  const [capitalAmount, setCapitalAmount] = useState(400_000_000);
  const [reserveAmount, setReserveAmount] = useState(800_000_000);
  const [reserveDesc, setReserveDesc] = useState("reserve (cf. the £8 million of the 1847 evidence)");
  const [description, setDescription] = useState("");
  const [createError, setCreateError] = useState<string | null>(null);
  const [splitError, setSplitError] = useState<string | null>(null);

  async function refresh() {
    try {
      const items = await financeApi.listCurrencyObservations();
      setObservations(items);
    } catch (e) {
      setListError(String(e));
    }
  }

  useEffect(() => {
    refresh().catch(() => {});
  }, []);

  function validate(): boolean {
    if (total <= 0) {
      setSplitError("Total currency outstanding must be > 0.");
      return false;
    }
    if (coinAmount + capitalAmount > total) {
      setSplitError("Coin + capital-transfer amounts must not exceed total outstanding.");
      return false;
    }
    if (reserveAmount < 0) {
      setSplitError("Reserve fund amount must be >= 0.");
      return false;
    }
    setSplitError(null);
    return true;
  }

  async function handleCreate() {
    if (!validate()) return;
    setCreateError(null);
    try {
      await financeApi.createCurrencyObservation({
        name,
        total_currency_outstanding: total,
        coin_function_amount: coinAmount,
        capital_transfer_amount: capitalAmount,
        reserve_amount: reserveAmount,
        reserve_description: reserveDesc,
        description,
      });
      await refresh();
    } catch (e) {
      setCreateError(String(e));
    }
  }

  const coinPct = total > 0 ? ((coinAmount / total) * 100).toFixed(1) : "—";
  const capitalPct = total > 0 ? ((capitalAmount / total) * 100).toFixed(1) : "—";

  return (
    <div className="v3-ch28">
      <section className="v3-ch28-intro">
        <p>
          Tooke and Fullarton conflate three distinct categories that Marx separates:
        </p>
        <ol className="v3-ch28-list">
          <li>
            <strong>Coin function</strong> — money as the{" "}
            <em>money-form of revenue</em>: wages spent by workers, retail
            purchases, consumer spending. Here money serves more as means of
            purchase, owing to the dispersion of purchases and sales.
          </li>
          <li>
            <strong>Capital-transfer function</strong> — money as the{" "}
            <em>money-form of capital</em>, transferring capital between
            capitalists. Here money serves mainly as means of payment, and much
            is settled by bills of exchange and book credits.
          </li>
          <li>
            <strong>Interest-bearing capital</strong> — the distinct M—M′ circuit,
            where money begets money without passing through production at all.
          </li>
        </ol>
        <p>
          Marx's correction: the difference between (1) and (2) is one between the
          money-form of revenue and the money-form of capital, not between currency
          and capital. The same money is equally currency in both functions, and in
          either sphere its mass is set by velocity, the mass of purchases and
          payments, the sum of prices and the balances to be settled; whether it
          represents capital or revenue is immaterial. Tooke's reduction of it to
          currency versus capital is the standpoint of a banker issuing his own
          notes. The capital-transfer sphere's need for currency contracts
          relatively in prosperity and expands in crisis, when credit contracts.
          Marx has no figure for the split itself, and rejects it as a real
          distinction between currency and capital. What the chapter does give is
          witnesses' mention of the £8 million lying in the Bank's coffers (1847)
          and Fullarton's returns, which show advances of capital moving
          independently of issues.
        </p>
      </section>

      {/* Seed exemplar card — illustrative; Ch. 28 gives no such split */}
      <section className="v3-ch28-section" aria-label="Illustrative bank-of-issue exemplar">
        <h4>Illustrative exemplar (not Marx's figures)</h4>
        <p className="v3-ch28-subintro">
          Only the £8m reserve echoes the chapter (the 1847 evidence). The £20m total and
          the £14m / £4m split are invented to exercise the arithmetic.
        </p>
        <div className="v3-ch28-seed-card">
          <div className="v3-ch28-seed-row">
            <span className="v3-ch28-seed-label">Notes outstanding</span>
            <span className="v3-ch28-seed-val">£20m, illustrative (2,000,000,000 pence)</span>
          </div>
          <div className="v3-ch28-seed-row">
            <span className="v3-ch28-seed-label">Reserve (1847 evidence)</span>
            <span className="v3-ch28-seed-val">£8m (800,000,000 pence)</span>
          </div>
          <div className="v3-ch28-seed-row">
            <span className="v3-ch28-seed-label">Coin function (retail/wages)</span>
            <span className="v3-ch28-seed-val">£14m, illustrative — 70% of total (7000 bp)</span>
          </div>
          <div className="v3-ch28-seed-row">
            <span className="v3-ch28-seed-label">Capital-transfer function</span>
            <span className="v3-ch28-seed-val">£4m, illustrative — settled via bills/book credit</span>
          </div>
          <div className="v3-ch28-seed-verdict">
            On these illustrative figures the <strong>coin function</strong> predominates —
            currency serves mainly revenue expenditure.
          </div>
        </div>
      </section>

      {/* Create form */}
      <section className="v3-ch28-section" aria-label="Record a currency observation">
        <h4>Record a currency observation</h4>
        <p className="v3-ch28-subintro">
          Enter total notes outstanding and classify the split between coin function
          (retail/revenue) and capital-transfer function. The server validates that
          coin + capital-transfer ≤ total.
        </p>
        <div className="v3-ch28-form">
          <label>
            Name
            <input value={name} onChange={(e) => setName(e.target.value)} />
          </label>
          <label>
            Total currency outstanding (pence)
            <input
              type="number"
              min={1}
              value={total}
              onChange={(e) => setTotal(Number(e.target.value))}
            />
            <span className="v3-ch28-hint">{penceToMillions(total)}</span>
          </label>
          <label>
            Coin function amount — revenue expenditure (pence)
            <input
              type="number"
              min={0}
              value={coinAmount}
              onChange={(e) => setCoinAmount(Number(e.target.value))}
            />
            <span className="v3-ch28-hint">{penceToMillions(coinAmount)} — {coinPct}% of total</span>
          </label>
          <label>
            Capital-transfer amount — productive-capital movement (pence)
            <input
              type="number"
              min={0}
              value={capitalAmount}
              onChange={(e) => setCapitalAmount(Number(e.target.value))}
            />
            <span className="v3-ch28-hint">{penceToMillions(capitalAmount)} — {capitalPct}% of total</span>
          </label>
          <label>
            Reserve fund amount (pence, &ge; 0)
            <input
              type="number"
              min={0}
              value={reserveAmount}
              onChange={(e) => setReserveAmount(Number(e.target.value))}
            />
            <span className="v3-ch28-hint">{penceToMillions(reserveAmount)} held against demand</span>
          </label>
          <label>
            Reserve fund description
            <input value={reserveDesc} onChange={(e) => setReserveDesc(e.target.value)} />
          </label>
          <label>
            Description
            <input value={description} onChange={(e) => setDescription(e.target.value)} />
          </label>
        </div>
        {splitError && <p className="v3-ch28-error">{splitError}</p>}
        <button className="v3-ch28-btn" onClick={handleCreate}>
          Save observation
        </button>
        {createError && <p className="v3-ch28-error">{createError}</p>}
      </section>

      {/* Stored observations */}
      <section className="v3-ch28-section" aria-label="Stored currency observations">
        <h4>Stored observations</h4>
        {listError && <p className="v3-ch28-error">{listError}</p>}
        <div className="v3-ch28-cards">
          {observations.length === 0 && (
            <p className="v3-ch28-subintro">No observations stored yet.</p>
          )}
          {observations.map((o) => (
            <div className="v3-ch28-card" key={o.id}>
              <div className="v3-ch28-card-name">{o.name}</div>
              <div className="v3-ch28-card-rows">
                <div className="v3-ch28-card-row">
                  <span>Total outstanding</span>
                  <span>{penceToMillions(o.total_currency_outstanding)}</span>
                </div>
                <div className="v3-ch28-card-row">
                  <span>Coin function</span>
                  <span>
                    {penceToMillions(o.coin_function_amount)}
                    {" — "}
                    {bpToPercent(coinShareBP(o))} of total
                  </span>
                </div>
                <div className="v3-ch28-card-row">
                  <span>Capital-transfer</span>
                  <span>{penceToMillions(o.capital_transfer_amount)}</span>
                </div>
                <div className="v3-ch28-card-row">
                  <span>Reserve</span>
                  <span>
                    {penceToMillions(o.reserve_fund.amount)}
                    {o.reserve_fund.description ? ` — ${o.reserve_fund.description}` : ""}
                  </span>
                </div>
              </div>
              <div className="v3-ch28-verdict">{classifyCurrency(o)}</div>
              {o.description && (
                <div className="v3-ch28-desc">{o.description}</div>
              )}
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
