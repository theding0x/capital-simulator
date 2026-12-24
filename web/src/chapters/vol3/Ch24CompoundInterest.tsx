import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type { CompoundInterestSchedule } from "../../types";
import "./Ch24CompoundInterest.css";

// FetishForm constants mirror credit.FetishForm.
const FETISH_FORMS: { value: number; label: string }[] = [
  { value: 1, label: "Simple Interest" },
  { value: 2, label: "Compound Interest" },
  { value: 3, label: "M—M' (pure fetish)" },
];

function bpToPercent(bp: number): string {
  return `${(bp / 100).toFixed(2)}%`;
}

function fetishLabel(form: number): string {
  return FETISH_FORMS.find((f) => f.value === form)?.label ?? String(form);
}

// Exemplars from Capital Vol. III Ch. 24. Marx's own magnitudes are marked as
// such; every other figure is illustrative.
const SEED_EXEMPLARS = [
  {
    label: "Dr. Price: one penny at 5% compound interest from the Saviour's birth (Marx)",
    detail:
      "Integer pence cannot carry it: a penny never grows by rounding, and the full span leaves int64. The scaled stand-in below is illustrative.",
    principal: 1,
    rate_bp: 500,
    period_years: 100,
  },
  {
    label: "Pitt's sinking fund: £250,000 (Marx); 5% and 10 periods are illustrative",
    detail:
      "Marx quotes the fund 'should have grown to £4,000,000 annually' with the expired annuities; that figure is quoted, not computed.",
    principal: 25000000,
    rate_bp: 500,
    period_years: 10,
  },
  {
    label: "Child: £100 at 10% for 70 years (Marx quotes £102,400)",
    detail:
      "Annual compounding gives 1.1^70, about £78,981; Child's £102,400 reckons a doubling every seven years, about 10.4% a year. The model's value is shown; the gap is the point.",
    principal: 10000,
    rate_bp: 1000,
    period_years: 70,
  },
];

// computePreview mirrors the Go integer compound iteration: round half up, and
// overflow (beyond int64) reported as null, where the server answers 422.
function computePreview(principal: number, rateBP: number, periodYears: number, form: number): bigint | null {
  if (principal <= 0 || rateBP <= 0 || periodYears <= 0) return null;
  const limit = 9223372036854775807n;
  if (form === 1) {
    // Simple interest: charged on the principal only.
    const total = BigInt(principal) + (BigInt(principal) * BigInt(rateBP) * BigInt(periodYears) + 5000n) / 10000n;
    return total > limit ? null : total;
  }
  const scale = 10000n + BigInt(rateBP);
  let v = BigInt(principal);
  for (let i = 0; i < periodYears; i++) {
    if (v > limit / scale) return null;
    const next = (v * scale + 5000n) / 10000n;
    if (next === v) break;
    v = next;
  }
  return v;
}

