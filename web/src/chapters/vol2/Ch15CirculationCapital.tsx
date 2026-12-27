import { useEffect, useState } from "react";
import { circulationCapitalApi } from "../../api";
import type { CirculationCapital, CirculationChange } from "../../types";

// Vol. II Ch. 15 §§I-IV — the additional capital that keeps production going
// while commodity-capital circulates, and the capital periodically set free.

const WEEK = 7 * 24 * 60;

// Ch. 15 money is pence at 100 to the pound.
const pounds = (p: number) => `£${(p / 100).toLocaleString("en-GB", { maximumFractionDigits: 2 })}`;
const weeks = (m: number) => `${Math.round((m / WEEK) * 100) / 100}`;

function Detail({ capital }: { capital: CirculationCapital }) {
  const [newWeeks, setNewWeeks] = useState("");
  const [change, setChange] = useState<CirculationChange | null>(null);
  const [error, setError] = useState<string | null>(null);
  const s = capital.schedule;

  async function compare(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      setChange(await circulationCapitalApi.change(capital.id, Math.round(Number(newWeeks) * WEEK)));
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }

  return (
    <div>
      <h4>{capital.label}</h4>
      <p>
        Without additional capital the {pounds(s.capital_one_pence)} must be spread at{" "}
        {pounds(s.reduced_weekly_outlay_pence)} a week. Set free each working period:{" "}
        {pounds(s.released_pence)}
        {s.released_money_minimum_pence > 0 &&
          ` (at least ${pounds(s.released_money_minimum_pence)} of it in money, for wages)`}
        . Year's product {pounds(s.annual_product_pence)}; turned over {pounds(s.annual_turned_over_pence)}.
      </p>
      <form onSubmit={compare}>
        <label>
          New time of circulation (weeks){" "}
          <input type="number" min="0" step="0.5" required value={newWeeks} onChange={(e) => setNewWeeks(e.target.value)} />
        </label>{" "}
        <button type="submit">Compare</button>
      </form>
      {change && (
        <p>
          Capital advanced {pounds(change.old_total_pence)} → {pounds(change.new_total_pence)}:{" "}
          {change.set_free_pence > 0
            ? `${pounds(change.set_free_pence)} set free`
            : `${pounds(change.tied_up_pence)} more tied up`}
        </p>
      )}
      {error && <p className="ch15-error">{error}</p>}
      <div className="ch15-circ-scroll">
        <table className="ch15-circ-table">
          <thead>
            <tr>
              <th>Working period</th>
              <th>Weeks</th>
              <th>Returns, end of week</th>
              <th>Set free at close</th>
            </tr>
          </thead>
          <tbody>
            {s.rows.map((r) => (
              <tr key={r.number}>
                <td>{r.number}</td>
                <td>
                  {weeks(r.start_minute)}–{weeks(r.end_minute)}
                </td>
                <td>{weeks(r.return_minute)}</td>
                <td>{r.released_pence > 0 ? pounds(r.released_pence) : "—"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

export function Ch15CirculationCapital() {
  const [items, setItems] = useState<CirculationCapital[]>([]);
  const [selected, setSelected] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    circulationCapitalApi
      .list()
      .then((r) => setItems(r.items))
      .catch((e) => setError(String(e)));
  }, []);

  const current = items.find((c) => c.id === selected) ?? items[0];

  return (
    <section>
      <h3>§§I–IV: The Time of Circulation and the Capital Advanced</h3>
      {error && <p className="ch15-error">{error}</p>}
      {items.length === 0 && !error && <p className="ch15-empty">No schedules recorded.</p>}
      {items.length > 0 && (
        <div className="ch15-circ-scroll">
          <table className="ch15-circ-table">
            <thead>
              <tr>
                <th>Case</th>
                <th>Working + circulation (weeks)</th>
                <th>Capital I</th>
                <th>Additional</th>
                <th>Total</th>
                <th>Set free</th>
                <th>Turnovers a year</th>
              </tr>
            </thead>
            <tbody>
              {items.map((c) => (
                <tr key={c.id}>
                  <td>
                    <button type="button" onClick={() => setSelected(c.id)} aria-pressed={current?.id === c.id}>
                      {c.label || c.id.slice(0, 8)}
                    </button>
                  </td>
                  <td>
                    {weeks(c.working_period_minutes)} + {weeks(c.circulation_period_minutes)}
                  </td>
                  <td>{pounds(c.schedule.capital_one_pence)}</td>
                  <td>{pounds(c.schedule.additional_pence)}</td>
                  <td>{pounds(c.schedule.total_pence)}</td>
                  <td>{pounds(c.schedule.released_pence)}</td>
                  <td>{(c.schedule.turnover_number_basis_points / 10000).toFixed(2)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {current && <Detail key={current.id} capital={current} />}
    </section>
  );
}
