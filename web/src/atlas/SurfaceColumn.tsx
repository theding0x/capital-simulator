import { useId } from "react";
import type { Ref } from "react";
import type { ObservatorySnapshot } from "../types";
import type { SurfaceView } from "./surface";
import { CapitalCard } from "./CapitalCard";
import { Gloss } from "./Gloss";
import { GLOSS_MAP } from "./glossContent";

interface SurfaceColumnProps {
  snapshot: ObservatorySnapshot | null;
  view: SurfaceView;
  onView: (view: SurfaceView) => void;
  selectedId: string | null;
  onSelect: (id: string | null) => void;
  /** Text and controls without the card: the orbit keeps clear of them. */
  introRef: Ref<HTMLDivElement>;
  asItIsRef: Ref<HTMLInputElement>;
  listRef: Ref<HTMLSelectElement>;
}

/** Text and controls of the surface: how to read the rings, the switch between the two
 *  readings, the list of capitals, and the card of the one chosen. */
export function SurfaceColumn({
  snapshot,
  view,
  onView,
  selectedId,
  onSelect,
  introRef,
  asItIsRef,
  listRef,
}: SurfaceColumnProps) {
  const name = useId();
  const capitals = snapshot?.capitals ?? [];
  const selected = capitals.find((c) => c.id === selectedId);

  return (
    <div className={"surface-caption" + (selected ? " has-card" : "")}>
      <div className="sf-intro" ref={introRef}>
        <h1 className="surface-title">The circuit of capital</h1>
        {view === "appears" ? (
          <p className="surface-sub">
            Each capital is a ring of three coexisting arcs: <span className="g">M</span> money,{" "}
            <span className="r">P</span> production, <span className="l">C&prime;</span> commodity.
            Value travels round it. The orbit widens as the capitals accumulate.
          </p>
        ) : (
          <p className="surface-sub">
            The outer band of each ring is what the capital receives, in proportion to its size:{" "}
            <span className="sf-key"><i className="gr-sw e" />profit of enterprise</span>,{" "}
            <span className="sf-key"><i className="gr-sw i" />interest</span> and, on the farm,{" "}
            <span className="sf-key"><i className="gr-sw r" />rent</span>.
          </p>
        )}
        <div className="surface-gloss">
          <Gloss
            label={GLOSS_MAP["v1-ch01"].label}
            quote={GLOSS_MAP["v1-ch01"].quote}
            citation={GLOSS_MAP["v1-ch01"].citation}
            form={GLOSS_MAP["v1-ch01"].form}
          />
        </div>
        <div className="sf-controls">
          <fieldset className="sf-switch">
            <legend>The surface</legend>
            <label>
              <input type="radio" name={name} checked={view === "appears"} onChange={() => onView("appears")} />
              <span>as it appears</span>
            </label>
            <label>
              <input
                type="radio"
                name={name}
                ref={asItIsRef}
                checked={view === "is"}
                onChange={() => onView("is")}
              />
              <span>as it is</span>
            </label>
          </fieldset>
          <select
            className="sf-list"
            aria-label="Open the card of a capital"
            ref={listRef}
            value={selected?.id ?? ""}
            onChange={(e) => onSelect(e.target.value || null)}
          >
            <option value="">Choose a capital…</option>
            {capitals.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </div>
      </div>
      {snapshot && selected && (
        <CapitalCard
          capital={selected}
          distribution={snapshot.distribution}
          allCapital={snapshot.aggregate.total_social_capital_pence}
          view={view}
          onClose={() => onSelect(null)}
        />
      )}
    </div>
  );
}