export function Ch24CompoundInterest() {
  const [items, setItems] = useState<CompoundInterestSchedule[]>([]);
  const [listError, setListError] = useState<string | null>(null);

  // Create-form state.
  const [principal, setPrincipal] = useState(10000);
  const [rateBP, setRateBP] = useState(500);
  const [periodYears, setPeriodYears] = useState(100);
  const [fetishForm, setFetishForm] = useState(2);
  // Optional real limits (0 = not sent).
  const [profitRateBP, setProfitRateBP] = useState(0);
  const [workdayMinutes, setWorkdayMinutes] = useState(0);
  const [necessaryMinutes, setNecessaryMinutes] = useState(0);
  const [labourers, setLabourers] = useState(1);
  const [workingDays, setWorkingDays] = useState(1);
  const [createError, setCreateError] = useState<string | null>(null);

  // Live preview of the integer iteration; null when invalid or beyond int64.
  const previewFinal = computePreview(principal, rateBP, periodYears, fetishForm);

  async function refreshItems() {
    try {
      const data = await financeApi.listCompoundInterestSchedules();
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
      await financeApi.createCompoundInterestSchedule({
        principal,
        rate_bp: rateBP,
        period_years: periodYears,
        fetish_form: fetishForm,
        ...(profitRateBP > 0 ? { profit_rate_bp: profitRateBP } : {}),
        ...(workdayMinutes > 0
          ? {
              workday_minutes: workdayMinutes,
              necessary_minutes: necessaryMinutes,
              labourers,
              working_days: workingDays,
            }
          : {}),
      });
      await refreshItems();
    } catch (e) {
      setCreateError(String(e));
    }
  }

  return (
    <div className="v3-ch24">
      <section className="v3-ch24-intro">
        <p>
          Interest-bearing capital in the form <strong>M—M'</strong> is the most fetishised
          form of capital: money appears to breed money automatically, erasing all trace of
          production and surplus-labour. The compound-interest formula{" "}
          <code>s = c(1+i)^n</code> captures this fetish mathematically.
        </p>
        <p>
          Dr. Price's penny, put out at the Saviour's birth at 5% compound interest, would have
          grown to more than a hundred and fifty millions of earths of solid gold; at simple
          interest, to a few shillings. The series leaves every representable magnitude, which
          the model reports as an overflow rather than a result. The qualitative limit is the
          working day: surplus-value is bounded by living labour, not by a mathematical formula.
        </p>
        <p>
          Price also forgets that interest of 5% presupposes a rate of profit of 15%, a rate that
          falls as accumulation proceeds, toward 10%, say. Name the rate of profit below and the
          interest rate must stay under it.
        </p>
        <p>
          Invariant: <code>new_value_created == 0</code> — the fetish form conceals but
          does not eliminate the zero-value-creation character of money as such.
        </p>
      </section>

      {/* Canonical Marx exemplars */}
      <section className="v3-ch24-section" aria-label="Compound interest exemplars">
        <h4>Exemplars (Ch. 24)</h4>
        <p className="v3-ch24-subintro">
          Dr. Price, Pitt's sinking fund and Child: compound interest as fetish. Marx's
          magnitudes are marked; the rest is illustrative.
        </p>
        <div className="v3-ch24-cards">
          {SEED_EXEMPLARS.map((ex) => (
            <div className="v3-ch24-card" key={ex.label}>
              <div className="v3-ch24-card-label">{ex.label}</div>
              <p className="v3-ch24-subintro">{ex.detail}</p>
              <div className="v3-ch24-meta">
                <span>Principal: {ex.principal}</span>
                <span>Rate: {bpToPercent(ex.rate_bp)}</span>
                <span>Periods: {ex.period_years}</span>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Calculator */}
      <section className="v3-ch24-section" aria-label="Compound interest calculator">
        <h4>Compute a schedule</h4>
        <p className="v3-ch24-subintro">
          FinalValue is computed by integer iteration on the server (no float64), rounded half up;
          a value beyond int64 is refused. new_value_created is always 0.
        </p>
        <div className="v3-ch24-form">
          <label>
            Principal (decimal pence, &gt; 0)
            <input
              type="number"
              min={1}
              value={principal}
              onChange={(e) => setPrincipal(Number(e.target.value))}
            />
          </label>
          <label>
            Rate (basis points, &gt; 0)
            <input
              type="number"
              min={1}
              value={rateBP}
              onChange={(e) => setRateBP(Number(e.target.value))}
            />
            <span className="v3-ch24-hint">
              100 bp = 1%. Dr. Price's 5% = 500 bp.
            </span>
          </label>
          <label>
            Periods (years, &gt; 0)
            <input
              type="number"
              min={1}
              value={periodYears}
              onChange={(e) => setPeriodYears(Number(e.target.value))}
            />
          </label>
          <label>
            Rate of profit that presupposes the interest (bp, optional)
            <input
              type="number"
              min={0}
              value={profitRateBP}
              onChange={(e) => setProfitRateBP(Number(e.target.value))}
            />
            <span className="v3-ch24-hint">
              0 = not checked. Price's 5% presupposes 15% (1500 bp); at or below 500 bp it is refused.
            </span>
          </label>
          <label>
            Working day (minutes, optional)
            <input
              type="number"
              min={0}
              value={workdayMinutes}
              onChange={(e) => setWorkdayMinutes(Number(e.target.value))}
            />
            <span className="v3-ch24-hint">
              0 = not checked. The last period&apos;s claim, in labour-minutes at the MELT, must not
              exceed the surplus-labour of all the working days.
            </span>
          </label>
          <label>
            Necessary labour per day (minutes)
            <input
              type="number"
              min={0}
              value={necessaryMinutes}
              onChange={(e) => setNecessaryMinutes(Number(e.target.value))}
            />
          </label>
          <label>
            Labourers simultaneously exploited
            <input
              type="number"
              min={1}
              value={labourers}
              onChange={(e) => setLabourers(Number(e.target.value))}
            />
          </label>
          <label>
            Working days in the period
            <input
              type="number"
              min={1}
              value={workingDays}
              onChange={(e) => setWorkingDays(Number(e.target.value))}
            />
          </label>
          <label>
            Fetish form
            <select value={fetishForm} onChange={(e) => setFetishForm(Number(e.target.value))}>
              {FETISH_FORMS.map((f) => (
                <option key={f.value} value={f.value}>
                  {f.label}
                </option>
              ))}
            </select>
          </label>
        </div>

        {previewFinal === null && principal > 0 && rateBP > 0 && periodYears > 0 && (
          <p className="v3-ch24-error">
            The series leaves int64: the server answers 422 (compound overflow). That is the
            point of Price&apos;s penny.
          </p>
        )}
        {previewFinal !== null && (
          <div className="v3-ch24-preview" aria-label="Preview">
            <div className="v3-ch24-preview-row">
              <span className="v3-ch24-preview-label">Principal</span>
              <span className="v3-ch24-preview-value">{principal}</span>
            </div>
            <div className="v3-ch24-preview-row">
              <span className="v3-ch24-preview-label">Rate</span>
              <span className="v3-ch24-preview-value">{bpToPercent(rateBP)}</span>
            </div>
            <div className="v3-ch24-preview-row">
              <span className="v3-ch24-preview-label">Periods</span>
              <span className="v3-ch24-preview-value">{periodYears}</span>
            </div>
            <div className="v3-ch24-preview-row">
              <span className="v3-ch24-preview-label">Final Value (preview)</span>
              <span className="v3-ch24-preview-value v3-ch24-preview-final">{previewFinal.toString()}</span>
            </div>
            <div className="v3-ch24-preview-row">
              <span className="v3-ch24-preview-label">New Value Created</span>
              <span className="v3-ch24-preview-value">0 (fetish form)</span>
            </div>
          </div>
        )}

        <button
          className="v3-ch24-btn"
          onClick={handleCreate}
          disabled={principal <= 0 || rateBP <= 0 || periodYears <= 0}
        >
          Compute &amp; save schedule
        </button>
        {createError && <p className="v3-ch24-error">{createError}</p>}
      </section>

      {/* Stored schedules */}
      <section className="v3-ch24-section" aria-label="Stored schedules">
        <h4>Stored compound-interest schedules</h4>
        {listError && <p className="v3-ch24-error">{listError}</p>}
        <div className="v3-ch24-cards">
          {items.length === 0 && (
            <p className="v3-ch24-subintro">No schedules stored yet.</p>
          )}
          {items.map((s) => (
            <div className="v3-ch24-card v3-ch24-card--stored" key={s.id}>
              <div className="v3-ch24-card-label">
                Principal {s.principal} @ {bpToPercent(s.rate_bp)} × {s.period_years} periods
              </div>
              <div className="v3-ch24-final">Final Value: {s.final_value}</div>
              <div className="v3-ch24-meta">
                <span className="v3-ch24-fetish-tag">{fetishLabel(s.fetish_form)}</span>
                <span>new_value_created: {s.new_value_created}</span>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
