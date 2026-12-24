// Vol. II Ch. 6 — The Costs of Circulation
// §I: Faux frais of production (purchase/sale time, book-keeping, money as faux frais)
// §II: Costs of storage — enter price for a normal supply; a loss in
//      realisation for a supply swollen by stagnation (#526, R-b33d3b)
// §III: Costs of transport (value-adding; LabourCost + MeansOfTransport + Surplus)
import { useEffect, useState } from "react";
import { circulationCostsApi } from "../../api";
import type {
  AggregateCirculationCostsResult,
  CirculationCost,
  CostNature,
  SystemFauxFraisResult,
  TransportTariff,
  TransportLeg,
} from "../../types";
import "./Ch06CostsOfCirculation.css";

const NATURE_LABEL: Record<CostNature, string> = {
  value_preserving: "deducted from s",
  value_adding: "value-adding",
  price_adding: "enters price",
  realisation_loss: "loss in realisation",
};

function NaturePill({ nature }: { nature: CostNature }) {
  return <span className={`nature-pill ${nature}`}>{NATURE_LABEL[nature] ?? nature}</span>;
}

// Sums the per-capital aggregates the server computes, so storage costs
// recorded on supplies count with the listed costs (#526, R-87dab0).
function sumAggregates(aggs: AggregateCirculationCostsResult[]) {
  return aggs.reduce(
    (t, a) => ({
      deduction: t.deduction + a.deduction_from_surplus_value_pence,
      price: t.price + a.price_addition_pence,
      transport: t.transport + a.total_transport_pence,
    }),
    { deduction: 0, price: 0, transport: 0 },
  );
}

function penceStr(p: number) {
  return `${p.toLocaleString()}p`;
}

