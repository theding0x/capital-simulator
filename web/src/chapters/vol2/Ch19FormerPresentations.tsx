import { useEffect, useState } from "react";
import type {
  EconomistAttribution,
  KnownEconomistError,
  RealisationPuzzle,
} from "../../types";
import { api, surplusCirculationApi } from "../../api";
import { TwoDeptFlowDiagram } from "./Ch18RoleOfMoneyCapital";
import "./Ch19FormerPresentations.css";

// Vol. II Ch. 19 — Former Presentations of the Subject.
//
// Marx surveys how Quesnay, Smith, and Ricardo each attempted to analyse the
// circulation of the total annual product and failed — each at a different level
// of abstraction.
//
//   Quesnay (1758) — Tableau Économique: grasped that reproduction is a social
//     circuit, not an individual transaction. Mapped flows between classes.
//     Errors: limits production to agriculture; lacks a value-theory foundation.
//
//   Smith (1776) — revenue dogma: resolves the entire annual product into wages,
//     profit, and rent, omitting constant-capital replacement entirely. Three
//     consequences: no c term → no balancing equation; no replacement fund for
//     means of production; infinite regress when he tries to fix it.
//
//   Ricardo (1817): reproduces Smith's theory "almost verbatim" and fully
//     accepts the resolution of price into wages and surplus-value. It is
//     Ramsay, against Ricardo, who names the forgotten replacement of fixed
//     capital. Ricardo cannot derive I(v+s) = II(c).
//
// This chapter introduces no new simulation logic. It documents the intellectual
// genealogy that makes Chs. 20–21 (the two-department reproduction schemes)
// intelligible.

// ── error metadata ────────────────────────────────────────────────────────────

const ERROR_DESC: Partial<
  Record<KnownEconomistError, { label: string; desc: string; refutation: string }>
