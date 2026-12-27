import { useMemo } from "react";
import type { AbodeReadout } from "../types";
import { clamp, formatBP, formatWage } from "./animation";

const UNITS = 140;

/** The industrial reserve army as a reservoir. The units are the whole labouring
 *  population; those lit are its idle part, the pressure on the wage. */
export function ReserveArmy({ abode }: { abode: AbodeReadout }) {
  const count = abode.reserve_army_count;
  const pressure = abode.reserve_army_pressure_bp / 10000;
  const dots = Math.round(clamp(pressure, 0, 1) * UNITS);
  const cells = useMemo(() => Array.from({ length: UNITS }), []);
  return (
    <section className="reserve">
      <div className="reserve-head">
        <div className="reserve-eyebrow">The industrial reserve army</div>
        <div className="reserve-meta">
          <span className="num">{count.toLocaleString()}</span> at the gates · of{" "}
          <span className="num">{abode.total_population.toLocaleString()}</span> in society (illustrative ceiling) ·{" "}
          <span className="num">{formatBP(abode.reserve_army_pressure_bp)}</span> of all workers · paid
          wage <span className="num gold">{formatWage(abode.wage_pence)}</span>
        </div>
      </div>
      <div className="reservoir" aria-hidden="true">
        {cells.map((_, i) => (
          <span
            className={"unit" + (i < dots ? " on" : "")}
            key={i}
            style={{ transitionDelay: `${(i % 20) * 8}ms` }}
          ></span>
        ))}
      </div>
      <div className="reserve-fill" style={{ width: `${clamp(pressure * 100, 4, 100)}%` }}></div>
      <div className="reserve-foot">
        A lever of accumulation — the disposable reserve that presses the wage below the value of
        labour-power. Each lit point is an idle part of the labouring population.
      </div>
    </section>
  );
}
