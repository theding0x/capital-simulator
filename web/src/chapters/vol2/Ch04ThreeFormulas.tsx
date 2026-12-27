import { useEffect, useState } from "react";
import { industrialCapitalApi } from "../../api";
import type { CapitalStage, IndustrialCapital, SupplyDemandImbalance } from "../../types";
import "./Ch04ThreeFormulas.css";

// The list omits each capital's parts and latest distribution, so each is read.
async function fetchCapitals(): Promise<IndustrialCapital[]> {
  const list = await industrialCapitalApi.list();
  return Promise.all(list.map((c) => industrialCapitalApi.get(c.id)));
}

function pence(n: number): string {
  return `£${(n / 100).toFixed(2)}`;
}

function StageBar({ ic }: { ic: IndustrialCapital }) {
  const dist = ic.latest_distribution;
  if (!dist) return <div className="ch04-stage-bar ch04-stage-bar--empty">No distribution yet</div>;
  const total = dist.money_pence + dist.production_pence + dist.commodity_pence;
  if (total === 0) return null;
  const pct = (v: number) => `${((v / total) * 100).toFixed(1)}%`;
  return (
    <div className="ch04-stage-bar" title="M / P / C distribution">
      <div className="ch04-stage-bar__segment ch04-stage-bar__segment--money" style={{ width: pct(dist.money_pence) }}>
        <span>M</span>
      </div>
      <div className="ch04-stage-bar__segment ch04-stage-bar__segment--prod" style={{ width: pct(dist.production_pence) }}>
        <span>P</span>
      </div>
      <div className="ch04-stage-bar__segment ch04-stage-bar__segment--commodity" style={{ width: pct(dist.commodity_pence) }}>
        <span>C′</span>
      </div>
    </div>
  );
}

const NEXT_STAGE: Record<CapitalStage, CapitalStage> = {
  money: "production",
  production: "commodity",
  commodity: "money",
};

const STAGE_LABEL: Record<CapitalStage, string> = { money: "M", production: "P", commodity: "C′" };

// The seeded circuit record covers one weekly turnover of the Spinning Mill.
const SUPPLY_DEMAND_PERIOD = "1871-01-07";

function CapitalParts({ capital, onMoved }: { capital: IndustrialCapital; onMoved: () => Promise<void> }) {
  const [sd, setSd] = useState<SupplyDemandImbalance | null>(null);
  const [pounds, setPounds] = useState("");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    // Only a capital with a productive circuit can have such a record; a 404
    // is not an error here.
    if (!capital.productive_circuit_id) return;
    industrialCapitalApi
      .getSupplyDemand(capital.id, SUPPLY_DEMAND_PERIOD)
      .then(setSd)
      .catch(() => setSd(null));
  }, [capital.id, capital.productive_circuit_id]);

  async function move(partId: string, stage: CapitalStage) {
    setError(null);
    const pence = pounds ? Math.round(Number(pounds) * 100) : undefined;
    // The server reads 0 as "the whole part", so never send it.
    if (pence !== undefined && !(pence > 0)) {
      setError("Enter an amount of at least £0.01, or leave it empty to move the whole part.");
      return;
    }
    try {
      await industrialCapitalApi.movePart(capital.id, partId, {
        stage: NEXT_STAGE[stage],
        pence,
      });
      await onMoved();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  }

  return (
    <div className="ch04-parts">
      {capital.parts && (
        <>
          <label>
            £ to move (blank = whole part)
            <input type="number" min="0" step="0.01" value={pounds} onChange={(e) => setPounds(e.target.value)} />
          </label>
          <ul>
            {capital.parts.map((p) => (
              <li key={p.id}>
                <span>
                  {STAGE_LABEL[p.stage]} {pence(p.pence)}
                </span>
                <button type="button" onClick={() => move(p.id, p.stage)}>
                  → {STAGE_LABEL[NEXT_STAGE[p.stage]]}
                </button>
              </li>
            ))}
          </ul>
        </>
      )}
      {sd && (
        <p>
          {sd.period}: demand {pence(sd.demand_pence)}, supply {pence(sd.supply_pence)}, excess{" "}
          {pence(sd.excess_pence)} = the productive circuit's surplus-value × {sd.turnovers}
        </p>
      )}
      {error && <p className="ch04-error">{error}</p>}
    </div>
  );
}

export function Ch04ThreeFormulas() {
  const [capitals, setCapitals] = useState<IndustrialCapital[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const refresh = () =>
    fetchCapitals()
      .then(setCapitals)
      .catch((e) => setError(String(e)))
      .finally(() => setLoading(false));

  useEffect(() => {
    refresh();
  }, []);

  if (loading) return <div className="ch04-panel ch04-loading">Loading industrial capitals…</div>;
  if (error) return <div className="ch04-panel ch04-error">Error: {error}</div>;

  return (
    <div className="ch04-panel">
      <div className="ch04-header">
        <h2>Ch. 4 — The Three Formulas of the Circuit</h2>
        <p className="ch04-subtitle">
          Every industrial capital occupies M, P, and C simultaneously —{" "}
          <em>Nebeneinander</em> (co-existence).
        </p>
      </div>

      <div className="ch04-formulas">
        <div className="ch04-formula">
          <span className="ch04-formula__label">I</span>
          <code>M—C(Lp+Mp)…P…C′—M′</code>
        </div>
        <div className="ch04-formula">
          <span className="ch04-formula__label">II</span>
          <code>P…C′—M′—C(Lp+Mp)…P</code>
        </div>
        <div className="ch04-formula">
          <span className="ch04-formula__label">III</span>
          <code>C′—M′—C(Lp+Mp)…P…C′</code>
        </div>
      </div>

      <p className="v2-ch04-nebeneinander">
        Marx insists the three formulas are not stages a capital passes
        through one after another — they are simultaneous moments of a
        single capital in motion. <em>Nebeneinander</em>, not Nacheinander.
      </p>

      {capitals.length === 0 ? (
        <p className="ch04-empty">No industrial capitals recorded yet.</p>
      ) : (
        <div className="ch04-list">
          {capitals.map((ic) => (
            <div key={ic.id} className={`ch04-card ch04-card--${ic.status}`}>
              <div className="ch04-card__header">
                <span className="ch04-card__agent">{ic.agent_id || ic.id.slice(0, 8)}</span>
                <span className={`ch04-card__status ch04-card__status--${ic.status}`}>
                  {ic.status}
                </span>
                <span className="ch04-card__mode">{ic.economy_mode}</span>
              </div>

              <div className="ch04-card__total">Total: {pence(ic.total_pence)}</div>

              <StageBar ic={ic} />

              {ic.latest_distribution && (
                <div className="ch04-card__dist">
                  <span>M: {pence(ic.latest_distribution.money_pence)}</span>
                  <span>P: {pence(ic.latest_distribution.production_pence)}</span>
                  <span>C′: {pence(ic.latest_distribution.commodity_pence)}</span>
                </div>
              )}

              <CapitalParts capital={ic} onMoved={refresh} />

              {ic.open_blocks.length > 0 && (
                <div className="ch04-card__blocks">
                  {ic.open_blocks.map((b) => (
                    <span key={b.id} className="ch04-block-badge">
                      ⚠ {b.stage}: {b.reason.replace(/_/g, " ")}
                    </span>
                  ))}
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