> = {
  // Ch. 10–11 errors (displayed in Ch. 10 and Ch. 11 panels; repeated here for
  // completeness when the full attribution list is shown)
  error_smith_conflation: {
    label: "Fixed/Circulating ≠ Constant/Variable",
    desc: "Smith conflates fixed/circulating (productive-capital form) with constant/variable (value-expansion role).",
    refutation: "Refuted by Ch. 8 KindForRole invariant.",
  },
  error_smith_circulation_capital_conflation: {
    label: "Money + Commodity Capital ≠ 'Circulating Capital'",
    desc: "Smith groups circuit-forms M and C′ under 'circulating capital', collapsing the circuit-form distinction.",
    refutation: "Refuted by Ch. 2–4: circuit-form distinction is prior and independent.",
  },
  error_smith_revenue_in_capital: {
    label: "Capital Brought Back as Revenue",
    desc: "Having resolved the whole price into wages, profit and rent, Smith distinguishes gross from net revenue and so lets capital back in under the name of revenue. Marx: the thing eliminated “is brought back through a side door — the ambiguity of the word ‘revenue.’” But if capital is to come in as revenue, it must first have been expended.",
    refutation:
      "Refuted by keeping the value that replaces capital apart from the value that forms revenue (Chs. 20–21).",
  },
  error_ricardo_durability_collapse: {
    label: "Fixed/Circulating = Durability",
    desc: "Ricardo reduces the distinction to physical durability, not role in the labour-process.",
    refutation: "Refuted by Ch. 8: kind is determined by role, not material durability.",
  },
  error_ricardo_conflation: {
    label: "Fixed/Circulating ≠ Constant/Variable (Ricardo)",
    desc: "Ricardo repeats Smith's fixed/circulating ↔ constant/variable conflation.",
    refutation: "Refuted by Ch. 8 KindForRole invariant.",
  },
  error_ricardo_fixed_capital_price_explanation: {
    label: "Fixed-Capital Intensity → Price Effect (mis-located cause)",
    desc: "Ricardo locates the price effect in the fixed/circulating ratio, not the constant/variable ratio.",
    refutation: "Full resolution deferred to Vol. III (prices of production).",
  },
  error_ricardo_material_capital_omitted: {
    label: "Raw and Auxiliary Materials Vanish",
    desc: "Capital laid out in raw and auxiliary materials does not appear on either side of Ricardo's division.",
    refutation: "Refuted by Ch. 8 KindForRole invariant.",
  },
  // Ch. 19 errors
  error_quesnay_productive_sterile_division: {
    label: "Only Agriculture is Productive",
    desc: "Quesnay divides labour into a 'productive class' (agriculture) and a 'sterile class' (manufacture). Correct in locating surplus in production; wrong to limit it to agriculture.",
    refutation:
      "Refuted by Vol. I Ch. 7: manufacture creates value and surplus-value through the labour-process regardless of sector.",
  },
  error_smith_revenue_dogma: {
    label: "Revenue Dogma: Annual Product = v + p + r",
    desc: "Smith resolves the entire value of the annual product into wages, profit, and rent. There is no constant-capital term. The equation I(v+s) = II(c) is inexpressible — one side of the balance has no referent.",
    refutation:
      "Refuted by the two-department scheme (Chs. 20–21): Department I must reproduce constant capital, not resolve it into revenue.",
  },
  error_smith_value_product_confusion: {
    label: "Value of the Product Equated to Newly Created Value",
    desc: "Smith equates the value of the annual product with the newly produced annual value. The latter is only the product of the past year's labour; the former also contains means of production produced in earlier years, whose value merely re-appears.",
    refutation:
      "Refuted by the twofold nature of labour (Vol. I Ch. 1): labour creates new value by expending labour-power, while concrete labour transfers the value of the means of production (Vol. II Ch. 19 §II).",
  },
  error_smith_missing_constant_replacement: {
    label: "No Replacement Fund for Means of Production",
    desc: "If the entire product = wages + profit + rent, there is no fund for replacing the means of production consumed during the year. The economy cannot physically reproduce its productive apparatus.",
    refutation:
      "Department I of the reproduction scheme (Chs. 20–21) is precisely the department that produces means of production consumed as constant capital across both departments.",
  },
  error_smith_labour_regress: {
    label: "Infinite Regress of Constant Capital into Revenue",
    desc: "Smith tries to reduce every input to wages, profit, and rent paid to produce it — those inputs in turn to earlier wages, profit, and rent, and so on. The regress never terminates.",
    refutation:
      "Refuted by Marx's synchronic value analysis: constant capital is a present, ongoing component of every act of production, not a historical residue.",
  },
  error_ricardo_incomplete_reproduction: {
    label: "Inherits Smith's Revenue Dogma",
    desc: "Ricardo reproduces Smith's theory almost verbatim and fully accepts the resolution of commodity price into wages and surplus-value. He differs only in dropping ground-rent as an essential part of surplus-value and in taking the magnitude of value as the starting point that is split into revenues. Ramsay objects against him that he divides the whole produce between wages and profits, forgetting the part needed to replace fixed capital. With no c term he cannot derive I(v+s) = II(c).",
    refutation:
      "Completed by Marx in Chs. 20–21: the two-department scheme shows how constant-capital replacement at the social level operates through inter-department exchange.",
  },
};

// ── genealogy data ────────────────────────────────────────────────────────────

interface GenealogyNode {
  theorist: string;
  year: number;
  work: string;
  anticipates: string;
  errorCount: number;
}

const GENEALOGY: GenealogyNode[] = [
  {
    theorist: "Quesnay",
    year: 1758,
    work: "Tableau Économique",
    anticipates: "Reproduction is a social circuit",
    errorCount: 1,
  },
  {
    theorist: "Smith",
    year: 1776,
    work: "Wealth of Nations",
    anticipates: "Fixed/circulating distinction (imperfectly)",
    errorCount: 7,
  },
  {
    theorist: "Ricardo",
    year: 1817,
    work: "Principles of Political Economy",
    anticipates: "Value magnitude as the prius of its revenue parts",
    errorCount: 5,
  },
  {
    theorist: "Marx",
    year: 1885,
    work: "Capital Vol. II (Ch. 20–21)",
    anticipates: "Two-department scheme: I(v+s) = II(c)",
    errorCount: 0,
  },
];

// ── components ────────────────────────────────────────────────────────────────

