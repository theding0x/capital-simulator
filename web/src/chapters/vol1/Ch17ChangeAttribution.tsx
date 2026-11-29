import { useId, useRef, useState } from "react";
import type { ChangeEvent, FormEvent } from "react";
import { api } from "../../api";
import { fmtHoursLong } from "../../format";
import type {
  ChangeAttribution,
  ChangeDriver,
  ChangeEffect,
  LabourScenarioCore,
} from "../../types";
import "./Ch17ChangeAttribution.css";

// Ch. 17 causal direction: which of the three magnitudes (productivity,
// intensity, the working day) differs between two scenarios, and in what order
// the change reaches the value created, the value of labour-power and
// surplus-value. The server decides; this card only sends two scenarios and
// shows the answer. Nothing is stored, so guests may use it.

type Field = number | "";

interface Side {
  day: Field;
  necessary: Field;
  intensity: Field;
  productivity: Field;
}

interface ComparePreset {
  id: string;
  label: string;
  before: Side;
  after: Side;
}

// Marx's 4/3 as the exact double the server sees, never a rounded literal.
const FOUR_THIRDS = 4 / 3;

const scenario = (
  day: number,
  necessary: number,
  intensity = 1,
  productivity = 1,
): Side => ({ day, necessary, intensity, productivity });

// Marx's shillings are mapped at 12 h = 6 s, so 1 s = 120 labour-minutes.
const PRESETS: ComparePreset[] = [
  {
    id: "s1",
    label: "§1 productivity ×4/3",
    before: scenario(720, 480),
    after: scenario(720, 480, 1, FOUR_THIRDS),
  },
  {
    id: "s2",
    label: "§2 intensity ×4/3",
    before: scenario(720, 360),
    after: scenario(720, 360, FOUR_THIRDS),
  },
  {
    id: "s3",
    label: "§3 day 12 h → 14 h",
    before: scenario(720, 360),
    after: scenario(840, 360),
  },
  {
    id: "s4a-necessary",
    label: "§4A necessary 6 h → 8 h, day unchanged",
    before: scenario(720, 360),
    after: scenario(720, 480),
  },
  {
    id: "s4a-day",
    label: "§4A day 12 h → 16 h, necessary 6 h → 8 h",
    before: scenario(720, 360),
    after: scenario(960, 480),
  },
];

const MINUS = "−";

const DRIVER_LABEL: Record<ChangeDriver, string> = {
  productivity: "Productivity",
  intensity: "Intensity",
  working_day: "Working day",
};

const EFFECT_LABEL: Record<ChangeEffect, string> = {
  value_created: "value created",
  labour_power_value: "value of labour-power",
  surplus_value: "surplus-value",
};

// One static reading per single driver. Marx's §1 law 3 and §3 law 3 run in
// opposite directions: here surplus-value follows the value of labour-power,
// there the value of labour-power would follow a longer day (not modelled).
const READING: Record<ChangeDriver, string> = {
  productivity:
    "§1 law 3: surplus-value changes because the value of labour-power changed, never the reverse.",
  intensity:
    "§2: intensity changes the value the day creates, and the value of labour-power and surplus-value move together with it; neither is the cause of the other.",
  working_day:
    "§3: the length of the day changes the value created, and the change falls entirely to surplus-value; the value of labour-power is not touched.",
};

function toField(raw: string): Field {
  return raw === "" ? "" : Number(raw);
}

function toCore(s: Side): LabourScenarioCore | null {
  const { day, necessary, intensity, productivity } = s;
  if (day === "" || necessary === "" || intensity === "" || productivity === "") {
    return null;
  }
  return {
    working_day_minutes: day,
    necessary_labour_minutes: necessary,
    intensity_factor: intensity,
    productivity_factor: productivity,
  };
}

// The card's own names for the wire fields a server message may quote.
const FIELD_LABEL: ReadonlyArray<readonly [string, string]> = [
  ["working_day_minutes", "working day"],
  ["necessary_labour_minutes", "necessary labour"],
  ["intensity_factor", "intensity factor"],
  ["productivity_factor", "productivity factor"],
];

// Shows a server error in the card's words: drops the "NNN: " status prefix the
// http helper adds and the Go "agent: " package prefix, and swaps raw JSON field
// names for labels. The "before scenario" / "after scenario" side naming stays.
function cleanServerMessage(raw: string): string {
  const plain = raw.replace(/^\d{3}:\s*/, "").replace(/(^|:\s)agent:\s/g, "$1");
  return FIELD_LABEL.reduce(
    (msg, [field, label]) => msg.replaceAll(field, label),
    plain,
  );
}

const grouped = (n: number) => n.toLocaleString("en-GB");

// "8h (480 min)": hours for reading, raw minutes for checking.
function fmtAmount(n: number): string {
  return `${fmtHoursLong(n)} (${grouped(n)} min)`;
}

