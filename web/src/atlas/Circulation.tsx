import type { CirculationSnapshot, FieldCapital } from "../types";
import { MoneyTied } from "./MoneyTied";
import { PlantCycle } from "./PlantCycle";
import { Reproduction } from "./Reproduction";
import { Turnover } from "./Turnover";

interface CirculationProps {
  circulation: CirculationSnapshot;
  capitals: FieldCapital[];
  interest: number;
}

/** Vol II · time and turnover, then the reproduction of the whole in two departments. */
export function Circulation({ circulation, capitals, interest }: CirculationProps) {
  return (
    <div className="strat-inner">
      <Turnover capitals={capitals} />
      <PlantCycle circulation={circulation} />
      <MoneyTied circulation={circulation} capitals={capitals} interest={interest} />
      <Reproduction circulation={circulation} capitals={capitals} />
    </div>
  );
}