function GenealogyDiagram() {
  return (
    <section className="ch19-genealogy">
      <h3>Theoretical Genealogy</h3>
      <div className="ch19-genealogy-row">
        {GENEALOGY.map((node, i) => (
          <div key={node.theorist} className="ch19-genealogy-step">
            <div
              className={`ch19-genealogy-node${node.theorist === "Marx" ? " ch19-genealogy-node--marx" : ""}`}
            >
              <span className="ch19-genealogy-theorist">{node.theorist}</span>
              <span className="ch19-genealogy-year">{node.year}</span>
              <span className="ch19-genealogy-work">{node.work}</span>
              <span className="ch19-genealogy-anticipates">
                ↗ {node.anticipates}
              </span>
              {node.errorCount > 0 && (
                <span className="ch19-genealogy-errors">
                  {node.errorCount} theoretical error
                  {node.errorCount !== 1 ? "s" : ""}
                </span>
              )}
            </div>
            {i < GENEALOGY.length - 1 && (
              <span className="ch19-genealogy-arrow">→</span>
            )}
          </div>
        ))}
      </div>
    </section>
  );
}

function SmithRevenueDogmaView({
  attributions,
}: {
  attributions: EconomistAttribution[];
}) {
  const smith = attributions.find((a) => a.theorist === "Smith");
  const ch19ErrorCodes: KnownEconomistError[] = [
    "error_smith_revenue_in_capital",
    "error_smith_revenue_dogma",
    "error_smith_value_product_confusion",
    "error_smith_missing_constant_replacement",
    "error_smith_labour_regress",
  ];
  const errors = smith
    ? smith.errors.filter((e) => ch19ErrorCodes.includes(e))
    : ch19ErrorCodes;

  return (
    <section className="ch19-smith-dogma">
      <h3>Smith's Revenue Dogma</h3>
      <div className="ch19-dogma-equation">
        <div className="ch19-equation-row">
          <span className="ch19-eq-label">Smith:</span>
          <span className="ch19-eq-formula">
            Annual Product = <em>v</em> + <em>p</em> + <em>r</em>
          </span>
          <span className="ch19-eq-verdict ch19-eq-verdict--wrong">✗</span>
        </div>
        <div className="ch19-equation-row">
          <span className="ch19-eq-label">Marx:</span>
          <span className="ch19-eq-formula">
            Annual Product = <em>c</em> + <em>v</em> + <em>s</em>
          </span>
          <span className="ch19-eq-verdict ch19-eq-verdict--right">✓</span>
        </div>
        <p className="ch19-dogma-note">
          Smith's formula has no <em>c</em> term. Without constant capital there
          is no replacement fund for means of production, and the two-department
          balance I(<em>v</em>+<em>s</em>) = II(<em>c</em>) is inexpressible.
        </p>
      </div>
      <div className="ch19-error-list">
        {errors.map((e) => {
          const meta = ERROR_DESC[e];
          if (!meta) return null;
          return (
            <div key={e} className="ch19-error-item">
              <code className="ch19-error-code">{e}</code>
              <p className="ch19-error-desc">
                <strong>{meta.label}.</strong> {meta.desc}
              </p>
              <p className="ch19-error-refutation">{meta.refutation}</p>
            </div>
          );
        })}
      </div>
    </section>
  );
}

function HistoricalErrorsView({
  attributions,
}: {
  attributions: EconomistAttribution[];
}) {
  const ch19AttrIds = ["5eed000000000000001901", "5eed000000000000001902"];
  const ch19Attrs = attributions.filter((a) => ch19AttrIds.includes(a.id));

  return (
    <section className="ch19-historical-errors">
      <h3>Quesnay and Ricardo: Reproduction Errors</h3>
      {ch19Attrs.map((attr) => (
        <div key={attr.id} className="ch19-attr-block">
          <h4>
            {attr.theorist} ({attr.edition_year}) — {attr.concept}
          </h4>
          <p className="ch19-attr-anticipates">
            Anticipates: <code>{attr.anticipates}</code>
          </p>
          <div className="ch19-error-list">
            {attr.errors.map((e) => {
              const meta = ERROR_DESC[e];
              if (!meta) return <code key={e}>{e}</code>;
              return (
                <div key={e} className="ch19-error-item">
                  <code className="ch19-error-code">{e}</code>
                  <p className="ch19-error-desc">
                    <strong>{meta.label}.</strong> {meta.desc}
                  </p>
                  <p className="ch19-error-refutation">{meta.refutation}</p>
                </div>
              );
            })}
          </div>
        </div>
      ))}
    </section>
  );
}