// fmtHoursLong mishandles negatives (-90 renders "-2h -30m"), so format the
// magnitude and put the sign in text. The sign is never carried by colour.
function fmtChange(n: number): string {
  if (n === 0) return "no change (0 min)";
  const sign = n > 0 ? "+" : MINUS;
  const abs = Math.abs(n);
  return `${sign}${fmtHoursLong(abs)} (${sign}${grouped(abs)} min)`;
}

function fmtRate(r: number): string {
  return Number.isFinite(r) ? `${(r * 100).toFixed(1)}%` : "—";
}

function fmtRateChange(before: number, after: number): string {
  const d = (after - before) * 100;
  if (!Number.isFinite(d)) return "—";
  const magnitude = Math.abs(d).toFixed(1);
  if (magnitude === "0.0") return "no change";
  return `${d > 0 ? "+" : MINUS}${magnitude} percentage points`;
}

export function MagnitudeCompare() {
  const headingId = useId();
  const [before, setBefore] = useState<Side>(PRESETS[0].before);
  const [after, setAfter] = useState<Side>(PRESETS[0].after);
  const [result, setResult] = useState<ChangeAttribution | null>(null);
  const [err, setErr] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  // Id of the newest request: a reply that is not the newest is dropped, so a
  // preset or an edit made mid-request is not overwritten by the old answer.
  const newest = useRef(0);

  // Any change to the form makes the shown result (or error) stale: drop it and
  // abandon an in-flight request, so the table always matches the visible inputs.
  function invalidate() {
    newest.current += 1;
    setResult(null);
    setErr(null);
    setBusy(false);
  }

  function applyPreset(p: ComparePreset) {
    invalidate();
    setBefore(p.before);
    setAfter(p.after);
  }

  function editBefore(next: Side) {
    invalidate();
    setBefore(next);
  }

  function editAfter(next: Side) {
    invalidate();
    setAfter(next);
  }

  async function submit(e: FormEvent) {
    e.preventDefault();
    const b = toCore(before);
    const a = toCore(after);
    if (!b || !a) {
      setResult(null);
      setErr("Every field is required.");
      return;
    }
    newest.current += 1;
    const mine = newest.current;
    setErr(null);
    setBusy(true);
    try {
      const r = await api.compareLabourScenarios({ before: b, after: a });
      if (mine === newest.current) setResult(r);
    } catch (ex) {
      if (mine !== newest.current) return;
      setResult(null);
      setErr(cleanServerMessage(ex instanceof Error ? ex.message : String(ex)));
    } finally {
      if (mine === newest.current) setBusy(false);
    }
  }

  return (
    <section className="card" aria-labelledby={headingId}>
      <h2 id={headingId}>Compare two scenarios: which magnitude moved?</h2>
      <p className="description">
        Set two scenarios side by side to see which magnitude differs and in what
        order the change reaches the value created, the value of labour-power and
        surplus-value. Marx's shillings are mapped at a 12-hour day = 6 s, so 1 s
        = 120 labour-minutes.
      </p>
      <div className="v1-ch17-compare-presets" role="group" aria-label="Marx fixtures">
        {PRESETS.map((p) => (
          <button
            key={p.id}
            type="button"
            className="secondary"
            onClick={() => applyPreset(p)}
          >
            {p.label}
          </button>
        ))}
      </div>
      <form onSubmit={submit} noValidate>
        <div className="v1-ch17-compare-sides">
          <ScenarioFieldset legend="Before" value={before} onChange={editBefore} />
          <ScenarioFieldset legend="After" value={after} onChange={editAfter} />
        </div>
        <div className="form-actions v1-ch17-compare-actions">
          <button type="submit" className="primary" disabled={busy}>
            {busy ? "Comparing…" : "Compare"}
          </button>
          {err && <span className="error" role="alert">{err}</span>}
        </div>
      </form>
      <div aria-live="polite">
        {result && <CompareResult r={result} />}
      </div>
    </section>
  );
}

interface ScenarioFieldsetProps {
  legend: string;
  value: Side;
  onChange: (next: Side) => void;
}

function ScenarioFieldset({ legend, value, onChange }: ScenarioFieldsetProps) {
  const bind = (key: keyof Side) => ({
    value: value[key],
    onChange: (e: ChangeEvent<HTMLInputElement>) =>
      onChange({ ...value, [key]: toField(e.target.value) }),
  });
  return (
    <fieldset className="v1-ch17-compare-side">
      <legend>{legend}</legend>
      <div className="form-grid v1-ch17-compare-fields">
        <label>
          <span>Working day (minutes)</span>
          <input type="number" min={1} step={1} {...bind("day")} />
        </label>
        <label>
          <span>Necessary labour at normal productivity (minutes)</span>
          <input type="number" min={1} step={1} {...bind("necessary")} />
        </label>
        <label>
          <span>Intensity factor</span>
          <input type="number" step="any" {...bind("intensity")} />
        </label>
        <label>
          <span>Productivity factor</span>
          <input type="number" step="any" {...bind("productivity")} />
        </label>
      </div>
    </fieldset>
  );
}

