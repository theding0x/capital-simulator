import { useEffect, useState } from "react";
import { api } from "../api";
import type { HistoricalStage } from "../types";

/** Loads the persisted Ch. 26 historical stages once, for panels that bind to one. */
export function useHistoricalStages(): { stages: HistoricalStage[]; error: string } {
  const [stages, setStages] = useState<HistoricalStage[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .listHistoricalStages()
      .then(setStages)
      .catch((e) => setError(e instanceof Error ? e.message : String(e)));
  }, []);

  return { stages, error };
}
