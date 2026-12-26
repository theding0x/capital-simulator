import { useEffect, useState } from "react";
import type { EconomistAttribution, KnownEconomistError } from "../../types";
import { api } from "../../api";
import "./Ch10TheoriesPhysiocratsSmith.css";

// Vol. II Ch. 10 — Theories of Fixed and Circulating Capital:
// The Physiocrats and Adam Smith.

const ANTICIPATES_LABEL: Record<string, string> = {
  fixed_capital_item: "Fixed Capital",
  circulating: "Circulating Capital",
};

const ERROR_DESC: Partial<
  Record<KnownEconomistError, { label: string; desc: string; refutation: string }>
> = {
  error_smith_conflation: {
    label: "Fixed/Circulating ≠ Constant/Variable",
    desc: "Smith conflates the fixed/circulating distinction (which belongs to productive capital) with the constant/variable distinction (which turns on value-expansion). A fixed machine is constant capital, but not all constant capital is fixed.",
    refutation:
      "Refuted by Ch. 8 KindForRole invariant: kind is determined by role in the labour-process, independent of how value is transferred.",
  },
  error_smith_circulation_capital_conflation: {
    label: "Money + Commodity Capital ≠ 'Circulating Capital'",
    desc: "Smith groups money-capital and commodity-capital under 'circulating capital' because they circulate. But these are circuit-forms of capital (M and C′), not sub-divisions of productive capital's fixed/circulating pair.",
    refutation:
      "Refuted by Ch. 2–4: the circuit-form distinction (M, P, C′) is prior to and independent of the productive-capital distinction.",
  },
};

// Verbatim chapter-text quotes (Marx, Vol. II, Ch. 10).
const QUOTES: { text: string; citation: string }[] = [
  {
    text: "In Quesnay the distinction between fixed and circulating capital presents itself as avances primitives and avances annuelles. He correctly represents this distinction as one existing within productive capital, capital directly engaged in the process of production.",
    citation: "Marx, Capital Vol. II, Ch. 10",
  },
  {
    text: "The only progress made by Adam Smith is the generalisation of the categories.",
    citation: "Marx, Capital Vol. II, Ch. 10",
  },
  {
    text: "Smith lumps together the distinction — valid and making sense only with regard to productive capital (capital in its productive form) — between the fixed and circulating components of the same, with the distinction between productive capital and those forms which pertain to capital in its process of circulation, viz., commodity-capital and money-capital.",
    citation: "Marx, Capital Vol. II, Ch. 10",
  },
];

function AnticipationsView({
  attributions,
}: {
  attributions: EconomistAttribution[];
}) {
  const quesnay = attributions.filter((a) => a.theorist === "Quesnay");
  return (
    <section>
      <p className="ch10-col-header">Quesnay — Tableau Économique (1758)</p>
      <div className="ch10-concept-list">
        {quesnay.map((a) => (
          <div key={a.id} className="ch10-concept-row">
            <span className="ch10-concept-term">{a.concept}</span>
            <span className="ch10-arrow">→</span>
            <span className="ch10-concept-target">
              {ANTICIPATES_LABEL[a.anticipates] ?? a.anticipates}
            </span>
          </div>
        ))}
      </div>
    </section>
  );
}

function SmithErrorsView({
  attributions,
}: {
  attributions: EconomistAttribution[];
}) {
  const smith = attributions.find((a) => a.theorist === "Smith");
  if (!smith || smith.errors.length === 0) return null;
  return (
    <section className="ch10-errors-section">
      <h3>Where Smith Goes Wrong</h3>
      <div className="ch10-error-list">
        {smith.errors.map((e) => {
          const meta = ERROR_DESC[e];
          if (!meta) return null;
          return (
            <div key={e} className="ch10-error-item">
              <code className="ch10-error-code">{e}</code>
              <p className="ch10-error-desc">
                <strong>{meta.label}.</strong> {meta.desc}
              </p>
              <p className="ch10-error-refutation">{meta.refutation}</p>
            </div>
          );
        })}
      </div>
    </section>
  );
}

export function Ch10TheoriesPhysiocratsSmith() {
  const [attributions, setAttributions] = useState<EconomistAttribution[]>([]);
  const [loading, setLoading] = useState(true);
  const [fetchError, setFetchError] = useState<string | null>(null);

  useEffect(() => {
    api
      .listEconomistAttributions()
      .then(setAttributions)
      .catch((e: unknown) =>
        setFetchError(
          e instanceof Error ? e.message : "Failed to load attributions"
        )
      )
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p className="ch10-loading">Loading…</p>;
  if (fetchError) return <p className="ch10-error">Error: {fetchError}</p>;

  return (
    <div className="ch10-panel">
      <div className="ch10-anticipations">
        <AnticipationsView attributions={attributions} />
        <section>
          <p className="ch10-col-header">Marx — Ch. 8 Distinction</p>
          <div className="ch10-concept-list">
            <div className="ch10-concept-row">
              <span className="ch10-concept-term">avances primitives</span>
              <span className="ch10-arrow">≈</span>
              <span className="ch10-concept-target">
                Fixed Capital (instrument of labour)
              </span>
            </div>
            <div className="ch10-concept-row">
              <span className="ch10-concept-term">avances annuelles</span>
              <span className="ch10-arrow">≈</span>
              <span className="ch10-concept-target">
                Circulating Capital (raw + auxiliary + labour-power)
              </span>
            </div>
          </div>
        </section>
      </div>

      <SmithErrorsView attributions={attributions} />

      <section className="ch10-quotes">
        <h3>From the Chapter</h3>
        {QUOTES.map((q, i) => (
          <blockquote key={i} className="ch10-quote">
            <p>"{q.text}"</p>
            <cite>— {q.citation}</cite>
          </blockquote>
        ))}
      </section>
    </div>
  );
}
