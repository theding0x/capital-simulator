import { useState, type KeyboardEvent, type PointerEvent, type ReactNode } from "react";

export interface YearMark {
  period: number;
  value: number;
  /** A crisis unless said otherwise. */
  kind?: "crisis" | "crash" | "shortage";
}

interface YearPlotProps {
  label: string;
  /** The years at the left and right edges. */
  from: number;
  to: number;
  /** The values at the bottom edge, zero unless given, and at the top. */
  min?: number;
  max: number;
  /** The years that can be read, ascending. */
  periods: number[];
  format: (value: number) => string;
  /** What to say of the year at this position in `periods`. */
  readout: (index: number) => ReactNode;
  /** Crises and the like, each set at its value. */
  marks?: YearMark[];
  height?: number;
  /** SVG in a 100 × 100 box that is stretched to the plot. */
  children: ReactNode;
}

/** A plot over the years of a run, with a value scale, crisis marks and a line that
 *  reads the year under the pointer, or the present. The arrow keys move it too. */
export function YearPlot(props: YearPlotProps) {
  const { label, from, to, min = 0, max, periods, format, readout, marks = [], height = 170, children } = props;
  // The year and not its position, which shifts as the run goes on.
  const [chosen, setChosen] = useState<number | null>(null);
  // Announced only when the keys move it: the present changes with every poll.
  const [keyed, setKeyed] = useState(false);
  const span = to - from || 1;
  const left = (period: number) => `${((period - from) / span) * 100}%`;
  const last = periods.length - 1;
  const nearest = (year: number) =>
    periods.reduce((best, p, i) => (Math.abs(p - year) < Math.abs(periods[best] - year) ? i : best), 0);
  const at = chosen === null ? last : nearest(chosen);

  const point = (e: PointerEvent<HTMLDivElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    setKeyed(false);
    if (box.width > 0) setChosen(from + ((e.clientX - box.left) / box.width) * span);
  };
  const leave = () => {
    setKeyed(false);
    setChosen(null);
  };
  const key = (e: KeyboardEvent) => {
    const step = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
    if (e.key === "Escape") {
      e.preventDefault(); // or it would also close the capital's card on the surface
      leave();
    }
    if (!step) return;
    e.preventDefault();
    setKeyed(true);
    setChosen(periods[Math.min(last, Math.max(0, at + step))]);
  };

  return (
    <div className="yp">
      <div className="yp-readout" aria-live={keyed ? "polite" : "off"} aria-atomic="true">{readout(at)}</div>
      <div className="yp-row" style={{ height }}>
        <div className="yp-scale" aria-hidden="true">
          <span>{format(max)}</span>
          <span>{format((min + max) / 2)}</span>
          <span>{min === 0 ? "0" : format(min)}</span>
        </div>
        <div
          className="yp-plot"
          role="group"
          aria-label={`${label}. The arrow keys read its years in turn.`}
          tabIndex={0}
          onPointerMove={point}
          onPointerDown={point}
          onPointerLeave={(e) => e.pointerType === "mouse" && setChosen(null)}
          onKeyDown={key}
          onBlur={leave}
        >
          <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
            <line className="yp-grid" x1="0" x2="100" y1="50" y2="50" />
            {children}
          </svg>
          {marks.map((m) => (
            <i
              key={m.period}
              className={`yp-mark ${m.kind ?? "crisis"}`}
              style={{ left: left(m.period), bottom: `${((m.value - min) / (max - min)) * 100}%` }}
              title={`${{ crisis: "Crisis", crash: "Crash", shortage: "Shortage" }[m.kind ?? "crisis"]} in year ${m.period}`}
            />
          ))}
          {chosen !== null && <i className="yp-cursor" style={{ left: left(periods[at]) }} />}
        </div>
      </div>
      <div className="yp-years" aria-hidden="true">
        <span>year {periods[0]}</span>
        <span>year {Math.floor(to)}</span>
      </div>
    </div>
  );
}
