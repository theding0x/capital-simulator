import { useEffect, useState } from "react";
import { financeApi } from "../../api";
import type { FloatingCapital } from "../../types";
import "./Ch31MoneyRealCapitalII.css";

const SOURCES: { value: number; label: string }[] = [
  { value: 1, label: "1 — Simple transformation of idle money (inverse to accumulation)" },
  { value: 2, label: "2 — Conversion of capital/revenue (accompanies accumulation)" },
  { value: 3, label: "3 — Technique of banking (without accumulation)" },
  { value: 4, label: "4 — Surplus in the improvement (accompanies, not its cause)" },
];

function sourceLabel(source: number): string {
  return SOURCES.find((s) => s.value === source)?.label ?? `Source ${source}`;
}

function penceToPounds(pence: number): string {
  return `£${(pence / 100).toLocaleString("en-GB", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

// Mirror of (FloatingCapital).RelationToAccumulation() from the Go domain.
function relationToAccumulation(source: number): string {
  switch (source) {
    case 1:
      return "inverse to real accumulation — idle money transformed into loan capital swells when production stagnates";
    case 2:
      return "accompanies real accumulation — capital and revenue converted into money on the way to fresh investment";
    case 3:
      return "without real accumulation — the expansion of banking turns hoards and reserves into loan capital, which indicates no growth in productive capital";
    case 4:
      return "accompanies real accumulation without causing it — idle loan capital already being drawn into use as the improvement begins";
    default:
      return "unknown source";
  }
}

export function Ch31MoneyRealCapitalII() {
  const [records, setRecords] = useState<FloatingCapital[]>([]);
  const [listError, setListError] = useState<string | null>(null);

  // Velocity calculator state.
  const [velMoney, setVelMoney] = useState(2000);
  const [velTimes, setVelTimes] = useState(5);
  const [velPurchases, setVelPurchases] = useState(4);
  // Lending alone creates no loan capital: only claims, unless the money also
  // served as a means of purchase or payment between the loans.
  const velOk = velTimes >= 1 && velPurchases >= velTimes - 1;
  const loanCapitalCreated = velOk ? velMoney * velTimes : 0;

  // Floating-capital form state.
  const [name, setName] = useState("Ipswich farmers' surplus deposits");
  const [amount, setAmount] = useState(2_000_000);
  const [source, setSource] = useState(3);
  const [reserveSaving, setReserveSaving] = useState(50_000);
  const [reserveSavingDesc, setReserveSavingDesc] = useState("country-bank till economies");
  const [description, setDescription] = useState(
    "rural surplus rediscounted by Lombard Street bill-brokers to the manufacturing centres",
  );
  const [createError, setCreateError] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);

  async function refresh() {
    try {
      const items = await financeApi.listFloatingCapitals();
      setRecords(items);
    } catch (e) {
      setListError(String(e));
    }
  }

  useEffect(() => {
    refresh().catch(() => {});
  }, []);

  function validate(): boolean {
    if (amount < 0) {
      setFormError("Amount must be >= 0.");
      return false;
    }
    if (velTimes < 1) {
      setFormError("Times lent must be >= 1.");
      return false;
    }
    if (velPurchases < velTimes - 1) {
      setFormError("Lending alone creates no loan capital: intervening purchases must be >= times lent - 1.");
      return false;
    }
    if (reserveSaving < 0) {
      setFormError("Reserve saving must be >= 0.");
      return false;
    }
    setFormError(null);
    return true;
  }

  async function handleCreate() {
    if (!validate()) return;
    setCreateError(null);
    try {
      await financeApi.createFloatingCapital({
        name,
        amount,
        source,
        velocity_money_amount: velMoney,
        velocity_times_lent: velTimes,
        velocity_intervening_purchases: velPurchases,
        reserve_saving_amount: reserveSaving,
        reserve_saving_description: reserveSavingDesc,
        description,
      });
      await refresh();
    } catch (e) {
      setCreateError(String(e));
    }
  }

  const previewRelation = relationToAccumulation(source);

  return (
    <div className="v3-ch31">
      <section className="v3-ch31-intro">
        <p>
          Marx treats two transformations that yield{" "}
          <strong>loanable money-capital</strong>. The first is the{" "}
          <strong>simple transformation of money into loan capital</strong>, and it has
          several cases. Where industrial capital has fallen idle — money lying fallow
          after a crisis — it moves <em>inversely</em> to real accumulation: it swells
          precisely when production stagnates and capital cannot find productive
          employment. When the improvement begins the surplus is still there, but it
          &ldquo;accompanies&rdquo; the renewed expansion without being its cause.
        </p>
        <p>
          In the other case, the <strong>technique of banking</strong> alone turns
          former hoards and reserves into deposits, as with the farmers near Ipswich.
          Loan capital then grows <em>without</em> real accumulation: this &ldquo;does
          not indicate a growth in productive capital&rdquo; (Ch. 30).
        </p>
        <p>
          The second transformation is the <strong>transformation of capital or revenue into money</strong>{" "}
          that then becomes loan capital. This <em>accompanies</em> real accumulation:
          as the reproduction process expands, a growing stream of surplus-value and
          revenue is momentarily converted into money on its way to fresh investment,
          and a part of it is lent.
        </p>
        <p>
          <strong>Bill-brokers</strong> on <strong>Lombard Street</strong> redistribute
          the surplus deposits of agricultural districts — money idle in country banks
          — to the manufacturing centres by <strong>rediscounting</strong> bills. And
          the mass of loanable capital is <em>not</em> the quantity of currency: the
          same <strong>£20 lent five times over performs £100</strong> of loan-capital
          service. Velocity multiplies a fixed money mass into a far larger mass of
          loan capital.
        </p>
      </section>

      {/* Loan-capital velocity calculator */}
      <section className="v3-ch31-section" aria-label="Loan-capital velocity calculator">
        <h4>Loan-capital velocity: the same £20 lent five times = £100</h4>
        <p className="v3-ch31-subintro">
          A fixed stock of money, lent and re-lent, performs a multiple of itself as
          loan capital, provided it also served as a means of purchase or payment
          between the loans (at least times lent − 1 times). Otherwise there are only
          claims: five lendings of £20 without intervening purchases are five claims
          of £20, not a capital of £100.
        </p>
        <div className="v3-ch31-calc">
          <label>
            Money amount (pence)
            <input
              type="number"
              min={0}
              value={velMoney}
              onChange={(e) => setVelMoney(Number(e.target.value))}
            />
            <span className="v3-ch31-hint">{penceToPounds(velMoney)}</span>
          </label>
          <span className="v3-ch31-calc-op">×</span>
          <label>
            Times lent (&ge; 1)
            <input
              type="number"
              min={1}
              value={velTimes}
              onChange={(e) => setVelTimes(Number(e.target.value))}
            />
          </label>
          <label>
            Intervening purchases (&ge; times lent − 1)
            <input
              type="number"
              min={0}
              value={velPurchases}
              onChange={(e) => setVelPurchases(Number(e.target.value))}
            />
          </label>
          <span className="v3-ch31-calc-op">=</span>
          <div className="v3-ch31-calc-result">
            <span className="v3-ch31-calc-label">
              {velOk ? "Loan capital created" : "Claims only — no loan capital"}
            </span>
            <span className="v3-ch31-calc-val">
              {velOk ? penceToPounds(loanCapitalCreated) : penceToPounds(0)}
            </span>
          </div>
        </div>
      </section>

      {/* Exemplar cards */}
      <section className="v3-ch31-section" aria-label="Marx's exemplars">
        <h4>Marx's exemplars</h4>
        <div className="v3-ch31-exemplars">
          <div className="v3-ch31-exemplar">
            <div className="v3-ch31-exemplar-name">Ipswich farmers' surplus deposits</div>
            <div className="v3-ch31-exemplar-row">
              <span>Source</span>
              <span>Technique of banking (3)</span>
            </div>
            <div className="v3-ch31-exemplar-row">
              <span>Relation</span>
              <span>Without real accumulation</span>
            </div>
            <div className="v3-ch31-exemplar-note">
              The spread of banking turns farmers&apos; hoards into deposits, which
              gravitate to London and are lent there on bills. Marx: deposits near
              Ipswich increased four-fold; the stored amount is illustrative.
            </div>
          </div>
          <div className="v3-ch31-exemplar">
            <div className="v3-ch31-exemplar-name">Post-crisis idle industrial capital</div>
            <div className="v3-ch31-exemplar-row">
              <span>Source</span>
              <span>Simple transformation of money (1)</span>
            </div>
            <div className="v3-ch31-exemplar-row">
              <span>Relation</span>
              <span>Inverse to real accumulation</span>
            </div>
            <div className="v3-ch31-exemplar-note">
              Money lying fallow after a crisis, simply transformed into loan capital —
              it swells as production stagnates.
            </div>
          </div>
          <div className="v3-ch31-exemplar">
            <div className="v3-ch31-exemplar-name">Bank of England, 12 November 1857</div>
            <div className="v3-ch31-exemplar-row">
              <span>Entire reserve</span>
              <span>£580,751</span>
            </div>
            <div className="v3-ch31-exemplar-row">
              <span>Deposits</span>
              <span>£22,500,000</span>
            </div>
            <div className="v3-ch31-exemplar-note">
              The reserve is a small fraction of the deposits (about 2.6 per cent):
              the mass of loanable capital rests on claims, not on the metal.
            </div>
          </div>
        </div>
      </section>

      {/* Create form */}
      <section className="v3-ch31-section" aria-label="Record a parcel of floating capital">
        <h4>Record a parcel of floating capital</h4>
        <p className="v3-ch31-subintro">
          Record the amount, its source, the velocity that multiplies it into loan
          capital, and any economy in the circulation reserve. The relation-to-accumulation
          verdict below mirrors the server's classification.
        </p>
        <div className="v3-ch31-form">
          <label>
            Name
            <input value={name} onChange={(e) => setName(e.target.value)} />
          </label>
          <label>
            Amount (pence, &ge; 0)
            <input
              type="number"
              min={0}
              value={amount}
              onChange={(e) => setAmount(Number(e.target.value))}
            />
            <span className="v3-ch31-hint">{penceToPounds(amount)}</span>
          </label>
          <label>
            Source
            <select value={source} onChange={(e) => setSource(Number(e.target.value))}>
              {SOURCES.map((s) => (
                <option key={s.value} value={s.value}>
                  {s.label}
                </option>
              ))}
            </select>
          </label>
          <label>
            Circulation reserve saving (pence, &ge; 0)
            <input
              type="number"
              min={0}
              value={reserveSaving}
              onChange={(e) => setReserveSaving(Number(e.target.value))}
            />
            <span className="v3-ch31-hint">{penceToPounds(reserveSaving)}</span>
          </label>
          <label>
            Reserve-saving description
            <input value={reserveSavingDesc} onChange={(e) => setReserveSavingDesc(e.target.value)} />
          </label>
          <label>
            Description
            <input value={description} onChange={(e) => setDescription(e.target.value)} />
          </label>
        </div>
        <div className="v3-ch31-preview">
          Velocity: {penceToPounds(velMoney)} × {velTimes} = {penceToPounds(loanCapitalCreated)} of loan capital
        </div>
        <div className="v3-ch31-preview">Relation: {previewRelation}</div>
        {formError && <p className="v3-ch31-error">{formError}</p>}
        <button className="v3-ch31-btn" onClick={handleCreate}>
          Save parcel
        </button>
        {createError && <p className="v3-ch31-error">{createError}</p>}
      </section>

      {/* Stored records */}
      <section className="v3-ch31-section" aria-label="Stored floating-capital parcels">
        <h4>Stored parcels</h4>
        {listError && <p className="v3-ch31-error">{listError}</p>}
        <div className="v3-ch31-cards">
          {records.length === 0 && (
            <p className="v3-ch31-subintro">No parcels stored yet.</p>
          )}
          {records.map((f) => (
            <div className="v3-ch31-card" key={f.id}>
              <div className="v3-ch31-card-name">{f.name}</div>
              <div className="v3-ch31-card-rows">
                <div className="v3-ch31-card-row">
                  <span>Amount</span>
                  <span>{penceToPounds(f.amount)}</span>
                </div>
                <div className="v3-ch31-card-row">
                  <span>Source</span>
                  <span>{sourceLabel(f.source)}</span>
                </div>
                <div className="v3-ch31-card-row">
                  <span>Velocity</span>
                  <span>
                    {penceToPounds(f.loan_capital_velocity.money_amount)} ×{" "}
                    {f.loan_capital_velocity.times_lent} (
                    {f.loan_capital_velocity.intervening_purchases} purchases) ={" "}
                    {penceToPounds(f.loan_capital_velocity.loan_capital_created)}
                  </span>
                </div>
                <div className="v3-ch31-card-row">
                  <span>Reserve saving</span>
                  <span>{penceToPounds(f.circulation_reserve_saving.amount)}</span>
                </div>
              </div>
              <div className="v3-ch31-verdict">{relationToAccumulation(f.source)}</div>
              {f.description && <div className="v3-ch31-desc">{f.description}</div>}
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