// A schematic of the Tableau's class flows, without magnitudes: Ch. 19 §I
// gives none. The text names the farmers as the productive class and speaks of
// three classes; "sterile class" is Quesnay's own term for manufacture.
const TABLEAU_FLOWS: { from: string; to: string; what: string }[] = [
  { from: "Farmers", to: "Proprietors", what: "money paid as rent" },
  { from: "Proprietors", to: "Farmers", what: "money for food" },
  { from: "Proprietors", to: "Sterile class", what: "money for manufactures" },
  { from: "Sterile class", to: "Farmers", what: "money for food and raw materials" },
  { from: "Farmers", to: "Sterile class", what: "money for manufactures" },
];

function TableauDiagram() {
  return (
    <div className="ch19-tableau-box">
      <p className="ch19-box-title">Quesnay's Tableau Économique (simplified)</p>
      <div className="ch19-tableau-classes">
        <span className="ch19-tableau-class">Farmers (productive)</span>
        <span className="ch19-tableau-class">Proprietors</span>
        <span className="ch19-tableau-class">Sterile class</span>
      </div>
      <ul className="ch19-tableau-flows">
        {TABLEAU_FLOWS.map((f) => (
          <li key={`${f.from}-${f.to}`}>
            <strong>{f.from}</strong> → <strong>{f.to}</strong>: {f.what}
          </li>
        ))}
        <li>
          <strong>Farmers</strong> ↺ part of the product does not circulate and
          resumes service as constant capital.
        </li>
      </ul>
      <p className="ch19-dogma-note">
        A schematic of the class flows only; Ch. 19 gives no magnitudes for the
        Tableau.
      </p>
    </div>
  );
}

function TableauComparison() {
  return (
    <section className="ch19-comparison">
      <h3>Tableau Économique beside the Two Departments</h3>
      <div className="ch19-comparison-row">
        <TableauDiagram />
        <TwoDeptFlowDiagram />
      </div>
    </section>
  );
}

// The figures are Marx's from Ch. 17 (a capital of £5,000, £4,000 of it in
// means of production, and £1,000 of surplus-value), used here to show what
// Smith's formula leaves out. Ch. 19 itself gives no numbers.
function MissingConstantExample() {
  const c = 4000;
  const v = 1000;
  const s = 1000;
  const pounds = (n: number) => "£" + n.toLocaleString("en-GB");
  return (
    <section className="ch19-worked">
      <h3>Worked Example: the Missing Constant Capital</h3>
      <table className="ch19-worked-table">
        <thead>
          <tr>
            <th>Part of the product</th>
            <th>Value</th>
            <th>In v + p + r?</th>
          </tr>
        </thead>
        <tbody>
          <tr className="ch19-worked-missing">
            <td>Replacement of means of production (c)</td>
            <td>{pounds(c)}</td>
            <td>Missing</td>
          </tr>
          <tr>
            <td>Wages (v)</td>
            <td>{pounds(v)}</td>
            <td>Yes</td>
          </tr>
          <tr>
            <td>Profit and rent (p + r = s)</td>
            <td>{pounds(s)}</td>
            <td>Yes</td>
          </tr>
        </tbody>
      </table>
      <p className="ch19-dogma-note">
        The product is worth {pounds(c + v + s)}. Revenue accounts for{" "}
        {pounds(v + s)}; the remaining {pounds(c)}, which must replace the means
        of production consumed, has no place in the formula. Figures: Capital
        Vol. II, Ch. 17.
      </p>
    </section>
  );
}

function RicardoSection() {
  return (
    <section className="ch19-ricardo">
      <h3>Ricardo's Partial Improvement</h3>
      <p className="ch19-dogma-note">
        Ricardo takes the magnitude of value as given and then splits it into its
        revenue parts, where Smith frequently deduces the magnitude from the sum
        of the parts. He still resolves price into wages and surplus-value, so
        the replacement of constant capital stays unexplained. The constructive
        resolution is the two-department scheme of Chs. 20–21.
      </p>
    </section>
  );
}