function CompareResult({ r }: { r: ChangeAttribution }) {
  const single = r.drivers.length === 1 ? r.drivers[0] : null;
  return (
    <div className="v1-ch17-compare-result">
      <p className="v1-ch17-compare-moved">
        {r.drivers.length === 0 ? (
          "Nothing differs between the two scenarios."
        ) : (
          <>
            <strong>What moved:</strong>{" "}
            {r.drivers.map((d) => DRIVER_LABEL[d]).join(", ")}
          </>
        )}
      </p>
      {r.chain.length > 0 && <DependenceOrder driver={r.drivers[0]} chain={r.chain} />}
      {r.drivers.length > 1 && (
        <p className="v1-ch17-compare-prose">
          More than one magnitude moved, so there is no single order of dependence;
          Marx (§4) takes each factor in turn.
        </p>
      )}
      {single && <p className="v1-ch17-compare-prose">{READING[single]}</p>}
      <ChangeTable r={r} />
      <Caveats r={r} />
      {r.chain.length > 0 && (
        <p className="v1-ch17-compare-footer">
          The arrows show the model's order of dependence, not a claim about
          historical sequence.
        </p>
      )}
    </div>
  );
}

interface DependenceOrderProps {
  driver: ChangeDriver;
  chain: ChangeEffect[][];
}

function DependenceOrder({ driver, chain }: DependenceOrderProps) {
  return (
    <ol
      className="v1-ch17-compare-order"
      role="list"
      aria-label="Order in which the magnitudes follow"
    >
      <li className="v1-ch17-compare-order-driver">{DRIVER_LABEL[driver]}</li>
      {chain.map((stage) => (
        <li key={stage.join("+")}>
          <span aria-hidden="true">→</span>{" "}
          {stage.map((effect) => EFFECT_LABEL[effect]).join(" and ")}
        </li>
      ))}
    </ol>
  );
}

function ChangeTable({ r }: { r: ChangeAttribution }) {
  const rows = [
    {
      name: "Value created",
      before: r.before.daily_value_minutes,
      after: r.after.daily_value_minutes,
      change: r.daily_value_delta_minutes,
    },
    {
      name: "Value of labour-power",
      before: r.before.labour_power_value_minutes,
      after: r.after.labour_power_value_minutes,
      change: r.labour_power_delta_minutes,
    },
    {
      name: "Surplus-value",
      before: r.before.surplus_labour_minutes,
      after: r.after.surplus_labour_minutes,
      change: r.surplus_delta_minutes,
    },
  ];
  return (
    <table className="data-table v1-ch17-compare-table">
      <caption>
        Value created, value of labour-power and surplus-value before and after,
        in labour-minutes. Change is after minus before.
      </caption>
      <thead>
        <tr>
          <th scope="col">Magnitude</th>
          <th scope="col">Before</th>
          <th scope="col">After</th>
          <th scope="col">Change</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((row) => (
          <tr key={row.name}>
            <th scope="row">{row.name}</th>
            <td className="v1-ch17-compare-num">{fmtAmount(row.before)}</td>
            <td className="v1-ch17-compare-num">{fmtAmount(row.after)}</td>
            <td className="v1-ch17-compare-num">{fmtChange(row.change)}</td>
          </tr>
        ))}
        <tr>
          <th scope="row">Rate of surplus-value (s/v)</th>
          <td className="v1-ch17-compare-num">{fmtRate(r.before.rate_of_surplus_value)}</td>
          <td className="v1-ch17-compare-num">{fmtRate(r.after.rate_of_surplus_value)}</td>
          <td className="v1-ch17-compare-num">
            {fmtRateChange(r.before.rate_of_surplus_value, r.after.rate_of_surplus_value)}
          </td>
        </tr>
      </tbody>
    </table>
  );
}

function Caveats({ r }: { r: ChangeAttribution }) {
  const baselineReadAsProductivity =
    r.necessary_labour_baseline_changed && r.drivers.includes("productivity");
  return (
    <>
      {baselineReadAsProductivity && (
        <p role="note" className="v1-ch17-compare-note">
          The baseline necessary labour differs. Marx traces any change in the value
          of labour-power to productiveness (§1 law 3, §4A), so it is reported as
          Productivity.
        </p>
      )}
      {r.wear_and_tear_not_modelled && (
        <p role="note" className="v1-ch17-compare-note">
          Marx's route by which a longer day moves the value of labour-power, extra
          wear and tear (§3 law 3), is not modelled. Here the length of the day by
          itself does not move the value of labour-power, so read this as 'the day
          moved surplus-value', not 'a longer day costs the worker nothing'.
        </p>
      )}
    </>
  );
}