export function Ch06CostsOfCirculation() {
  const [costs, setCosts] = useState<CirculationCost[]>([]);
  const [fauxFrais, setFauxFrais] = useState<SystemFauxFraisResult | null>(null);
  const [tariffs, setTariffs] = useState<TransportTariff[]>([]);
  const [legs, setLegs] = useState<TransportLeg[]>([]);
  const [aggs, setAggs] = useState<AggregateCirculationCostsResult[]>([]);

  useEffect(() => {
    circulationCostsApi
      .list()
      .then((r) => {
        setCosts(r.items);
        const capitals = [...new Set(r.items.map((c) => c.industrial_capital_id).filter(Boolean))];
        return Promise.all(capitals.map((ic) => circulationCostsApi.aggregate(ic)));
      })
      .then((a) => setAggs(a ?? []))
      .catch(() => {});
    circulationCostsApi.systemFauxFrais().then(setFauxFrais).catch(() => {});

    Promise.all([
      fetch("/api/v1/transport-tariffs").then((r) => r.json()).catch(() => ({ items: [] })),
      fetch("/api/v1/transport-legs").then((r) => r.json()).catch(() => ({ items: [] })),
    ]).then(([tariffRes, legRes]) => {
      if (Array.isArray(tariffRes.items)) setTariffs(tariffRes.items);
      if (Array.isArray(legRes.items)) setLegs(legRes.items);
    });
  }, []);

  const totals = sumAggregates(aggs);
  const total = totals.deduction + totals.price + totals.transport;

  return (
    <div className="ch06-panel">
      {/* §I — Faux frais (non-value-adding) */}
      <section className="ch06-section">
        <h2 className="ch06-h2">§I — Costs of Circulation (Faux Frais)</h2>
        <p className="small muted">
          Purchase/sale time, book-keeping and the money reserve arise from a mere change of
          form: they add no value and are deducted from surplus-value. Storage costs (§II) enter
          the price of a normal supply, but are a loss in realisation when the supply is swollen
          by stagnation.
        </p>
        {costs.length === 0 ? (
          <p className="cost-empty">No circulation costs recorded.</p>
        ) : (
          <div className="cost-list">
            {costs.map((c) => (
              <div key={c.id} className="cost-row">
                <span className="cost-kind">{c.kind}</span>
                <span className="cost-ic">{c.industrial_capital_id || "—"}</span>
                <NaturePill nature={c.nature} />
                <span className="cost-pence">{penceStr(c.pence)}</span>
              </div>
            ))}
          </div>
        )}
      </section>

      {/* Aggregate */}
      {costs.length > 0 && (
        <section className="ch06-section">
          <h2 className="ch06-h2">Aggregate</h2>
          <div className="aggregate-block">
            <div className="agg-card">
              <span className="agg-label">Deducted from surplus-value (§I, stagnant storage)</span>
              <span className="agg-value">{penceStr(totals.deduction)}</span>
            </div>
            <div className="agg-card">
              <span className="agg-label">Added to price (normal storage, §II)</span>
              <span className="agg-value">{penceStr(totals.price)}</span>
            </div>
            <div className="agg-card">
              <span className="agg-label">Transport (value-adding, §III)</span>
              <span className="agg-value">{penceStr(totals.transport)}</span>
            </div>
            <div className="agg-card">
              <span className="agg-label">Total circulation costs</span>
              <span className="agg-value">{penceStr(total)}</span>
            </div>
          </div>
        </section>
      )}

      {/* §I(c) — Money as faux frais */}
      {fauxFrais && fauxFrais.items.length > 0 && (
        <section className="ch06-section">
          <h2 className="ch06-h2">§I(c) — Money Reserve (System Faux Frais)</h2>
          <p className="small muted">
            Money hoarded as a reserve never circulates as capital — it is a pure societal
            cost, like wear on coin.
          </p>
          <div className="faux-frais-list">
            {fauxFrais.items.map((item) => (
              <div key={item.id} className="faux-frais-row">
                <span className="ff-ic">{item.industrial_capital_id || "national reserve"}</span>
                <span className="ff-pence">{penceStr(item.pence)}</span>
                <span className="ff-annual">↻ {penceStr(item.annual_replacement_pence)}/yr</span>
              </div>
            ))}
          </div>
          <div className="aggregate-block">
            <div className="agg-card">
              <span className="agg-label">Total reserved</span>
              <span className="agg-value">{penceStr(fauxFrais.total_reserve_pence)}</span>
            </div>
            <div className="agg-card">
              <span className="agg-label">Annual replacement</span>
              <span className="agg-value">
                {penceStr(fauxFrais.total_annual_replacement_pence)}
              </span>
            </div>
          </div>
        </section>
      )}

      {/* §III — Transport */}
      <section className="ch06-section">
        <h2 className="ch06-h2">§III — Transport (Value-Adding)</h2>
        <p className="small muted">
          Transport changes the use-value's location — a real productive act. Labour + means
          of transport + surplus = value added to the commodity.
        </p>

        {tariffs.length > 0 && (
          <>
            <h3 className="small" style={{ margin: 0, fontWeight: 600 }}>Tariffs</h3>
            <div className="transport-grid">
              {tariffs.map((t) => {
                const multiplier =
                  Math.max(t.fragility_multiplier_basis_points, t.breakage_risk_multiplier_basis_points);
                // Centipence → pence (2.4d for Birmingham glass, #526).
                const baseD = t.base_centipence_per_ton_mile / 100;
                // Mirrors Go: integer centipence, truncated.
                const scaled = (mul: number) =>
                  Math.floor((t.base_centipence_per_ton_mile * (mul > 0 ? mul : 10000)) / 10000) / 100;
                const effectiveRate = scaled(multiplier);
                // Value rate: fragility only; the breakage surcharge adds no value.
                const valueRate = scaled(t.fragility_multiplier_basis_points);
                return (
                  <div key={t.id} className="tariff-card">
                    <span className="tariff-commodity">{t.commodity_id}</span>
                    <span className="tariff-rate">
                      {effectiveRate}d/ton-mile charged
                    </span>
                    {multiplier > 0 && (
                      <span className="small muted">
                        base {baseD}d × {multiplier / 10000}×
                      </span>
                    )}
                    <span className="small muted">value added {valueRate}d/ton-mile</span>
                  </div>
                );
              })}
            </div>
          </>
        )}

        {legs.length > 0 && (
          <>
            <h3 className="small" style={{ margin: 0, fontWeight: 600 }}>Transport Legs</h3>
            <div className="transport-grid">
              {legs.map((leg) => {
                const addedValue =
                  leg.labour_cost_pence + leg.means_of_transport_pence + leg.surplus_pence;
                return (
                  <div key={leg.id} className="leg-card">
                    <span className="leg-route">
                      {leg.origin_id} → {leg.destination_id}
                    </span>
                    <span className="leg-muted">{leg.commodity_id}</span>
                    <span className="leg-muted">
                      {(leg.distance_meters / 1609).toFixed(1)} miles ·{" "}
                      {(leg.weight_grams / 1_000_000).toFixed(2)} t
                    </span>
                    <span className="leg-added-value">
                      Added value: {penceStr(addedValue)}
                    </span>
                    {leg.delivered_value_pence > 0 && (
                      <span className="leg-muted">
                        Value {penceStr(leg.origin_value_pence)} at origin,{" "}
                        {penceStr(leg.delivered_value_pence)} delivered (carriage{" "}
                        {((addedValue / leg.origin_value_pence) * 100).toFixed(1)}%)
                      </span>
                    )}
                  </div>
                );
              })}
            </div>
          </>
        )}

        {tariffs.length === 0 && legs.length === 0 && (
          <p className="cost-empty">No transport data recorded.</p>
        )}
      </section>
    </div>
  );
}