// Editorial summaries of how each writer stands to Ch. 17's question; none of
// them is a quotation from Marx.
const PUZZLE_REFRAMINGS: { theorist: string; reframing: string }[] = [
  {
    theorist: "Quesnay",
    reframing:
      "Poses realisation as a social movement between classes, not as a string of individual sales, so the money is followed round the whole circuit.",
  },
  {
    theorist: "Smith",
    reframing:
      "By resolving the whole product into revenue, leaves no sale that replaces constant capital, so only the realisation of v + s can even be asked about.",
  },
  {
    theorist: "Ricardo",
    reframing:
      "Keeps Smith's resolution into wages and surplus-value and so inherits the same gap.",
  },
];

function ConnectThePuzzle({ puzzles }: { puzzles: RealisationPuzzle[] }) {
  return (
    <section className="ch19-puzzle">
      <h3>Connect the Puzzle</h3>
      {puzzles.map((p) => (
        <p key={p.surplus_circulation_id} className="ch19-dogma-note">
          {p.puzzle_statement}
        </p>
      ))}
      <ul className="ch19-tableau-flows">
        {PUZZLE_REFRAMINGS.map((r) => (
          <li key={r.theorist}>
            <strong>{r.theorist}.</strong> {r.reframing}
          </li>
        ))}
      </ul>
    </section>
  );
}

// Every quote below is verbatim from the vault copy of the chapter text
// (03-Resources/Capital Reference/marx-engels/1885/capital-volume-ii/texts/
// 19-35-former-presentations-of-the-subject.md), cited to its section. The
// browser has no vault access, so the panel cannot fetch them live; they are
// copied once and must be re-checked against the text if edited. No
// paraphrase may be attributed to Marx (#577).
const QUOTES: { text: string; citation: string }[] = [
  {
    text: "Quesnay’s Tableau Économique shows in a few broad outlines how the annual result of the national production, representing a definite value, is distributed by means of the circulation in such a way that, other things being equal, simple reproduction, i.e., reproduction on the same scale, can take place.",
    citation: "Marx, Capital Vol. II, Ch. 19 §I",
  },
  {
    text: "Now Adam Smith’s first mistake consists in equating the value of the annual product to the newly produced annual value. … By this confusion Adam Smith spirits away the constant portion of the value of the annual product.",
    citation: "Marx, Capital Vol. II, Ch. 19 §II.3",
  },
  {
    text: "In fact Ricardo fully accepted the theory of Adam Smith concerning the resolution of the price of commodities into wages and surplus-value (or variable capital and surplus-value).",
    citation: "Marx, Capital Vol. II, Ch. 19 §III",
  },
  {
    text: "He seems always to consider the whole produce as divided between wages and profits, forgetting the part necessary for replacing fixed capital.",
    citation: "Ramsay, An Essay on the Distribution of Wealth (1836), against Ricardo; quoted by Marx, Capital Vol. II, Ch. 19 §III",
  },
];

// ── main export ───────────────────────────────────────────────────────────────

export function Ch19FormerPresentations() {
  const [attributions, setAttributions] = useState<EconomistAttribution[]>([]);
  const [puzzles, setPuzzles] = useState<RealisationPuzzle[]>([]);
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
    surplusCirculationApi
      .realisationPuzzles()
      .then((r) => setPuzzles(r.items ?? []))
      .catch(() => setPuzzles([]));
  }, []);

  if (loading) return <p className="ch19-loading">Loading…</p>;
  if (fetchError) return <p className="ch19-error">Error: {fetchError}</p>;

  return (
    <div className="ch19-panel">
      <GenealogyDiagram />
      <TableauComparison />
      <SmithRevenueDogmaView attributions={attributions} />
      <MissingConstantExample />
      <HistoricalErrorsView attributions={attributions} />
      <RicardoSection />
      <ConnectThePuzzle puzzles={puzzles} />
      <section className="ch19-quotes">
        <h3>From the Chapter</h3>
        {QUOTES.map((q, i) => (
          <blockquote key={i} className="ch19-quote">
            <p>"{q.text}"</p>
            <cite>— {q.citation}</cite>
          </blockquote>
        ))}
      </section>
    </div>
  );
}
