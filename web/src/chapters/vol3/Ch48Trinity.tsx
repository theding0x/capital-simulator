import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type {
  RevenueFetishForm,
  RevenueSourceKind,
  TrinityFormulaResponse,
} from "../../types";
import "./Ch48Trinity.css";

const SOURCE_LABELS: Record<RevenueSourceKind, string> = {
  1: "Capital — interest + profit of enterprise",
  2: "Land — ground-rent",
  3: "Labour — wages",
};

export function Ch48Trinity() {
  const [fetishForms, setFetishForms] = useState<RevenueFetishForm[]>([]);
  const [listError, setListError] = useState<string | null>(null);

  // Trinity-formula builder fields (defaults = Ch. 48 seed fixture).
  const [surplusValue, setSurplusValue] = useState(20); // s, which profit after rent and rent divide
  const [capApparent, setCapApparent] = useState(17); // profit after rent: profit of enterprise 12 + interest 5
  const [capActual, setCapActual] = useState(17);
  const [landApparent, setLandApparent] = useState(3);
  const [landActual, setLandActual] = useState(3);
  const [labApparent, setLabApparent] = useState(80); // wages = variable capital
  const [formError, setFormError] = useState<string | null>(null);
  const [result, setResult] = useState<TrinityFormulaResponse | null>(null);

  const sumApparent = capApparent + landApparent + labApparent;
  const sumSurplus = capActual + landActual; // profit after rent + rent; must be s
  const newValue = surplusValue + labApparent; // v + s — all the living labour added

  async function refreshLists() {
    try {
      const fs = await financeApi.listRevenueFetishForms();
      setFetishForms(fs);
    } catch (e) {
      setListError(String(e));
    }
  }

  useEffect(() => {
    refreshLists().catch(() => {});
  }, []);

  async function handleCreate() {
    setFormError(null);
    setResult(null);
    try {
      const r = await financeApi.createTrinityFormula({
        total_surplus_value_bp: surplusValue,
        capital_stream: {
          apparent_revenue_bp: capApparent,
          actual_source_bp: capActual,
          is_fetishised: true,
        },
        land_stream: {
          apparent_revenue_bp: landApparent,
          actual_source_bp: landActual,
          is_fetishised: true,
        },
        labour_stream: {
          apparent_revenue_bp: labApparent,
          actual_source_bp: 0,
          is_fetishised: true,
        },
      });
      setResult(r);
      await refreshLists();
    } catch (e) {
      setFormError(String(e));
    }
  }

  return (
    <div className="v3-ch48">
      <section className="v3-ch48-intro">
        <p>
          Chapter&nbsp;48 opens Part&nbsp;VII with the <strong>Trinity Formula</strong> — the
          ideological synthesis in which all bourgeois economics culminates:{" "}
          <em>Capital&nbsp;→&nbsp;interest, Land&nbsp;→&nbsp;ground-rent, Labour&nbsp;→&nbsp;wages</em>.
          The formula presents three independent, co-ordinate sources of revenue, each appearing to
          yield its income by its own nature.
        </p>
        <p>
          Marx shows each pairing is a fetish — a &ldquo;prima facie impossible combination.&rdquo;
          Land has no value yet is paired with rent; capital-interest makes value appear to beget
          value (£100 becomes £110); labour-wages is irrational, since labour is the very substance
          of value, not a commodity priced against itself.
        </p>
        <p>
          The real relation: capital pumps surplus-labour from wage-workers. The whole of
          surplus-value (profit&nbsp;+&nbsp;interest&nbsp;+&nbsp;rent) derives from this single
          source and is merely <strong>partitioned</strong> among the three claimants. Landed
          property and wage-labour generate no value of their own — they only claim shares of
          surplus-value already produced. Wages alone are different in kind: they recover the{" "}
          <strong>variable capital</strong> (v), not surplus-value.
        </p>
        <p className="v3-ch48-note">
          Magnitudes in basis points (bp). The seed fixture: surplus-value&nbsp;s&nbsp;=&nbsp;20,
          of which ground-rent&nbsp;3 goes to the landlord and profit&nbsp;17 (profit of
          enterprise&nbsp;12 + interest&nbsp;5) to capital; wages&nbsp;80 = variable
          capital&nbsp;v. Marx takes capital&apos;s revenue after rent: &ldquo;the deduction of
          rent is assumed.&rdquo; The three revenues are together the newly-created value,
          17&nbsp;+&nbsp;3&nbsp;+&nbsp;80 =&nbsp;100 =&nbsp;v&nbsp;+&nbsp;s. The fetish is not in
          the sum. It is that three parts of one value appear to come from three independent
          sources.
        </p>
      </section>

      <section className="v3-ch48-section" aria-label="Trinity formula builder">
        <h4>1. Bind a trinity formula</h4>
        <p className="v3-ch48-subintro">
          Each stream carries an <em>apparent</em> revenue (the yield its source seems to have)
          and an <em>actual</em> source (the portion of surplus-value it really is). The labour
          stream&apos;s actual source is fixed at&nbsp;0 — wages are variable capital, not
          surplus-value. The server accepts the formula only if profit after rent and rent add up
          to the surplus-value; capital&nbsp;20 beside rent&nbsp;3 out of&nbsp;20 would count the
          rent twice.
        </p>
        <div className="v3-ch48-form">
          <label>
            Surplus-value s (bp)
            <input
              type="number"
              min={0}
              value={surplusValue}
              onChange={(e) => setSurplusValue(Math.max(0, Number(e.target.value)))}
            />
          </label>
          <label>
            Capital — apparent, profit after rent (bp)
            <input
              type="number"
              min={0}
              value={capApparent}
              onChange={(e) => setCapApparent(Math.max(0, Number(e.target.value)))}
            />
          </label>
          <label>
            Capital — actual s (bp)
            <input
              type="number"
              min={0}
              value={capActual}
              onChange={(e) => setCapActual(Math.max(0, Number(e.target.value)))}
            />
          </label>
          <label>
            Land — apparent (bp)
            <input
              type="number"
              min={0}
              value={landApparent}
              onChange={(e) => setLandApparent(Math.max(0, Number(e.target.value)))}
            />
          </label>
          <label>
            Land — actual s (bp)
            <input
              type="number"
              min={0}
              value={landActual}
              onChange={(e) => setLandActual(Math.max(0, Number(e.target.value)))}
            />
          </label>
          <label>
            Labour — wages / apparent (bp)
            <input
              type="number"
              min={0}
              value={labApparent}
              onChange={(e) => setLabApparent(Math.max(0, Number(e.target.value)))}
            />
            <span className="v3-ch48-hint">actual surplus-value contributed = 0 (wages are v)</span>
          </label>
        </div>
        <p className="v3-ch48-totals">
          profit after rent&nbsp;+&nbsp;rent&nbsp;= <strong>{sumSurplus}</strong>&nbsp;bp (must
          be s&nbsp;= {surplusValue})&nbsp;·&nbsp; apparent revenue&nbsp;={" "}
          <strong>{sumApparent}</strong>&nbsp;bp (must be v&nbsp;+&nbsp;s&nbsp;= {newValue})
        </p>
        <button className="v3-ch48-btn" onClick={handleCreate}>
          Bind trinity formula
        </button>
        {formError && <p className="v3-ch48-error">{formError}</p>}
        {result && (
          <>
            <div className="v3-ch48-preview">
              <strong>
                Bound — apparent revenue {result.formula.total_apparent_revenue_bp}&nbsp;bp,
                surplus-value {result.formula.total_surplus_value_bp}&nbsp;bp
              </strong>
              <span className="v3-ch48-hint">Formula ID: {result.formula.id}</span>
            </div>
            <div className="v3-ch48-table-wrap">
              <table className="v3-ch48-table">
                <thead>
                  <tr>
                    <th>Source</th>
                    <th>Apparent revenue (bp)</th>
                    <th>Actual surplus-value (bp)</th>
                    <th>Fetishised</th>
                  </tr>
                </thead>
                <tbody>
                  {result.streams.map((s) => (
                    <tr key={s.id}>
                      <td>{SOURCE_LABELS[s.source]}</td>
                      <td>{s.apparent_revenue_bp}</td>
                      <td>{s.actual_source_bp}</td>
                      <td>{s.is_fetishised ? "yes" : "no"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}
      </section>

      <section className="v3-ch48-section" aria-label="Revenue fetish forms">
        <h4>2. Revenue fetish forms</h4>
        <p className="v3-ch48-subintro">
          Each surface formula is contrasted with the real relation it conceals, and with the kind
          of mystification at work. The seed records all three branches of the trinity.
        </p>
        {listError && <p className="v3-ch48-error">{listError}</p>}
        {fetishForms.length > 0 && (
          <div className="v3-ch48-table-wrap">
            <table className="v3-ch48-table">
              <thead>
                <tr>
                  <th>Source</th>
                  <th>Surface formula</th>
                  <th>Real relation</th>
                  <th>Mystification</th>
                </tr>
              </thead>
              <tbody>
                {fetishForms.map((f) => (
                  <tr key={f.id}>
                    <td>{SOURCE_LABELS[f.source]}</td>
                    <td>{f.surface_formula}</td>
                    <td>{f.real_relation}</td>
                    <td>{f.mystification_kind}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
