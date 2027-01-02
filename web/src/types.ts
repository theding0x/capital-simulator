// TypeScript shapes that mirror the Go structs in commodity-service.
// Keep these in sync with services/commodity-service/internal/commodity/*.go.

export interface ConcreteLabour {
  kind: string;
  description?: string;
}

export interface UseValue {
  description: string;
  unit: string;
}

export interface Commodity {
  id: string;
  name: string;
  use_value: UseValue;
  concrete_labour: ConcreteLabour;
  snlt_per_unit: number; // labour-minutes per unit
  created_at: string;
  updated_at: string;
}

export interface ValueResponse {
  commodity: Commodity;
  quantity: number;
  value: number; // labour-minutes
  value_hours: number;
}

export interface ExchangeRatio {
  base: Commodity;
  quote: Commodity;
  base_qty: number;
  quote_qty: number;
  common_value: number;
}

export interface SimpleForm {
  relative: Commodity;
  equivalent: Commodity;
  relative_qty: number;
  equivalent_qty: number;
  common_value: number;
}

export interface LabourRelation {
  counterpart: Commodity;
  counterpart_qty: number;
  labour_time: number;
}

export interface SocialRelations {
  subject: Commodity;
  labour_per_unit: number;
  concrete_labour: ConcreteLabour;
  labour_relations: LabourRelation[];
  note: string;
}

// --- market-service types (Ch. 2: Exchange) ---------------------------------

export interface Owner {
  id: string;
  name: string;
  created_at: string;
  updated_at: string;
}

export interface Offer {
  id: string;
  owner_id: string;
  commodity_id: string;
  quantity: number;
  seeks_kind: string;
  seeks_commodity_id?: string;
  created_at: string;
}

export interface Exchange {
  id: string;
  giver_id: string;
  receiver_id: string;
  giver_commodity_id: string;
  giver_qty: number;
  receiver_commodity_id: string;
  receiver_qty: number;
  realised_value: number; // labour-minutes
  giver_transport_leg_id?: string; // the carriage the goods sold went through
  created_at: string;
}

export interface UniversalEquivalent {
  commodity_id: string;
  set_at: string;
}

export interface MoneyCommodity {
  commodity_id: string;
  created_at: string;
}

export interface Price {
  commodity_id: string;
  money_commodity_id: string;
  amount: number;
  updated_at: string;
}

export interface CreateOwnerInput {
  name: string;
}

export interface CreateOfferInput {
  owner_id: string;
  commodity_id: string;
  quantity: number;
  seeks_kind: string;
  seeks_commodity_id?: string;
}

export interface CreateExchangeInput {
  giver_transport_leg_id?: string;
  giver_id: string;
  receiver_id: string;
  giver_commodity_id: string;
  giver_qty: number;
  receiver_commodity_id: string;
  receiver_qty: number;
  // Optional. The service derives each side's labour-minute value from
  // commodity-service (SNLT × qty) and rejects non-equivalents (#521); a
  // supplied value must agree with the derived one (#559 R-9ae730).
  giver_value?: number;
  receiver_value?: number;
  // Optional; defaults to the common value of both sides.
  realised_value?: number;
}

export interface ComputePriceInput {
  commodity_id: string;
  money_commodity_id: string;
  commodity_snlt?: number; // omitted: derived by the server; a stated one must agree
  money_snlt?: number; // as above
  unit_qty: number;
}

export interface CreateCommodityInput {
  name: string;
  use_value: UseValue;
  concrete_labour: ConcreteLabour;
  snlt_per_unit: number;
}

export interface UpdateCommodityInput {
  name?: string;
  use_value_description?: string;
  use_value_unit?: string;
  concrete_labour_kind?: string;
  concrete_labour_description?: string;
  snlt_per_unit?: number;
}

// --- market-service types (Ch. 3: Money) ------------------------------------

export interface CircuitLeg {
  kind: string;
  commodity_id: string;
  money_id: string;
  owner_id: string;
  // Labour-minutes the leg moves (W of the commodity).
  value: number;
  // Money the leg is realised at, canonical pre-decimal pence (240 to the £).
  // Omitted or 0 = unpriced. Never a value magnitude (#559 R-7ef4db).
  price_pence?: number;
}

export interface Circuit {
  id: string;
  sale_leg: CircuitLeg;
  purchase_leg: CircuitLeg;
  created_at: string;
}

// agent-service (Ch. 4: coordinated multi-agent exchange settlement, #216).
// One closed leg landed on an owner's circuit by a market exchange — distinct
// from the market C-M-C CircuitLeg above. Value is a labour-minute magnitude.
export interface AgentCircuitLeg {
  id: string;
  agent_id: string;
  kind: "sale" | "purchase";
  counterparty_id: string;
  commodity_id: string;
  value_minutes: number;
  exchange_id: string;
  created_at: string;
}

export interface Hoard {
  id: string;
  owner_id: string;
  /** Canonical pence, 240 to the £ (Ch. 3 money magnitudes, R-9a2754). */
  amount: number;
  created_at: string;
}

export interface PaymentObligation {
  id: string;
  creditor_id: string;
  debtor_id: string;
  /** Canonical pence, 240 to the £ (Ch. 3 money magnitudes, R-9a2754). */
  amount: number;
  created_at: string;
  due_at: string;
  paid_at?: string;
}

export interface WorldMoneyTransfer {
  id: string;
  sender_id: string;
  receiver_id: string;
  gold_mg: number;
  created_at: string;
}

export interface CreateCircuitInput {
  sale_leg: CircuitLeg;
  purchase_leg: CircuitLeg;
}

export interface CreateHoardInput {
  owner_id: string;
  amount: number;
}

export interface CreatePaymentObligationInput {
  creditor_id: string;
  debtor_id: string;
  amount: number;
  due_at: string;
}

export interface CreateWorldMoneyTransferInput {
  sender_id: string;
  receiver_id: string;
  gold_mg: number;
}

// --- agent-service types (Ch. 4: The General Formula for Capital) -----------

export interface Agent {
  id: string;
  name: string;
  class: "capitalist" | "worker" | "miser" | "owner";
  money_balance: number; // decimal pence; divide by 100 for £. A capitalist's is read from their labour-capitalist record
  labour_minutes: number;
  hoarding: boolean;
  created_at: string;
  updated_at: string;
}

export interface CapitalCircuit {
  id: string;
  agent_id: string;
  m_advanced: number; // Pence
  commodity_id: string;
  m_returned: number; // Pence
  surplus_value: number; // Pence; = m_returned - m_advanced
  circuit_type: "C-M-C" | "M-C-M-prime";
  money_circuit_id?: string; // completed money circuit that supplied M and M′
  // none: M′ = M; unexplained: ΔM seen only in circulation; production: read
  // from a completed money circuit.
  surplus_origin: "none" | "unexplained" | "production";
  created_at: string;
}

export interface CreateAgentInput {
  name: string;
  class: "capitalist" | "worker" | "miser" | "owner";
  money_balance: number;
  labour_minutes?: number;
}

export interface UpdateAgentInput {
  name?: string;
  money_balance?: number;
  labour_minutes?: number;
}

export interface CreateAgentCircuitInput {
  m_advanced: number;
  commodity_id: string;
  m_returned: number;
  circuit_type: "C-M-C" | "M-C-M-prime";
  money_circuit_id?: string; // sources M and M′ (send 0 for both)
}

// --- agent-service types (Ch. 5: Contradictions in the General Formula) ----

export interface CircuitProof {
  m: number; // Pence
  commodity_id?: string;
  m_prime: number; // Pence
  surplus_value: number; // Pence
  origin: "equivalent" | "redistribution";
}

export interface ExchangeSimulation {
  a_before: number; // Pence
  b_before: number;
  a_after: number;
  b_after: number;
  origin: "equivalent" | "redistribution";
}

export interface ComputeCircuitInput {
  m: number;
  commodity_id?: string;
  m_prime: number;
}

export interface SimulateExchangeInput {
  a_value: number;
  b_value: number;
}

// --- agent-service types (Ch. 6: The Buying and Selling of Labour-Power) -----

export interface LabourPower {
  capacity_minutes_per_day: number; // labour-minutes
}

export interface SubsistenceItem {
  name: string;
  snlt_minutes: number; // labour-minutes
  essential: boolean;
}

export interface LabourWorker {
  id: string;
  kind: "worker";
  owns_labour_power: boolean;
  owns_commodities_to_sell: boolean;
  labour_power: LabourPower;
  labour_power_value_minutes: number; // LabourMinutes; daily reproduction cost
  // The means of subsistence the value comes from (Ch. 6 §5); always at
  // least one item (#526, R-486fd9).
  subsistence_basket: SubsistenceItem[];
  created_at: string;
  updated_at: string;
}

export interface LabourCapitalist {
  id: string;
  kind: "capitalist";
  money_capital: number; // labour-minutes (capital in value form)
  created_at: string;
  updated_at: string;
}

export interface LabourPowerOffering {
  id: string;
  owner_id: string;
  capacity_minutes_per_day: number; // labour-minutes
  contract_days: number;
  asking_wage: number; // labour-minutes
  created_at: string;
}

export interface LabourPowerPurchase {
  id: string;
  seller_id: string;
  buyer_id: string;
  wage_minutes: number; // labour-minutes per day
  // The seller's daily value of labour-power when sold (0 = not recorded),
  // and how the wage stands to it (#526).
  seller_value_minutes: number;
  exchange: "at_value" | "below_value" | "above_value" | "value_unknown";
  contract_days: number;
  // Daily labour-time of the labour-power bought, recorded at the sale.
  capacity_minutes_per_day: number;
  // The seller's Ch. 19 wage-form, when the purchase names one (#526).
  wage_form_id?: string;
  created_at: string;
}

export interface CreateLabourWorkerInput {
  owns_labour_power: boolean;
  owns_commodities_to_sell: boolean;
  capacity_minutes_per_day: number;
  labour_power_value_minutes?: number; // optional; derived from the basket, and refused if it contradicts it
  subsistence_basket: SubsistenceItem[]; // required, at least one item (#526, R-486fd9)
}

export interface CreateLabourCapitalistInput {
  money_capital: number;
}

export interface CreateLabourPowerOfferingInput {
  owner_id: string;
  capacity_minutes_per_day: number;
  contract_days: number;
  asking_wage: number;
}

export interface CreateLabourPowerPurchaseInput {
  seller_id: string;
  buyer_id: string;
  wage_minutes: number;
  contract_days: number;
  // Optional: the seller's wage-form; its daily pence must equal
  // wage_minutes at the MELT (1d. = 10 min). The purchase also spends
  // wage_minutes × contract_days of the buyer's money_capital (#526).
  wage_form_id?: string;
}

// --- agent-service types (Ch. 7: The Labour-Process and Valorization) --------

export interface RawMaterial {
  commodity_id: string;
  quantity: number;
  snlt_per_unit: number; // LabourMinutes per unit
}

export interface Instrument {
  commodity_id: string;
  wear_per_run: number; // LabourMinutes transferred per run
}

export interface MeansOfProduction {
  raw_materials: RawMaterial[];
  instruments: Instrument[];
}

export interface LabourProcess {
  id: string;
  worker_id: string;
  capitalist_id: string;
  means: MeansOfProduction;
  duration: number; // LabourMinutes
  necessary_labour_minutes: number;
  product_kind: string;
  product_quantity: number;
  created_at: string;
}

export interface Product {
  commodity_kind: string;
  quantity: number;
  total_value: number; // LabourMinutes
}

export interface ValorizationSummary {
  necessary_labour: number;
  surplus_labour: number;
  surplus_value: number;
  product_value: number;
}

export interface RunLabourProcessResult {
  labour_process: LabourProcess;
  product: Product;
  valorization: ValorizationSummary;
}

export interface RunLabourProcessInput {
  worker_id: string;
  capitalist_id: string;
  means_of_production: MeansOfProduction;
  duration_minutes: number;
  product_kind: string;
  product_quantity: number;
}

// --- commodity-service types (Ch. 8: Constant & Variable Capital) ------------

export interface ConstantCapitalInput {
  original_value?: number;      // LabourMinutes; omit with commodity_id
  kind: "instrument" | "raw_material" | "auxiliary";
  service_life_days: number;    // 0 = consumed wholly in one cycle
  commodity_id?: string;        // values original_value from the commodity
  quantity?: number;
}

export interface VariableCapitalInput {
  wage_value?: number;          // LabourMinutes — value of labour-power
  working_day: number;          // LabourMinutes — total hours worked
  labour_power_purchase_id?: string; // reads wage_value from the purchase
}

export interface ProductValue {
  constant: number;             // c: transferred value
  variable: number;             // v: reproduced value
  surplus: number;              // s: surplus-value
}

export interface CapitalCompositionResult {
  constant: number;
  variable: number;
  composition_ratio: number;    // c/v
}

export interface DecomposeCapitalInput {
  constant_capitals: ConstantCapitalInput[];
  variable_capital: VariableCapitalInput;
}

export interface DecomposeCapitalResult {
  product_value: ProductValue;
  capital_composition: CapitalCompositionResult;
  composition_ratio: number;
}

// --- commodity-service types (Ch. 9: Rate of Surplus-Value) ------------------

export interface ProductionAccount {
  id: string;
  constant: number;             // c (LabourMinutes)
  variable: number;             // v (LabourMinutes)
  surplus: number;              // s (LabourMinutes)
  created_at: string;
}

export interface ProductionAccountResult extends ProductionAccount {
  rate_of_surplus_value: number;    // s/v as float
  rate_of_surplus_value_bp: number; // s/v in basis points, half-up
  value_product: number;            // v + s (LabourMinutes)
  expanded_capital: number;         // c + v + s (LabourMinutes)
  surplus_produce_fraction: number; // s/v as float
}

export interface CreateProductionAccountInput {
  constant: number;
  variable: number;
  surplus: number;
}

export interface RateOfSurplusValueInput {
  surplus: number;
  variable: number;
}

export interface RateOfSurplusValueResult {
  rate: number;
  rate_basis_points: number;       // s/v rounded half-up; 10000 = 100%
  surplus: number;
  variable: number;
  value_product: number;
  surplus_produce_fraction: number;
}

// Ch. 9 §2 — parts of the product embodying c, v and s (POST /v1/product-parts).
export interface ProductPartsInput {
  constant: number;
  variable: number;
  surplus: number;
  total_product: number;
}

export interface ProductPartsResult {
  total_product: number;
  parts: {
    constant: number;
    variable: number;
    surplus: number;
  };
}

// Ch. 9 §3 — Senior's "last hour" (POST /v1/working-day-revision).
export interface WorkingDayRevisionInput {
  necessary_labour: number;        // minutes, held fixed
  working_day: number;             // minutes
}

export interface WorkingDayRevisionResult {
  working_day: number;
  necessary_labour: number;
  surplus_labour: number;
  rate: number;
  rate_basis_points: number;       // 10000 = 100%
}

// --- agent-service types (Ch. 10: The Working-Day) ---------------------------

export interface WorkingDay {
  id: string;
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
  created_at: string;
}

export interface WorkingDayResponse {
  working_day: WorkingDay;
  total_minutes: number;
  rate_of_surplus_value: number;
  exceeds_statutory?: boolean;
}

export interface ValidateWorkingDayResponse {
  total_minutes: number;
  rate_of_surplus_value: number;
  valid: boolean;
  error?: string;
}

export interface RelaySet {
  shift_kind: "day" | "night";
  working_day: WorkingDay;
  worker_ids: string[];
}

export interface RelaySchedule {
  id: string;
  sets: [RelaySet, RelaySet];
  created_at: string;
}

export interface CreateWorkingDayInput {
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
  statutory_limit_minutes?: number;
}

export interface ValidateWorkingDayInput {
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
  statutory_limit_minutes?: number;
}

export interface RelaySetInput {
  shift_kind: "day" | "night";
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
  worker_ids: string[];
}

export interface CreateRelayScheduleInput {
  sets: [RelaySetInput, RelaySetInput];
}

// --- simulation-engine types (Ch. 11: Rate and Mass of Surplus-Value) ---------

export interface SurplusValueRate {
  surplus_labour: number;   // LabourMinutes
  necessary_labour: number; // LabourMinutes
}

export interface SurplusValueSnapshot {
  rate: SurplusValueRate;
  variable_capital: number;
  worker_count?: number;     // omitted when worker-count formula not used
  mass: number;              // primary result
  mass_by_rate: number;      // formula I: (s/v) × V
  mass_by_workers?: number;  // omitted when worker-count formula not used
}

export interface ComputeMassInput {
  surplus_labour: number;
  necessary_labour: number;
  variable_capital?: number;
  labour_power_value?: number;
  worker_count?: number;
}

/** One capital divided into constant and variable parts [Ch.11 §3]. */
export interface ThirdLawCapitalInput {
  label: string;
  constant: number;
  variable: number;
}

/** POST /v1/surplus/third-law body: a common rate and the capitals it applies to. */
export interface ThirdLawInput {
  rate: { surplus_labour: number; necessary_labour: number };
  capitals: ThirdLawCapitalInput[];
}

/** What one capital produces: surplus s and new value v + s (c is not part of it). */
export interface ThirdLawCapital extends ThirdLawCapitalInput {
  surplus: number;
  new_value: number;
}

export interface ThirdLawResult {
  rate: SurplusValueRate;
  capitals: ThirdLawCapital[];
  total_variable: number;
  total_surplus: number;
  total_new_value: number;
}

export interface SurplusLimitsResponse {
  absolute_workday_limit: number; // always 1440
  minimum_capital?: number;
  labour_power_value?: number;
  worker_count?: number;
}

// --- simulation-engine types (Ch. 12: Relative Surplus-Value) ----------------

export interface ProductionWorkingDay {
  total: number;             // LabourMinutes
  necessary_labour: number;  // LabourMinutes
  surplus_labour: number;    // LabourMinutes
}

export interface ShortenWorkingDayResponse {
  working_day: ProductionWorkingDay;
  relative_surplus_value: number; // LabourMinutes delta (new SL − old SL)
}

export interface ProductionRateResult {
  rate: number;              // s/v as float
  surplus_labour: number;    // LabourMinutes (echoed)
  necessary_labour: number;  // LabourMinutes (echoed)
  rate_basis_points: number;
}

export interface ExtraSurplusValueResult {
  extra_surplus_value: number; // LabourMinutes total
  per_unit: number;            // LabourMinutes per article
  individual_value: number;
  social_value: number;
  quantity: number;
}

export interface RecordWorkingDayInput {
  total: number;
  labour_power_value: number;
}

export interface ShortenWorkingDayInput {
  total: number;
  necessary_labour: number;
  surplus_labour: number;
  new_labour_power_value: number;
}

export interface ExtraSurplusValueInput {
  individual_value: number;
  social_value: number;
  quantity: number;
}

// --- agent-service types (Ch. 13: Co-operation) ------------------------------

export interface CooperationMember {
  worker_id: string;
  supervisory: boolean;
  working_day_minutes: number;
}

export interface Supervisor {
  worker_id: string;
}

export interface Cooperation {
  id: string;
  name: string;
  capitalist_id: string;
  members: CooperationMember[];
  productive_power_factor: number;
  created_at: string;
  size: number;
  collective_working_day_minutes: number;
  average_social_labour_minutes: number;
  collective_power_factor: number;
  productivity_factor: number;
  cooperative_origin: string;
  supervisors: Supervisor[];
}

export interface CollectiveWorkingDayResult {
  cooperation_id: string;
  size: number;
  individual_working_day_minutes: number;
  collective_working_day_minutes: number;
  collective_power_factor: number;
  collective_output_use_value_units: number;
  cooperative_origin: string;
}

export interface AverageSocialLabourResult {
  cooperation_id: string;
  size: number;
  collective_working_day_minutes: number;
  average_social_labour_minutes: number;
  meets_burke_minimum_platoon: boolean;
}

export interface MinimumCapitalInput {
  worker_count: number;
  daily_wage_pence: number;
}

export interface MinimumCapitalResult {
  worker_count: number;
  daily_wage_pence: number;
  minimum_capital_pence: number;
}

/** One place of work: how many it accommodates and the value (labour-minutes)
 *  its means of production transfer to a period's product [Ch.13 §1]. */
export interface CommonUseWorkplace {
  workers: number;
  means_value: number;
}

/** POST /v1/cooperations/common-use-economy body: the same labourers in
 *  `isolated_count` small workplaces against one large one. */
export interface CommonUseEconomyInput {
  isolated: CommonUseWorkplace;
  isolated_count: number;
  common: CommonUseWorkplace;
}

/** The fall in constant capital. Totals are exact; the per-worker shares and
 *  `fall_basis_points` are half-up roundings, and `fall_per_worker` is the
 *  difference of the two rounded shares (so the three always agree). */
export interface CommonUseSaving {
  isolated_total: number;
  common_total: number;
  saving: number;
  isolated_per_worker: number;
  common_per_worker: number;
  fall_per_worker: number;
  fall_basis_points: number;
}

export interface CreateCooperationInput {
  name: string;
  capitalist_id: string;
  members: CooperationMember[];
}

// Ch. 14 — Division of Labour and Manufacture
export type ManufactureForm = "heterogeneous" | "serial";
export type ManufactureOrigin = "combination" | "splitting";
export type SkillLevel = "skilled" | "unskilled";

export interface DetailRole {
  name: string;
  skill_level: SkillLevel;
  output_rate_per_hour: number;
  head_count: number;
  tool_name: string;
}

export interface CollectiveLabourerSummary {
  roles: DetailRole[];
  total_workers: number;
  output_per_period_minutes: number;
  period_minutes: number;
  is_paralysed_if_absent_one: boolean;
}

export interface Manufacture {
  id: string;
  name: string;
  capitalist_id: string;
  form: ManufactureForm;
  origin: ManufactureOrigin;
  individual_working_day_minutes: number;
  roles: DetailRole[];
  created_at: string;
  total_workers: number;
  collective_labourer: CollectiveLabourerSummary;
  hierarchy: DetailRole[];
  productive_power_factor: number;
  productivity_factor: number;
  productive_power_minutes: number;
  cooperation_baseline_minutes: number;
}

export interface CreateManufactureInput {
  name: string;
  capitalist_id: string;
  form: ManufactureForm;
  origin: ManufactureOrigin;
  individual_working_day_minutes: number;
  roles: DetailRole[];
  /** Observed gain (>= 1); omit for none recorded. */
  productive_power_factor?: number;
}

export interface ProportionalGroupSizeResult {
  manufacture_id: string;
  target_output_rate: number;
  headcounts: Record<string, number>;
}

export interface ManufactureMinimumCapitalResult {
  manufacture_id: string;
  raw_material_cost_factor: number;
  minimum_capital_pence: number;
  cooperation_baseline_pence: number;
}

// Ch. 15 — Machinery and Modern Industry
export type PrimeMoverKind = "steam" | "water" | "electric" | "animal";

export interface PrimeMover {
  kind: PrimeMoverKind;
  horsepower: number;
}

export interface Machine {
  id: string;
  name: string;
  motor_mechanism: string;
  transmitting_mechanism: string;
  working_tool: string;
  machine_value: number;
  lifespan_days: number;
  productive_power: number;
  hand_labour_per_unit: number;
  accumulated_wear: number;
  accumulated_depreciation: number;
  daily_wear_and_tear: number;
  value_transferred_per_unit: number;
  daily_labour_displaced: number;
  created_at?: string;
}

export interface CreateMachineInput {
  name: string;
  motor_mechanism?: string;
  transmitting_mechanism?: string;
  working_tool?: string;
  machine_value: number;
  lifespan_days: number;
  productive_power: number;
  hand_labour_per_unit?: number;
}

export interface MachineEntryInput {
  id?: string;
  name?: string;
  motor_mechanism?: string;
  transmitting_mechanism?: string;
  working_tool?: string;
  machine_value?: number;
  lifespan_days?: number;
  productive_power?: number;
  hand_labour_per_unit?: number;
}

export interface CreateFactoryInput {
  name: string;
  prime_mover: PrimeMover;
  machines: MachineEntryInput[];
  intensity_factor?: number;
}

export interface Factory {
  id: string;
  name: string;
  prime_mover: PrimeMover;
  machines: Machine[];
  tick_count: number;
  intensity_factor: number;
  total_productive_power: number;
  daily_value_transfer: number;
  attendants: number;
  living_labour_per_attendant: number;
  necessary_labour_per_attendant: number;
  living_labour: number;
  variable_capital: number;
  surplus_value: number;
  productivity_factor: number;
  created_at?: string;
}

export interface FactoryTick {
  factory_id: string;
  sequence: number;
  value_transferred: number;
  units_produced: number;
  hand_labour_saved: number;
  occurred_at: string;
}

export interface MachineWearResponse {
  id: string;
  accumulated_wear: number;
  accumulated_depreciation: number;
  remaining_value: number;
}

export interface FactoryTickResult {
  factory: Factory;
  tick: FactoryTick;
  value_transferred: number;
  units_produced: number;
  hand_labour_saved: number;
}

// Ch. 16 — Absolute and Relative Surplus-Value.
export type SurplusValueOrigin = "absolute" | "relative";

export interface SurplusValueShape {
  labour_minutes: number;
  origin: SurplusValueOrigin;
}

export interface AbsoluteSurplusValueInput {
  working_day_minutes: number;
  necessary_labour_minutes: number;
  extension_minutes: number;
}

export interface AbsoluteSurplusValueResult {
  old_working_day: ProductionWorkingDayShape;
  new_working_day: ProductionWorkingDayShape;
  absolute_surplus_value: SurplusValueShape;
}

export interface RelativeSurplusValueInput {
  working_day_minutes: number;
  necessary_labour_minutes: number;
  productivity_factor: number;
}

export interface RelativeSurplusValueResult {
  old_working_day: ProductionWorkingDayShape;
  new_working_day: ProductionWorkingDayShape;
  relative_surplus_value: SurplusValueShape;
}

// Response of GET /v1/surplus-value/rate. Its magnitudes are value in
// labour-minutes; convert £ at pkg/money's MELT (£1 = 2,400) if the minute
// magnitudes matter. The rates themselves are scale-free.
export interface SurplusValueRateResult {
  surplus_labour_minutes: number;
  necessary_labour_minutes: number;
  surplus_value_minutes: number;
  total_capital_advanced: number;
  rate_of_surplus_value: number;
  rate_of_surplus_value_bp: number;
  rate_of_profit: number;
  mill_critique_holds: boolean;
}

// Ch. 17 — Changes of magnitude in price of labour-power and surplus-value
export interface LabourScenarioInput {
  working_day_minutes: number;
  necessary_labour_minutes: number;
  intensity_factor: number;
  productivity_factor: number;
  // Optional Ch. 25 reserve-army overlay; omit (or leave zero) for full employment.
  reserve_army_magnitude?: number;
  reserve_army_workforce_total?: number;
}

export interface LabourScenarioResult {
  daily_value_minutes: number;
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
  labour_power_value_minutes: number;
  rate_of_surplus_value: number;
  law_constant_daily_value: boolean;
  // Present only when a reserve-army overlay was supplied. compressed_wage_minutes
  // is the value of labour-power after the reserve army's downward pull.
  reserve_army_pressure_bp?: number;
  compressed_wage_minutes?: number;
}

/** One scenario as POST /v1/labour-scenarios/compare takes it: the four fields
 *  of LabourScenarioInput, all required. The compare endpoint has no reserve-army
 *  overlay (a reserve-army field is an unknown-field 400), and, unlike
 *  /v1/labour-scenarios, a factor of 0 is a 400 rather than defaulting to 1. */
export type LabourScenarioCore = Pick<
  LabourScenarioInput,
  | "working_day_minutes"
  | "necessary_labour_minutes"
  | "intensity_factor"
  | "productivity_factor"
>;

/** POST /v1/labour-scenarios/compare body: two scenarios, nothing stored. */
export interface LabourScenarioCompareInput {
  before: LabourScenarioCore;
  after: LabourScenarioCore;
}

/** The input magnitudes that can differ between two scenarios [Ch.17 §§1-4].
 *  A baseline necessary-labour change is reported as "productivity" (§1 law 3,
 *  §4A: the value of labour-power moves only through productiveness). */
export type ChangeDriver = "productivity" | "intensity" | "working_day";

/** The magnitudes a change reaches. */
export type ChangeEffect = "value_created" | "labour_power_value" | "surplus_value";

/** The five magnitudes of one scenario (the reserve-army fields are never
 *  populated on the compare endpoint, so they are not mirrored here). */
export interface LabourScenarioOutcome {
  daily_value_minutes: number;
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
  labour_power_value_minutes: number;
  rate_of_surplus_value: number;
}

/** Response of POST /v1/labour-scenarios/compare. Every delta is after minus
 *  before, in labour-minutes. `drivers` names the INPUTS that differ, not the
 *  outcomes that are non-zero (rounding can zero a delta of a driver that
 *  moved). `chain` is the order of dependence between the magnitudes (stages,
 *  in order; effects within a stage have no order between them); it is empty,
 *  never null, when no driver moved or when two or more did. */
export interface ChangeAttribution {
  drivers: ChangeDriver[];
  chain: ChangeEffect[][];
  daily_value_delta_minutes: number;
  labour_power_delta_minutes: number;
  surplus_delta_minutes: number;
  /** True when baseline necessary labour differs (reported as productivity). */
  necessary_labour_baseline_changed: boolean;
  /** True when working_day is a driver: Marx's §3 law 3 route (extra wear and
   *  tear moving the value of labour-power) is not modelled. */
  wear_and_tear_not_modelled: boolean;
  before: LabourScenarioOutcome;
  after: LabourScenarioOutcome;
}

// Ch. 18 — Various Formula for the Rate of Surplus-Value
export interface RatesOfSurplusValueInput {
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
}

export interface RatesOfSurplusValueResult {
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
  working_day_minutes: number;
  formula_i: number;
  formula_ii: number;
  formula_iii: number;
  formula_i_bp: number;
  formula_ii_bp: number;
  formula_iii_bp: number;
  formula_ii_note: string;
}

// Part IV bridge — Ch.13/14/15 productivity → Ch.12 relative surplus-value.
export type ProductivitySource = "cooperation" | "manufacture" | "factory";

// How far a productivity gain reaches (Ch. 12): one firm's gain is temporary
// extra surplus-value; only a wage-goods-branch change lowers LPV.
export type ProductivityScope = "workplace" | "wage_goods_branch";

export interface RelativeSurplusInput {
  working_day_total: number;
  current_lpv: number;
  productivity_factor: number;
  scope?: ProductivityScope; // default "workplace"
  social_value?: number; // required for "workplace"
  quantity?: number; // required for "workplace"
}

export interface RelativeSurplusFromSourceInput {
  working_day_total: number;
  current_lpv: number;
  source: ProductivitySource;
  source_id: string;
  scope?: ProductivityScope; // default "workplace"
  social_value?: number; // required for "workplace"
  quantity?: number; // required for "workplace"
}

export interface ProductionWorkingDayShape {
  total: number;
  necessary_labour: number;
  surplus_labour: number;
}

export interface RelativeSurplusResult {
  productivity_factor: number;
  old_working_day: ProductionWorkingDayShape;
  new_working_day: ProductionWorkingDayShape;
  new_labour_power_value: number;
  relative_surplus_value: number;
  surplus_value?: SurplusValueShape; // "wage_goods_branch" only; origin "relative"
  scope: ProductivityScope;
  extra_surplus_value?: number; // "workplace" only
  source?: { source: ProductivitySource; id: string };
}

// Ch. 19 — The Transformation of the Value of Labour-Power into Wages

export interface WageLabourValue {
  daily_pence: number;
  necessary_minutes: number;
}

export interface Wage {
  daily_pence: number;
  working_day_minutes: number;
}

export interface WageAppearance {
  paid_minutes: number;
  unpaid_minutes: number;
}

export interface LabourDecomposition {
  paid_minutes: number;
  unpaid_minutes: number;
}

export interface WageForm {
  id: string;
  agent_id: string;
  wage: Wage;
  labour_power_value: WageLabourValue;
  created_at: string;
  /** Exact pence per hour as a fraction (#526, R-eed482). */
  hourly_wage: HourlyPriceOfLabour;
  appearance: WageAppearance;
  decomposition: LabourDecomposition;
}

export interface CreateWageFormInput {
  agent_id: string;
  daily_pence: number;
  working_day_minutes: number;
  lpv_daily_pence: number;
  necessary_minutes: number;
}

// Ch. 20 — Time-Wages

export interface HourlyPriceOfLabour {
  numerator: number;
  denominator: number;
  as_float: number;
}

export interface NominalWage {
  pence: number;
}

// Ch. 25 → Ch. 20: stateless nominal-wage compute with an optional reserve-army overlay.
export interface NominalWageComputeInput {
  daily_labour_power_value: number;
  working_day_minutes: number;
  minutes_employed?: number;
  overtime_hours?: number;
  overtime_rate_pence?: number;
  reserve_army_magnitude?: number;
  reserve_army_workforce_total?: number;
}

export interface NominalWageComputeResult {
  nominal_wage: NominalWage;
  ordinary_pay_exact: { numerator: number; denominator: number };
  reserve_army_pressure_bp?: number;
  compressed_wage_pence?: number;
}

export interface WorkingSession {
  id: string;
  agent_id: string;
  wage_form_id?: string;
  daily_labour_power_value: { pence: number };
  working_day_minutes: { minutes: number };
  minutes_employed: number;
  overtime_hours: { hours: number };
  overtime_rate_pence: { pence: number };
  wage_period: "daily" | "weekly";
  created_at: string;
  hourly_price: HourlyPriceOfLabour;
  ordinary_pay_exact: { numerator: number; denominator: number };
  nominal_wage: NominalWage;
}

export interface CreateWorkingSessionInput {
  agent_id: string;
  wage_form_id?: string;
  daily_labour_power_value?: number;
  working_day_minutes: number;
  minutes_employed?: number;
  overtime_hours: number;
  overtime_rate_pence: number;
  wage_period: "daily" | "weekly";
}

export interface ComputeHourlyPriceInput {
  daily_pence: number;
  working_day_minutes: number;
}

// --- Ch. 21: Piece-Wages ---
// Every piece-wage amount is in farthings (¼d.) (#526, R-5c0c83).

export interface PieceWage {
  id: string;
  agent_id: string;
  wage_form_id?: string;
  price_farthings: number;
  normal_output: number;
  implied_daily_wage: number;
  created_at: string;
}

export interface CreatePieceWageInput {
  wage_form_id?: string;
  price_farthings?: number;
  normal_output: number;
}

export interface SubContract {
  id: string;
  head_labourer_id: string;
  assistant_ids: string[];
  piece_rate_farthings: number;
  assistant_rate_farthings: number;
  created_at: string;
  spread: number;
}

export interface CreateSubContractInput {
  head_labourer_id: string;
  assistant_ids: string[];
  piece_rate_farthings: number;
  assistant_rate_farthings: number;
}

export interface ComputePiecePriceInput {
  daily_wage_farthings: number;
  day_value_product_farthings: number;
  normal_output: number;
  pieces_produced?: number;
  quality_outcome?: "accepted" | "rejected";
}

export interface ComputePiecePriceResult {
  piece_price: number;
  piece_value: number;
  actual_earnings: number;
}

// Ch. 21 (#219): one observation in the dynamic piece-price series. As factory
// productivity rises the daily wage holds constant and the price per piece falls
// in inverse proportion.
export interface PiecePricePoint {
  id: string;
  agent_id: string;
  sequence: number;
  productivity_factor: number;
  price_farthings: number;
  normal_output: number;
  // The day-wage held constant; the price per piece is exactly
  // daily_wage_farthings / normal_output (#597).
  daily_wage_farthings: number;
  occurred_at: string;
}

export interface RepricePieceWageInput {
  productivity_factor: number;
}

export interface RepricePieceWageResult {
  piece_wage: PieceWage;
  current: PiecePricePoint;
  appended: boolean;
  points: PiecePricePoint[];
}

// --- agent-service types (Ch. 22: National Differences of Wages) ---

export interface NationalIntensity {
  country_code: string;
  factor: number;
}

export interface DayWage {
  country_code: string;
  nominal_pence: number;
  working_day_minutes: number;
}

export interface StandardisedWage {
  country_code: string;
  amount: number;
}

export interface RelativeLabourPrice {
  country_code: string;
  ratio: number;
}

export interface SpindleRatio {
  country_code: string;
  spindles_per_worker: number;
}

export interface WageComparison {
  countries: string[];
  day_wages: DayWage[];
  standardised_wages: StandardisedWage[];
  relative_prices: RelativeLabourPrice[];
  spindle_ratios: SpindleRatio[];
}

export interface RegisterIntensityInput {
  country_code: string;
  factor: number;
}

export interface RegisterDayWageInput {
  country_code: string;
  nominal_pence: number;
  working_day_minutes: number;
}

// --- simulation-engine types (Ch. 23: Simple Reproduction) -------------------

export interface SimpleReproductionInput {
  constant_capital: number;
  variable_capital: number;
  surplus_rate: number;
  periods: number;
}

export interface ReproductionCycleItem {
  period: number;
  constant_capital: number;
  variable_capital: number;
  surplus_rate: number;
  surplus_total: number;
  revenue: number;
  accumulated: number;
}

export interface SimpleReproductionResult {
  constant_capital: number;
  variable_capital: number;
  surplus_rate: number;
  periods: number;
  cycles: ReproductionCycleItem[];
  repayment_period: number;
}

export interface RepaymentPeriodInput {
  capital: number;
  annual_revenue: number;
}

export interface RepaymentPeriodResult {
  capital: number;
  annual_revenue: number;
  repayment_period: number;
}

// --- simulation-engine types (Ch. 24: The Transformation of Surplus-Value into Capital) ---

export interface AccumulationPeriod {
  period: number;
  constant_capital: number;
  variable_capital: number;
  surplus_produced: number;
  new_constant: number;
  new_variable: number;
  revenue: number;
  /** the youngest layer of the capital: the original, then what it begot */
  layer_constant_capital: number;
  layer_variable_capital: number;
  layer_surplus: number;
}

export interface ExtendedReproductionInput {
  constant_capital: number;
  variable_capital: number;
  surplus_rate: number;
  accum_rate: number;
  composition_ratio: number;
  periods: number;
}

export interface ExtendedReproductionResult {
  constant_capital: number;
  variable_capital: number;
  surplus_rate: number;
  accum_rate: number;
  composition_ratio: number;
  periods: number;
  cycles: AccumulationPeriod[];
}

export interface SplitSurplusInput {
  surplus: number;
  accum_rate: number;
  composition_ratio: number;
}

export interface SplitSurplusResult {
  surplus: number;
  accum_rate: number;
  composition_ratio: number;
  new_constant: number;
  new_variable: number;
  revenue: number;
}

// --- simulation-engine types (Ch. 25: The General Law of Capitalist Accumulation) ---

export interface OrganicCompositionInput {
  constant_capital: number;
  variable_capital: number;
}

export interface OrganicCompositionResult {
  constant_capital: number;
  variable_capital: number;
  ratio: number;
}

export interface LabourDemandInput {
  total_capital: number;
  organic_composition_ratio: number;
  wage_pence: number;
}

export interface LabourDemandResult {
  total_capital: number;
  organic_composition_ratio: number;
  wage_pence: number;
  workers: number;
}

/** Illustrative split of the reserve army into its three forms (Marx names
 *  the forms, Vol. I Ch. 25 §4, but gives no shares). Must sum to 10000 bp. */
export interface StrataShares {
  floating_bp: number;
  latent_bp: number;
  stagnant_bp: number;
}

export interface RelativeSurplusPopulation {
  floating: number;
  latent: number;
  stagnant: number;
}

export interface ReserveArmyInput {
  worker_supply: number;
  workers_demanded: number;
  strata_shares?: StrataShares;
}

export interface ReserveArmyResult {
  worker_supply: number;
  workers_demanded: number;
  reserve_army_size: number;
  relative_proportion: number;
  /** Present only when strata_shares was supplied. */
  strata?: RelativeSurplusPopulation;
}

export interface GeneralLawSnapshot {
  period: number;
  constant_capital: number;
  variable_capital: number;
  organic_composition: number;
  workers: number;
  worker_supply: number;
  reserve_army_size: number;
  relative_proportion: number;
  wage_pence: number;
}

export interface GeneralLawScenarioInput {
  name: string;
  constant_capital: number;
  variable_capital: number;
  surplus_rate: number;
  accumulation_rate: number;
  productivity_growth: number;
  wage_pence: number;
  worker_supply: number;
  /** population growth as a share of capital growth; omitted or 0 means 10000 */
  supply_growth_bp?: number;
  periods: number;
}

export interface GeneralLawScenarioResult {
  id: string;
  name: string;
  constant_capital: number;
  variable_capital: number;
  surplus_rate: number;
  accumulation_rate: number;
  productivity_growth: number;
  wage_pence: number;
  worker_supply: number;
  supply_growth_bp: number;
  periods: number;
  created_at: string;
  series: GeneralLawSnapshot[];
}

// --- simulation-engine (Ch. 26: The Secret of Primitive Accumulation) -------

export interface PrimitiveAccumulation {
  period: string;
  method: string;
  labourers_expropriated: number;
  capital_formed: number;
}

export interface HistoricalStageInput {
  name: string;
  description: string;
  primitive_accumulations: PrimitiveAccumulation[];
}

export interface HistoricalStage {
  id: string;
  name: string;
  description: string;
  primitive_accumulations: PrimitiveAccumulation[];
  total_capital_formed: number;
  total_labourers_expropriated: number;
  created_at: string;
}

export interface SeedScenarioInput {
  pre_capitalist_workers: number;
  composition_ratio: number;
  surplus_rate: number;
  periods: number;
  /** When positive, v = min(total, free proletarians x wage) replaces composition_ratio. */
  wage_pence?: number;
}

export interface SeedLabourMarket {
  wage_pence: number;
  supply: number;
  demand: number;
  reserve_army_size: number;
  relative_proportion: number;
}

export interface SeededCapitalStock {
  constant_capital: number;
  variable_capital: number;
}

export interface ProducerSeparation {
  pre_capitalist_workers: number;
  displaced_workers: number;
  free_proletarians: number;
}

export interface SeededReproductionCycle {
  period: number;
  capital: SeededCapitalStock;
  surplus_rate: number;
  fund: {
    total: number;
    revenue: number;
    accumulated: number;
  };
}

export interface SeedScenarioResult {
  stage_id: string;
  stage_name: string;
  seeded_capital: SeededCapitalStock;
  separation: ProducerSeparation;
  /** Present only when wage_pence was given. */
  labour_market?: SeedLabourMarket;
  genesis_capital_formed: number;
  genesis_reconciled: boolean;
  enclosure_displaced: number;
  surplus_rate: number;
  periods: number;
  cycles: SeededReproductionCycle[];
}

// Ch. 27 — Expropriation of the Agricultural Population

export interface EnclosureEventInput {
  historical_stage_id?: string;
  new_proletarians?: number;
  period: string;
  acres_enclosed: number;
  population_displaced: number;
  beneficiary: string;
}

export interface EnclosureEvent {
  id: string;
  historical_stage_id?: string;
  period: string;
  acres_enclosed: number;
  population_displaced: number;
  new_proletarians: number;
  beneficiary: string;
  created_at: string;
}

export interface ExpropriationEpisode {
  period: string;
  peasants_dispossessed: number;
  new_proletarians: number;
}

export interface EnclosureAcres {
  period: string;
  common_acres: number;
  private_acres: number;
}

export interface ExpropriationEpisodes {
  stage_id: string;
  stage_labourers_expropriated: number;
  episodes: ExpropriationEpisode[];
  transition: { episodes: ExpropriationEpisode[]; total_proletarians: number };
  enclosures: EnclosureAcres[];
  total_peasants_dispossessed: number;
  total_proletarians: number;
  total_acres_enclosed: number;
}

// Ch. 28 — Bloody Legislation Against the Expropriated

export interface WageStatuteInput {
  period: string;
  jurisdiction: string;
  max_wage_halfpence: number;
  min_wage_halfpence: number;
  enforcement_penalty: string;
}

export interface WageStatute {
  id: string;
  historical_stage_id: string;
  period: string;
  jurisdiction: string;
  max_wage_halfpence: number;
  min_wage_halfpence: number;
  enforcement_penalty: string;
  created_at: string;
}

export interface VagrancyLawInput {
  period: string;
  jurisdiction: string;
  punishment: string;
  target_population: string;
}

export interface VagrancyLaw {
  id: string;
  historical_stage_id: string;
  period: string;
  jurisdiction: string;
  punishment: string;
  target_population: string;
  created_at: string;
}

export interface StatutoryWage {
  acted_wage_halfpence: number;
  market_wage_halfpence: number;
  deviation: number;
}

export interface LabourDisciplineRegime {
  period: string;
  mechanisms: string[];
  wage_statutes: WageStatute[];
  vagrancy_laws: VagrancyLaw[];
}

// Ch. 29 — Genesis of the Capitalist Farmer

export type TenantForm = "bailiff" | "metayer" | "capitalist-farmer";

export interface FarmTenureInput {
  form: TenantForm;
  lease_period_years: number;
  rent_pence: number;
  capital_advanced_pence: number;
  revenue_pence: number;
  wage_costs_pence: number;
  /** Metayer: 1..9999 and rent = round(revenue x share / 10000). Capitalist farmer: 0. */
  landlord_share_bp: number;
}

export interface FarmingSurplus {
  revenue: number;
  nominal_rent: number;
  wage_costs: number;
  profit: number;
}

export interface FarmTenure {
  id: string;
  historical_stage_id: string;
  form: TenantForm;
  lease_period_years: number;
  rent_pence: number;
  capital_advanced_pence: number;
  revenue_pence: number;
  wage_costs_pence: number;
  landlord_share_bp: number;
  surplus: FarmingSurplus;
  created_at: string;
}

export interface RealRentInput {
  nominal_rent_pence: number;
  depreciation_factor: number;
  wage_costs_pence?: number;
}

export interface FarmersWindfall {
  rent_erosion: number;
  wage_erosion: number;
  total: number;
}

export interface RealRentResult {
  nominal_rent_pence: number;
  real_rent_pence: number;
  depreciation_factor: number;
  windfall: FarmersWindfall;
}

// Ch. 30 — Reaction of the Agricultural Revolution on Industry

export interface DomesticIndustryInput {
  name: string;
  households_engaged: number;
  annual_output_pence: number;
}

export interface DomesticIndustry {
  id: string;
  historical_stage_id: string;
  name: string;
  households_engaged: number;
  annual_output_pence: number;
  created_at: string;
}

export interface MarketFormationInput {
  name: string;
  households_engaged: number;
  annual_output_pence: number;
  /** Optional with historical_stage_id: defaults to min(stage free proletarians, households). */
  expropriated?: number;
  historical_stage_id?: string;
}

export interface MarketFormation {
  period: string;
  labourers_proletarianised: number;
  domestic_industry_destroyed: boolean;
  new_wage_labourers: number;
  market_size_pence: number;
  stage_free_proletarians?: number;
}

export interface HomeMarketSize {
  commoditised_output_pence: number;
  wage_labourers: number;
  households_engaged: number;
  expropriated_allocated: number;
}

// Ch. 31 — Genesis of the Industrial Capitalist

export interface CapitalOriginInput {
  source: string;
  amount_pence: number;
  period: string;
}

export interface CapitalOrigin {
  id: string;
  historical_stage_id: string;
  source: string;
  amount_pence: number;
  period: string;
  created_at: string;
}

export interface ColonialTransferInput {
  from: string;
  to: string;
  value_pence: number;
  method: string;
}

export interface ColonialTransfer {
  id: string;
  historical_stage_id: string;
  from: string;
  to: string;
  value_pence: number;
  method: string;
  created_at: string;
}

export interface NationalDebtInput {
  amount_pence: number;
  interest_rate_bps: number;
  creditor_class: string;
}

export interface NationalDebt {
  id: string;
  historical_stage_id: string;
  amount_pence: number;
  interest_rate_bps: number;
  creditor_class: string;
  created_at: string;
}

export interface ProtectionSystem {
  id: string;
  historical_stage_id: string;
  tariff_rate_bps: number;
  beneficiary: string;
  period_start: string;
  period_end: string;
  created_at: string;
}

export interface IndustrialCapitalGenesis {
  historical_stage_id: string;
  origins: CapitalOrigin[];
  colonial_transfers: ColonialTransfer[];
  national_debts: NationalDebt[];
  protection_systems: ProtectionSystem[];
  total_capital_formed_pence: number;
  stage_capital_formed_pence: number;
  unaccounted_pence: number;
  reconciled: boolean;
}

// Ch. 32 — The Historical Tendency of Capitalist Accumulation.

export interface Negation {
  stage: string;
  description: string;
}

export interface NegationOfNegationResponse {
  stages: Negation[];
  negation: Negation;
}

export interface CentralisationStep {
  step_index: number;
  firms_absorbed: number;
  capital_concentrated_pence: number;
}

export interface AccumulationTrajectory {
  id: string;
  name: string;
  initial_firms: number;
  initial_capital_pence: number;
  steps: CentralisationStep[];
  final_firms: number;
  final_capital_pence: number;
  reserve_army_size: number;
  created_at?: string;
  /** Echoes the stage the run was seeded from (stateless; not persisted). */
  historical_stage_id?: string;
}

export interface RunCentralisationInput {
  name?: string;
  firms: number;
  total_capital_pence: number;
  wage_labourers: number;
  steps: number;
  absorption_rate: number;
  capital_growth_rate: number;
  persist?: boolean;
  /** Supplies default capital and labourers; explicit non-zero values must match the stage. */
  historical_stage_id?: string;
  /** c/(c+v) at start and end; final defaults to initial (no labour released). */
  initial_organic_composition?: number;
  final_organic_composition?: number;
}

// Ch. 33 — The Modern Theory of Colonisation.

export interface ColonialLabourMarket {
  id: string;
  colony: string;
  free_labourers: number;
  annual_wage_pence: number;
  land_available: boolean;
  wakefield_scheme_applied: boolean;
  independence_years: number;
  surplus_labour_extractable: boolean;
  /** Zero where no scheme has stated it. */
  price_per_acre_pence: number;
  desired_acres: number;
  replacement_years: number;
  land_sales_completed: number;
  land_fund_pence: number;
  imported_labourers: number;
  created_at?: string;
}

export interface CreateColonialLabourMarketInput {
  colony: string;
  free_labourers: number;
  annual_wage_pence: number;
  land_available: boolean;
}

export interface SufficientPriceInput {
  price_per_acre_pence: number;
  desired_acres: number;
}

export interface RegulateColonialMarketInput {
  sufficient_price: SufficientPriceInput;
  /** Years until others follow to take a departing labourer's place; at least 1. */
  replacement_years: number;
}

export interface ComputeIndependenceInput {
  worker_id: string;
  sufficient_price: SufficientPriceInput;
  years_limit?: number;
}

export interface WageWorkerIndependence {
  worker_id: string;
  annual_savings_pence: number;
  years_worked: number;
  savings_pence: number;
  target_ransom_pence: number;
  became_landowner: boolean;
}

// Vol. II Ch. 2 — The Circuit of Productive Capital
export interface LatentMoneyCapital {
  productive_circuit_id: string;
  accumulated: number;
  threshold: number;
  is_armed: boolean;
}

export interface ReserveFund {
  productive_circuit_id: string;
  balance: number;
}

export interface RevenueCircuit {
  productive_circuit_id: string;
  amount: number;
  spent_at: string;
}

export interface CapitalisationStep {
  productive_circuit_id: string;
  amount_injected: number;
  delta_constant_pence: number;
  delta_variable_pence: number;
  occurred_at: string;
}

export interface ReserveDraw {
  productive_circuit_id: string;
  drawn_pence: number;
  reason: string;
  occurred_at: string;
}

// C' as the exit form of a productive circuit's P. C' = value_original +
// value_surplus; both on the legacy 100-pence-per-pound scale.
export interface ExitCommodityCapital {
  productive_circuit_id: string;
  value_original: number;
  value_surplus: number;
  // Living labour performed in P, in labour-minutes. value_surplus must be the
  // value it adds (24 minutes to the penny) less v (#581).
  living_labour_minutes: number;
}

// The C'—M' sale that closes a productive circuit. realised_pence must cover
// all of C'; the server rejects a smaller sale with a 422.
export interface ExitRealisation {
  productive_circuit_id: string;
  sold_at: string; // RFC3339
  realised_pence: number;
}

export interface ProductiveCircuit {
  id: string;
  agent_id?: string;
  constant_pence: number;
  variable_pence: number;
  total_advance: number;
  mode: string;
  min_capitalisation_increment_pence: number;
  latent_money_capital: LatentMoneyCapital;
  reserve_fund: ReserveFund;
  revenue_circuits: RevenueCircuit[];
  capitalisation_steps: CapitalisationStep[];
  reserve_draws: ReserveDraw[];
  exit_commodity?: ExitCommodityCapital;
  exit_realisation?: ExitRealisation;
  created_at?: string;
}

export interface RecordExitCommodityInput {
  value_original: number;
  value_surplus: number;
  living_labour_minutes: number;
}

export interface RecordRealisationInput {
  realised_pence: number;
  sold_at?: string; // RFC3339; the server defaults it to now
}

export interface CreateProductiveCircuitInput {
  agent_id?: string;
  constant_pence: number;
  variable_pence: number;
  mode: "simple" | "extended" | "mixed";
  min_capitalisation_increment_pence: number;
}

// Vol. II Ch. 3 — The Circuit of Commodity-Capital
export interface OpeningCommodityCapital {
  living_labour_minutes: number;
  constant_pence: number;
  variable_pence: number;
  surplus_pence: number;
  value_original_pence: number;
  total: number;
  pounds_total: number;
}

export interface CommodityAugmented {
  living_labour_minutes: number;
  commodity_circuit_id: string;
  constant_pence: number;
  variable_pence: number;
  surplus_pence: number;
  capitalised_pence: number;
  total: number;
  pounds_total: number;
  is_extended: boolean;
  closed_at: string;
}

export interface ValueComposition {
  constant_share: number;
  variable_share: number;
  surplus_share: number;
  total: number;
}

export interface SuccessivePartialSale {
  commodity_circuit_id: string;
  quantity: number;
  realised_pence: number;
  /** c/v/s of the value the tranche contains, fixed in P; total is that value. */
  decomposition: ValueComposition;
  /** realised_pence − decomposition.total: a transfer between buyer and seller, not surplus-value. */
  price_value_divergence: number;
  sold_at: string;
}

export interface MeansOfProductionSource {
  commodity_circuit_id: string;
  source_commodity_circuit_id?: string;
  source_kind: "producer_circuit" | "merchant_holding" | "import";
  /** Value of the additional means of production the source furnishes for accumulation (#559). */
  additional_means_pence: number;
}

export interface CommodityCircuit {
  id: string;
  agent_id?: string;
  initial: OpeningCommodityCapital;
  mode: "simple" | "extended" | "mixed";
  is_first_investment: boolean;
  social_capital_lens: boolean;
  partial_sales: SuccessivePartialSale[];
  mp_sources: MeansOfProductionSource[];
  terminal?: CommodityAugmented;
  realisation: CommodityRealisation;
  created_at: string;
}

// C′—M′ account derived server-side from the recorded partial sales (L-CM1).
// realised_money_pence == value_realised_pence + price_value_divergence_pence;
// the circuit can close only when wholly_realised.
export interface CommodityRealisation {
  commodity_value_pence: number;
  value_realised_pence: number;
  realised_money_pence: number;
  price_value_divergence_pence: number;
  quantity_sold: number;
  wholly_realised: boolean;
  equivalent_exchange: boolean;
}

// Vol. II Ch. 3: the fork of the realised M′, computed on demand by
// POST /v1/commodity-circuits/{id}/money-branching.
export interface MoneyBranching {
  commodity_circuit_id: string;
  realised_pence: number;
  reproduction_fund_pence: number;
  revenue_pence: number;
  capitalised_pence: number; // never above s
  price_transfer_pence: number; // fetched above c + v + s and not spent as revenue
}

export interface CreateCommodityCircuitInput {
  agent_id?: string;
  /** Labour performed in P; surplus_pence must equal minutes/24 - variable_pence. */
  living_labour_minutes: number;
  constant_pence: number;
  variable_pence: number;
  surplus_pence: number;
  pounds_total: number;
  mode: "simple" | "extended" | "mixed";
  is_first_investment?: boolean;
  social_capital_lens?: boolean;
}

export interface CommodityCircuitAggregate {
  circuit_count: number;
  closed_count: number;
  total_initial_pence: number;
  total_terminal_pence: number;
}

// Vol. II Ch. 1 — The Circuit of Money-Capital (M—C(Lp+Mp)…P…C'—M')

export type CircuitMoment = "M" | "M-C" | "P" | "C-prime" | "C-M-prime" | "M-prime";

export interface MoneyAdvance {
  amount: number;       // Pence
  agent_id?: string;
  advanced_at: string;  // RFC3339
}

export interface LabourLeg {
  amount: number;           // Pence
  labour_power_hours: number;
  // Set when the leg was sourced from agent-service's purchase of
  // labour-power: its id and the v it advanced, in labour-minutes (#526).
  labour_power_purchase_id?: string;
  variable_minutes?: number;
  // How the purchase stood to the value of labour-power (#597).
  exchange?: "at_value" | "below_value" | "above_value" | "value_unknown";
  seller_value_minutes?: number;
}

export interface MeansLeg {
  amount: number;             // Pence
  means_capacity_hours: number;
  // Set when c was sourced from commodity-service (#597).
  means_commodity_id?: string;
  means_quantity?: number;
  constant_minutes?: number;
}

export interface PurchasePhase {
  money_circuit_id: string;
  labour_leg: LabourLeg;
  means_leg: MeansLeg;
  total: number; // Pence
}

export interface ProductiveState {
  money_circuit_id: string;
  entered_at: string;    // RFC3339
  constant_pence: number;
  variable_pence: number;
  total_advance: number; // Pence
}

export interface MoneyCircuitCommodityCapital {
  money_circuit_id: string;
  commodity_id?: string;
  value_original: number; // Pence
  value_surplus: number;  // Pence
  total: number;          // Pence
}

export interface Realisation {
  money_circuit_id: string;
  sold_at: string;          // RFC3339
  /** Cumulative proceeds of the C′—M′ sales so far, in pence. */
  realised_pence: number;
  /** M′ − M: 0 until the circuit closes at M′ (not a loss before then). */
  surplus_realised: number; // Pence
  /** W(C′) less realised: value still held as commodity-capital. */
  unrealised_pence: number;
  /** True once cumulative proceeds equal W(C′) and the circuit is at M′. */
  closed: boolean;
}

export interface MoneyCircuit {
  id: string;
  advance: MoneyAdvance;
  moment: CircuitMoment;
  purchase?: PurchasePhase;
  productive?: ProductiveState;
  commodity?: MoneyCircuitCommodityCapital;
  realisation?: Realisation;
  created_at: string; // RFC3339
}

export interface CreateMoneyCircuitInput {
  amount: number;        // Pence
  agent_id?: string;
  advanced_at?: string;  // RFC3339 — omit to use server time
}

// Vol. II Ch. 5 — The Time of Circulation

export interface ProductionTime {
  labour_time_nanos: number;
  labour_interruption_nanos: number;
  latent_nanos: number;
  natural_process_nanos: number;
}

export interface CirculationTime {
  selling_time_nanos: number;
  buying_time_nanos: number;
}

export interface TurnoverTime {
  id: string;
  industrial_capital_id: string;
  production: ProductionTime;
  circulation: CirculationTime;
  circulation_open: boolean;
  created_at: string; // RFC3339
  updated_at: string; // RFC3339
}

export interface CreateTurnoverTimeInput {
  industrial_capital_id: string;
}

export type SellingOutcome = "sold" | "spoiled" | "partial" | "pending";

export interface SellingPhase {
  id: string;
  turnover_time_id: string;
  industrial_capital_id: string;
  commodity_circuit_id: string;
  commodity_id: string;
  // W(C′) of commodity_circuit_id in canonical pence, 240 per £1. market-service
  // takes it from simulation-engine (whose C′ totals are 100 per £1) and
  // converts it; a stated value must equal it (#559 R-c0d264, #564).
  commodity_value_pence: number;
  opened_at: string;      // RFC3339
  closed_at?: string;     // RFC3339
  outcome: SellingOutcome;
}

// ValueLoss — commodity-capital destroyed by spoilage before C—M (#524).
export interface ValueLoss {
  id: string;
  selling_phase_id: string;
  turnover_time_id: string;
  industrial_capital_id: string;
  commodity_id: string;
  value_lost_pence: number;
  surplus_realised_pence: number;
  elapsed_nanos: number;
  window_nanos: number;
  forced: boolean;
  recorded_at: string;    // RFC3339
}

export interface BuyingPhase {
  id: string;
  turnover_time_id: string;
  industrial_capital_id: string;
  money_circuit_id: string;
  opened_at: string;      // RFC3339
  closed_at?: string;     // RFC3339
  market_location: string;
}

export type NaturalProcessKind = "ripening" | "fermentation" | "tanning" | "drying" | "other";

export interface NaturalProcessSpan {
  id: string;
  turnover_time_id: string;
  industrial_capital_id: string;
  process: NaturalProcessKind;
  duration_nanos: number;
  started_at: string; // RFC3339
}

export interface LatentProductiveCapital {
  id: string;
  turnover_time_id: string;
  industrial_capital_id: string;
  pence: number;
  held_at: string;                // RFC3339
  entered_production_at?: string; // RFC3339
}

export interface Perishability {
  id: string;
  commodity_id: string;
  window_nanos: number;
}

export interface MarketSeparation {
  id: string;
  industrial_capital_id: string;
  selling_market_id: string;
  buying_market_id: string;
}

export interface ActiveFractionResponse {
  turnover_time_id: string;
  production_time_nanos: number;
  total_nanos: number;
  active_fraction_basis_points: number;
  /** The record in simulation-engine's whole minutes, and n against the
   *  named year (#526, R-824d76). */
  production_minutes: number;
  circulation_minutes: number;
  total_minutes: number;
  year_minutes: number;
  turnover_number_basis_points: number;
}

// Vol. II Ch. 4 — The Three Formulas of the Circuit

export type CapitalStage = "money" | "production" | "commodity";
export type IndustrialCapitalStatus = "active" | "halted";
export type EconomyMode = "natural" | "money" | "credit";
export type StageBlockReason = "unsold_commodity" | "missing_means_of_production" | "delayed_money_return";
export type ValueRevolutionAffecting = "means_of_production" | "labour_power" | "output";

export interface StageDistribution {
  id: string;
  industrial_capital_id: string;
  at: string;
  money_pence: number;
  production_pence: number;
  commodity_pence: number;
}

export interface StageBlock {
  id: string;
  industrial_capital_id: string;
  stage: CapitalStage;
  reason: StageBlockReason;
  opened_at: string;
  closed_at?: string;
}

export interface IndustrialCapital {
  id: string;
  agent_id?: string;
  money_circuit_id?: string;
  productive_circuit_id?: string;
  commodity_circuit_id?: string;
  total_pence: number;
  economy_mode: EconomyMode;
  stagnation_tolerance_ticks: number;
  status: IndustrialCapitalStatus;
  latest_distribution?: StageDistribution;
  open_blocks: StageBlock[];
  /** Recorded capital parts; present on a single-capital GET. */
  parts?: CapitalPart[];
  created_at: string;
  updated_at: string;
}

export interface CapitalPartMove {
  moved: CapitalPart;
  source?: CapitalPart;
  distribution?: StageDistribution;
}

// Vol. II Ch. 15 §§I-IV. Money is pence at 100 to the pound.
export interface CreateCirculationCapitalInput {
  label?: string;
  weekly_outlay_pence: number;
  weekly_variable_pence?: number;
  working_period_minutes: number;
  circulation_period_minutes: number;
  year_minutes?: number;
}

export interface CapitalPortion {
  pence: number;
  start_minute: number;
  turned_over_pence: number;
}

export interface WorkingPeriodRow {
  number: number;
  start_minute: number;
  end_minute: number;
  return_minute: number;
  released_pence: number;
}

export interface CirculationSchedule {
  capital_one_pence: number;
  additional_pence: number;
  total_pence: number;
  reduced_weekly_outlay_pence: number;
  released_pence: number;
  released_money_minimum_pence: number;
  annual_product_pence: number;
  annual_turned_over_pence: number;
  turnover_number_basis_points: number;
  portions: CapitalPortion[];
  rows: WorkingPeriodRow[];
}

export interface CirculationCapital {
  id: string;
  label: string;
  weekly_outlay_pence: number;
  weekly_variable_pence: number;
  working_period_minutes: number;
  circulation_period_minutes: number;
  year_minutes: number;
  created_at: string;
  schedule: CirculationSchedule;
}

export interface CirculationChange {
  circulation_period_minutes: number;
  old_total_pence: number;
  new_total_pence: number;
  set_free_pence: number;
  tied_up_pence: number;
}

export interface CapitalPart {
  id: string;
  industrial_capital_id: string;
  pence: number;
  stage: CapitalStage;
  entered_stage_at: string;
}

export interface ValueRevolutionEvent {
  id: string;
  industrial_capital_id: string;
  affecting: ValueRevolutionAffecting;
  direction_pence: number;
  occurred_at: string;
}

export interface MoneyCapitalSetFree {
  id: string;
  value_revolution_event_id: string;
  industrial_capital_id: string;
  amount_pence: number;
}

export interface MoneyCapitalTiedUp {
  id: string;
  value_revolution_event_id: string;
  industrial_capital_id: string;
  amount_pence: number;
}

export interface ValueRevolutionResult {
  event: ValueRevolutionEvent;
  set_free?: MoneyCapitalSetFree;
  tied_up?: MoneyCapitalTiedUp;
}

export interface MetamorphosisInterlock {
  id: string;
  buyer_industrial_capital_id: string;
  seller_industrial_capital_id: string;
  seller_mp_source_origin: string;
  pence: number;
  occurred_at: string;
}

export interface SupplyDemandImbalance {
  id: string;
  industrial_capital_id: string;
  period: string;
  demand_pence: number;
  supply_pence: number;
  excess_pence: number;
  /** The circuit the figures come from, over this many turnovers. */
  productive_circuit_id?: string;
  turnovers?: number;
}

export interface AggregateSupplyDemand {
  period: string;
  demand_pence: number;
  supply_pence: number;
  excess_pence: number;
}

export interface SinkingFund {
  id: string;
  industrial_capital_id: string;
  fixed_capital_pence: number;
  lifetime_years: number;
  annual_payment_pence: number;
  accumulated_pence: number;
  undepreciated_pence: number;
}

// Vol. II Ch. 6 — Costs of Circulation

export type CirculationCostKind =
  | "purchase_sale_time"
  | "book_keeping"
  | "money_as_faux_frais"
  | "supply_formation"
  | "commodity_supply"
  | "transportation";

// Vol. II Ch. 6 (#526, R-b33d3b): §I costs are deductions from surplus-value
// (value_preserving); §III transport adds value; §II storage enters price for
// a normal supply and is a loss in realisation for a stagnant one.
export type CostNature = "value_preserving" | "value_adding" | "price_adding" | "realisation_loss";

export interface CirculationCost {
  id: string;
  industrial_capital_id: string;
  kind: CirculationCostKind;
  nature: CostNature;
  pence: number;
  incurred_at: string;
  commodity_supply_id?: string; // storage kinds only; nature follows the supply
}

export interface CirculationCostList {
  items: CirculationCost[];
}

export interface CirculationAgent {
  id: string;
  industrial_capital_id: string;
  agent_id: string;
  role: string;
  wage_rate_pence: number;
  labour_minutes_necessary: number;
  labour_minutes_surplus: number;
}

export interface MoneyAsFauxFrais {
  id: string;
  industrial_capital_id: string;
  pence: number;
  annual_replacement_pence: number;
}

// Marx's three components of supply-formation costs (§II(b)): mass lost,
// quality lost, and the materialised and living labour of preservation
// (building + labour + preservation labour).
export interface StorageCost {
  id: string;
  commodity_supply_id: string;
  quantitative_loss_pence: number;
  qualitative_loss_pence: number;
  building_pence: number;
  labour_pence: number;
  preservation_labour_pence: number;
  nature?: CostNature; // the supply's: price_adding or realisation_loss
}

export interface CommoditySupply {
  id: string;
  industrial_capital_id: string;
  commodity_id: string;
  pence: number;
  held_since: string;
  is_voluntary: boolean;
  stage_block_id?: string; // involuntary supplies only: the Ch. 4 StageBlock
}

export interface TransportTariff {
  id: string;
  commodity_id: string;
  /** Hundredths of a penny per ton-mile (#526, R-fdde40). */
  base_centipence_per_ton_mile: number;
  fragility_multiplier_basis_points: number;
  breakage_risk_multiplier_basis_points: number;
}

export interface TransportLeg {
  id: string;
  commodity_id: string;
  quantity: number;
  origin_id: string;
  destination_id: string;
  distance_meters: number;
  weight_grams: number;
  volume_cubic_millimeters: number;
  labour_cost_pence: number;
  means_of_transport_pence: number;
  surplus_pence: number;
  // Value at the place of origin, and there plus the value added; 0 when
  // unknown (#597).
  origin_value_pence: number;
  delivered_value_pence: number;
}

export interface AggregateCirculationCostsResult {
  industrial_capital_id: string;
  period: string;
  total_faux_frais_pence: number;
  deduction_from_surplus_value_pence: number;
  price_addition_pence: number;
  total_transport_pence: number;
  surplus_value_pence?: number;
  net_surplus_value_pence?: number;
  items: CirculationCost[];
  storage_costs: StorageCost[];
}

export interface SystemFauxFraisResult {
  period: string;
  total_reserve_pence: number;
  total_annual_replacement_pence: number;
  items: MoneyAsFauxFrais[];
}

// Vol. II Ch. 7 — The Turnover Time and the Number of Turnovers
export type CircuitLens = "money" | "productive";

export interface Turnover {
  id: string;
  industrial_capital_id: string;
  lens: CircuitLens;
  turnover_time_minutes: number;
  cycles: string[];
}

export interface TurnoverCycle {
  id: string;
  turnover_id: string;
  started_at: string;
  ended_at: string;
  advance_pence: number;
  returned_pence: number;
  production_minutes: number;
  circulation_minutes: number;
  returned_form: "money" | "productive";
}

export interface TurnoverNumber {
  id: string;
  turnover_id: string;
  year_reference_minutes: number;
  turnover_time_minutes: number;
  basis_points: number;
}

// Vol. II Ch. 8 — Fixed Capital and Circulating Capital

export type CapitalKind = "fixed" | "circulating";
export type RoleInProcess =
  | "instrument_of_labour"
  | "raw_material"
  | "auxiliary_material"
  | "labour_power";
export type WearCause = "use" | "atmospheric" | "moral_depreciation";
export type WearModel = "linear" | "quadratic";
export type RepairKind = "running" | "large";
export type ReinvestmentKind = "intensive" | "extensive";

export interface CapitalComponent {
  id: string;
  industrial_capital_id: string;
  kind: CapitalKind;
  role: RoleInProcess;
  pence: number;
  entered_at: string;
  transfers_value_piecemeal?: boolean;
}

export interface FixedCapitalItem {
  id: string;
  capital_component_id: string;
  description: string;
  pence_purchased: number;
  service_life_minutes: number;
  wear_model: WearModel;
  purchased_at: string;
  retired_at?: string;
}

export interface FixedCapitalSubcomponent {
  id: string;
  fixed_capital_item_id: string;
  name: string;
  pence: number;
  service_life_minutes: number;
  wear_model: WearModel;
  last_replaced_at: string;
}

export interface WearAndTear {
  id: string;
  fixed_capital_item_id: string;
  pence: number;
  period_covered_minutes: number;
  calculated_at: string;
  cause: WearCause;
}

export interface SinkingFundForItem {
  id: string;
  fixed_capital_item_id: string;
  accumulated_pence: number;
  target_pence: number;
}

export interface Repair {
  id: string;
  fixed_capital_item_id: string;
  kind: RepairKind;
  pence: number;
  occurred_at: string;
  service_life_extension_minutes: number;
}

export interface CirculatingCycle {
  id: string;
  capital_component_id: string;
  started_at: string;
  ended_at: string;
  pence: number;
}

export interface SinkingFundReinvestment {
  id: string;
  fixed_capital_item_id: string;
  pence: number;
  kind: ReinvestmentKind;
  occurred_at: string;
}

// --- Vol. II Ch. 9 — The Aggregate Turnover of Advanced Capital --------------

export type TurnoverDifferenceKind = "real" | "apparent";

export type CrisisCyclePhase =
  | "depression"
  | "medium_activity"
  | "precipitancy"
  | "crisis";

export interface ComponentTurnoverContribution {
  id: string;
  aggregate_turnover_id: string;
  capital_component_id: string;
  kind: CapitalKind;
  advanced_pence: number;
  turnover_number_basis_points: number;
  annual_return_pence: number;
  difference_kind: TurnoverDifferenceKind;
}

export interface CrisisCyclePhaseRecord {
  id: string;
  lifetime_cycle_id: string;
  phase: CrisisCyclePhase;
  observed_at: string;
  notes?: string;
}

export interface LifetimeCycle {
  id: string;
  aggregate_turnover_id: string;
  duration_minutes: number;
  started_at: string;
  completed_cycles: number;
  crisis_phases?: CrisisCyclePhaseRecord[];
}

export interface AggregateTurnover {
  id: string;
  industrial_capital_id: string;
  lens: CircuitLens;
  advanced_total_pence: number;
  annual_turned_over_pence: number;
  aggregate_number_basis_points: number;
  contributions: ComponentTurnoverContribution[];
  lifetime_cycle?: LifetimeCycle;
  latest_crisis_phase?: CrisisCyclePhaseRecord;
}

// Vol. II Ch. 10–11 — Theories of Fixed and Circulating Capital:
// Physiocrats, Adam Smith, and Ricardo.

export type KnownEconomistError =
  // Ch. 10–11: fixed/circulating capital theories
  | "error_smith_conflation"
  | "error_smith_circulation_capital_conflation"
  | "error_smith_revenue_in_capital"
  | "error_ricardo_durability_collapse"
  | "error_ricardo_conflation"
  | "error_ricardo_fixed_capital_price_explanation"
  | "error_ricardo_material_capital_omitted"
  // Ch. 19: former presentations of reproduction
  | "error_quesnay_productive_sterile_division"
  | "error_smith_revenue_dogma"
  | "error_smith_value_product_confusion"
  | "error_smith_missing_constant_replacement"
  | "error_smith_labour_regress"
  | "error_ricardo_incomplete_reproduction";

export interface EconomistAttribution {
  id: string;
  concept: string;
  theorist: string;
  edition_year: number;
  anticipates: string;
  errors: KnownEconomistError[];
}

// Vol. II Ch. 12 — The Working Period
export type WorkingPeriodMode = "discrete" | "connected";
export type WorkingPeriodShorteningKind =
  | "cooperation"
  | "machinery"
  | "parallel_labour"
  | "bakewell_breeding";

export interface WorkingPeriodInterruption {
  id: string;
  working_period_id: string;
  interrupted_at: string;
  resumed_at?: string;
  deterioration_pence: number;
  waste_of_means_of_production_pence: number;
}

export interface WorkingPeriodShortening {
  id: string;
  working_period_id: string;
  kind: WorkingPeriodShorteningKind;
  old_working_day_count: number;
  new_working_day_count: number;
  additional_fixed_capital_pence: number;
  additional_labour_count: number;
  occurred_at: string;
}

export interface WorkingPeriodCreditFinancing {
  id: string;
  working_period_id: string;
  own_capital_pence: number;
  borrowed_capital_pence: number;
  mortgage_provider_id?: string;
  created_at: string;
}

export interface WorkingPeriod {
  id: string;
  industrial_capital_id: string;
  commodity_id: string;
  working_day_count: number;
  mode: WorkingPeriodMode;
  working_day_length_minutes: number;
  created_at: string;
  interruptions?: WorkingPeriodInterruption[];
  shortenings?: WorkingPeriodShortening[];
  credit_financing?: WorkingPeriodCreditFinancing;
  /** Discount on the realised price of a commodity delivered before its
   * natural working period is complete; 0 when not premature. */
  premature_delivery_discount_basis_points: number;
  /** Ch. 13 production span in days; 0 when the working-days are the whole span. */
  production_days_count: number;
}

export interface NaturalWorkingPeriodConstraint {
  id: string;
  commodity_id: string;
  min_working_days: number;
  reason: string;
  created_at: string;
}

export interface CreateWorkingPeriodInput {
  industrial_capital_id: string;
  commodity_id: string;
  working_day_count: number;
  mode: WorkingPeriodMode;
  working_day_length_minutes: number;
  production_days_count?: number;
}

export interface CreateWorkingPeriodInterruptionInput {
  deterioration_pence: number;
  waste_of_means_of_production_pence: number;
}

export interface CreateWorkingPeriodShorteningInput {
  kind: WorkingPeriodShorteningKind;
  old_working_day_count: number;
  new_working_day_count: number;
  additional_fixed_capital_pence: number;
  additional_labour_count: number;
}

export interface CreateWorkingPeriodCreditFinancingInput {
  own_capital_pence: number;
  borrowed_capital_pence: number;
  mortgage_provider_id?: string;
}

export interface CreateNaturalConstraintInput {
  commodity_id: string;
  min_working_days: number;
  reason: string;
}

// --- simulation-engine types (Vol. II Ch. 13: Time of Production) ----------

export interface ProductionLabourGap {
  id: string;
  working_period_id: string;
  production_time_nanos: number;
  labour_time_nanos: number;
  gap_nanos: number;
  created_at: string;
}

export interface NaturalProcessActivation {
  id: string;
  working_period_id: string;
  kind: string;
  started_at: string;
  ended_at?: string;
  requires_labour_maintenance: boolean;
}

export interface NaturalSubject {
  id: string;
  working_period_id: string;
  commodity_id: string;
  description: string;
  is_living: boolean;
  created_at: string;
}

export interface NaturalProcessIndustry {
  id: string;
  industry_name: string;
  typical_production_days_count: number;
  typical_labour_days_count: number;
  ratio_basis_points: number;
  created_at: string;
}

export interface CreateProductionLabourGapInput {
  production_time_nanos: number;
  labour_time_nanos: number;
  gap_nanos: number;
}

export interface CreateNaturalProcessActivationInput {
  kind: string;
  started_at: string;
  ended_at?: string;
  requires_labour_maintenance: boolean;
}

export interface CreateNaturalSubjectInput {
  commodity_id: string;
  description: string;
  is_living: boolean;
}

export interface CreateIndustryBenchmarkInput {
  industry_name: string;
  typical_production_days_count: number;
  typical_labour_days_count: number;
  ratio_basis_points: number;
}


// Vol. II Ch. 14 — The Time of Circulation (refined)

export type CirculationSpeedReason = "telegraph" | "steamship" | "telephone" | "railway" | "other";

export interface SellingPhaseDetailed {
  id: string;
  selling_phase_id: string;
  turnover_time_id: string;
  industrial_capital_id: string;
  market_id: string;
  market_distance_meters: number;
  /** Transit over the distance (#526, R-ee9ff6). */
  transit_minutes: number;
  communication_lag_minutes: number;
  buyer_search_minutes: number;
  bargaining_minutes: number;
  legal_settlement_minutes: number;
  total_minutes: number;
  created_at: string;
}

export interface BuyingPhaseDetailed {
  id: string;
  buying_phase_id: string;
  turnover_time_id: string;
  industrial_capital_id: string;
  market_id: string;
  market_distance_meters: number;
  /** Transit over the distance (#526, R-ee9ff6). */
  transit_minutes: number;
  communication_lag_minutes: number;
  supplier_search_minutes: number;
  order_processing_minutes: number;
  legal_settlement_minutes: number;
  total_minutes: number;
  created_at: string;
}

export interface DistanceLagRelation {
  id: string;
  market_id: string;
  distance_meters: number;
  lag_minutes_per_km: number;
  /** Also the moment the rate comes into force. */
  created_at: string;
  /** Set when a speed improvement replaced the rate (#526, R-f03bc3). */
  superseded_at?: string;
}

export interface CirculationSpeedImprovement {
  id: string;
  market_id: string;
  old_lag_minutes_per_km: number;
  new_lag_minutes_per_km: number;
  reason: CirculationSpeedReason;
  effective_at: string;
  created_at: string;
}

export interface AnnualSurplusPenalty {
  id?: string;
  industrial_capital_id: string;
  period: string;
  ideal_annual_rate_basis_points: number;
  actual_annual_rate_basis_points: number;
  penalty_basis_points: number;
}

export interface CreateSellingPhaseDetailedInput {
  selling_phase_id: string;
  industrial_capital_id: string;
  market_id: string;
  market_distance_meters: number;
  /** Transit over the distance (#526, R-ee9ff6). */
  transit_minutes: number;
  communication_lag_minutes: number;
  buyer_search_minutes: number;
  bargaining_minutes: number;
  legal_settlement_minutes: number;
  /** Optional: the server derives it from the closed parent phase and
   *  refuses a value that disagrees (#526, R-9a6534). */
  total_minutes?: number;
  distance_lag_relation_id?: string;
}

export interface CreateDistanceLagRelationInput {
  market_id: string;
  distance_meters: number;
  lag_minutes_per_km: number;
  /** Optional RFC3339 date the rate came into force; default now. */
  effective_at?: string;
}

export interface CreateCirculationSpeedImprovementInput {
  market_id: string;
  old_lag_minutes_per_km: number;
  new_lag_minutes_per_km: number;
  reason: CirculationSpeedReason;
  effective_at: string;
}

/** POST /v1/circulation-speed-improvements response: the improvement with
 *  the relations it closed and those that replace them (#526, R-f03bc3). */
export interface SpeedImprovementApplied {
  improvement: CirculationSpeedImprovement;
  superseded: DistanceLagRelation[];
  created: DistanceLagRelation[];
}

/** Ch. 14: the money-capital held for M—C (#526, R-87a02c). Money in pence. */
export interface MoneyCapitalAdvanceInput {
  wages_pence_per_day: number;
  materials_pence_per_day: number;
  wage_interval_days: number;
  supply_renewal_days: number;
  return_days: number;
}

export interface MoneyCapitalAdvanceResult {
  wage_fund_pence: number;
  material_reserve_pence: number;
  money_capital_held_pence: number;
  advance_against_return_pence: number;
  total_advance_pence: number;
}

export type MoneyCapitalChangeKind = "set_free" | "tied_up" | "unchanged";

export interface CirculationSpeedEffectInput {
  old_lag_minutes_per_km: number;
  new_lag_minutes_per_km: number;
  distance_meters: number;
  outlay_pence_per_day: number;
}

export interface MoneyCapitalChange {
  kind: MoneyCapitalChangeKind;
  /** Over both legs; negative when circulation is faster. */
  circulation_minutes_change: number;
  amount_pence: number;
}

// ── Vol. II Ch. 15 — The Effects of a Change of Prices ──────────────────────

export interface ValueRevolutionEventV2 {
  id: string;
  industrial_capital_id: string;
  affecting: ValueRevolutionAffecting;
  direction_pence: number;
  occurred_at: string;
  basis_points_change: number;
  revalued_capital_pence: number;
}

export interface RevaluedCapital {
  id: string;
  value_revolution_event_id: string;
  industrial_capital_id: string;
  old_advance_pence: number;
  new_advance_pence: number;
  delta_pence: number;
}

export interface RealisedValueDelta {
  id: string;
  value_revolution_event_id: string;
  industrial_capital_id: string;
  expected_realisation_pence: number;
  actual_realisation_pence: number;
  delta_pence: number;
}

export interface InventoryRevaluation {
  id: string;
  industrial_capital_id: string;
  commodity_id: string;
  quantity_held: number;
  old_unit_pence: number;
  new_unit_pence: number;
  delta_pence: number;
  occurred_at?: string;
}

export interface SpeculativeHold {
  id: string;
  industrial_capital_id: string;
  commodity_id: string;
  held_since: string;
  anticipated_direction: number;
}

export interface PriceCaseRecord {
  value_revolution_event_id: string;
  fall_case?: string;
  rise_case?: string;
}

export interface PriceRevolutionRecord {
  event: ValueRevolutionEventV2;
  revalued_capital?: RevaluedCapital;
  realised_delta?: RealisedValueDelta;
  set_free?: MoneyCapitalSetFree;
  tied_up?: MoneyCapitalTiedUp;
  inventory_revaluations: InventoryRevaluation[];
  fall_case?: string;
  rise_case?: string;
}

export interface CompoundCapitalAdjustment {
  id: string;
  industrial_capital_id: string;
  period: string;
  revaluation_delta_pence: number;
  realisation_delta_pence: number;
  inventory_delta_pence: number;
  net_effect_pence: number;
}

export interface CreatePriceRevolutionInput {
  industrial_capital_id: string;
  affecting: ValueRevolutionAffecting;
  direction_pence: number;
  occurred_at?: string;
  basis_points_change: number;
  old_advance_pence?: number;
  affected_advance_pence?: number;
  expected_realisation_pence?: number;
  actual_realisation_pence?: number;
}

export interface RecordInventoryRevaluationInput {
  industrial_capital_id: string;
  commodity_id: string;
  quantity_held: number;
  old_unit_pence: number;
  new_unit_pence: number;
  occurred_at?: string;
}

export interface RecordSpeculativeHoldInput {
  industrial_capital_id: string;
  commodity_id: string;
  held_since?: string;
  anticipated_direction: number;
}

// Vol. II Ch. 16 — The Turnover of Variable Capital

export interface VariableCapitalAdvance {
  id: string;
  industrial_capital_id: string;
  pence: number;
  turnover_period_minutes: number;
  turnovers_per_year_basis_points: number;
  /** The Ch. 12 working period the advance was made for, when one was named. */
  working_period_advance?: {
    id: string;
    variable_capital_advance_id: string;
    working_period_id: string;
    advance_multiplier: number;
  };
}

export interface PerCircuitSurplusRate {
  id: string;
  variable_capital_advance_id: string;
  surplus_pence: number;
  variable_pence: number;
  basis_points: number;
}

export interface AnnualSurplusRate {
  id: string;
  variable_capital_advance_id: string;
  period: string;
  n_basis_points: number;
  per_circuit_basis_points: number;
  annual_basis_points: number;
}

export interface AnnualSurplusRateContrast {
  id: string;
  capital_a_id: string;
  capital_b_id: string;
  capital_a_annual_basis_points: number;
  capital_b_annual_basis_points: number;
  ratio_basis_points: number;
}

export interface VariableCapitalReproduction {
  variable_capital_advance_id: string;
  year_reference_minutes: number;
  total_variable_paid_annual_pence: number;
  total_surplus_annual_pence: number;
}

export interface CreateVariableCapitalAdvanceInput {
  industrial_capital_id: string;
  pence: number;
  turnover_period_minutes: number;
  /** Optional: derived from the period when omitted; must agree when given
   *  (#526, R-0ff316). */
  turnovers_per_year_basis_points?: number;
  /** 504000 (Ch. 16's 50-week year, the default) or 525600 (365 days). */
  year_minutes?: 504000 | 525600;
  /** The turnover period must be at least this working period. */
  working_period_id?: string;
}

// Vol. II Ch. 17 — The Circulation of Surplus-Value
export interface RealisationSourceEntry {
  surplus_circulation_id: string;
  source: string;
  pence: number;
  deferred_realisation_pence: number;
}

export interface SurplusCirculation {
  id: string;
  period: string;
  total_surplus_pence: number;
  realised_surplus_pence: number;
  unrealised_surplus_pence: number;
  realisation_sources: RealisationSourceEntry[];
}

export interface SocialCapitalAggregate {
  period: string;
  total_advanced_pence: number;
  total_annual_output_pence: number;
  total_annual_surplus_pence: number;
  department_i_share_bp: number;
  department_ii_share_bp: number;
}

export interface RealisationPuzzle {
  surplus_circulation_id: string;
  puzzle_statement: string;
  resolved_in_chapter: number;
}

// Vol. II Ch. 18 — The Role of Money-Capital in Reproduction

export interface MoneySupplyApportionment {
  id: string;
  total_social_money_pence: number;
  dept_i_reserve_pence: number;
  dept_ii_reserve_pence: number;
  wage_rotation_pence: number;
  idle_hoard_pence: number;
  period: string;
}

export interface DepartmentMoneyReserve {
  id: string;
  department: string;
  reserve_pence: number;
  reserve_purpose: string;
  period: string;
}

export interface CirculatingMoneyMass {
  id: string;
  money_stock_pence: number;
  velocity_per_year_basis_points: number;
  effective_circulating_value_pence: number;
  period: string;
}

export interface WageRotationFund {
  id: string;
  fund_pence: number;
  wage_cycle_frequency: number;
  department: string;
  period: string;
}

export type InterDepartmentPurpose = "i_v_plus_s_to_ii_c" | "ii_c_to_i_for_mp";

export interface InterDepartmentSettlement {
  id: string;
  from_department: string;
  to_department: string;
  settled_pence: number;
  settlement_purpose: InterDepartmentPurpose;
  period: string;
}

export interface ApportionmentBalanceCheck {
  balanced: boolean;
  apportionment_id: string;
}

// Vol. II Ch. 20 — Simple Reproduction

export interface DepartmentalCapital {
  id: string;
  scheme_id: string;
  department: string;
  constant_pence: number;
  variable_pence: number;
  surplus_pence: number;
  total_pence: number;
  turnover_number_bp: number;
}

export interface SimpleReproductionScheme {
  id: string;
  period: string;
  department_i?: DepartmentalCapital;
  department_ii?: DepartmentalCapital;
  is_balanced: boolean;
  tick_count: number;
}

export interface InterDepartmentExchange {
  id: string;
  scheme_id: string;
  from_department: string;
  to_department: string;
  pence: number;
  kind: string;
  description: string;
}

export interface ReproductionTick {
  id: string;
  scheme_id: string;
  tick_number: number;
  period: string;
  is_balanced: boolean;
  worker_pool_size: number;
  wage_bill_pence: number;
  subsistence_basket_pence: number;
  subsistence_covered: boolean;
  status: string;
}

export interface BalanceCheckResult {
  scheme_id: string;
  is_balanced: boolean;
  dept_i_v_plus_s_pence: number;
  dept_ii_constant_pence: number;
  deficit_pence: number;
  dept_i_turnover_bp: number;
  dept_ii_turnover_bp: number;
  dept_i_v_plus_s_annualised_pence: number;
  dept_ii_constant_annualised_pence: number;
  annualised_deficit_pence: number;
  annualised_balanced: boolean;
}

export interface MoneyClosedLoop {
  id: string;
  scheme_id: string;
  period: string;
  is_closed: boolean;
  net_flow_pence: number;
}

// Vol. II Ch. 21 — Extended Reproduction

export interface ExtendedReproductionScheme {
  id: string;
  period: string;
  department_i?: DepartmentalCapital;
  department_ii?: DepartmentalCapital;
  accumulation_rate_i_bps: number;
  accumulation_rate_ii_bps: number;
  is_balanced: boolean;
  tick_count: number;
}

export interface Reinvestment {
  id: string;
  scheme_id: string;
  department: string;
  delta_constant_pence: number;
  delta_variable_pence: number;
  consumed_surplus_pence: number;
  cycle_number: number;
}

export interface MultiPeriodScheme {
  id: string;
  label: string;
  scheme_ids: string[];
}

export interface CompositionShift {
  id: string;
  multi_period_id: string;
  cycle_number: number;
  dept_i_composition_bps: number;
  dept_ii_composition_bps: number;
  social_composition_bps: number;
}

export interface ExtendedMoneyRequirement {
  id: string;
  scheme_id: string;
  base_money_pence: number;
  additional_money_pence: number;
  total_money_pence: number;
}

export interface DepartmentIGrowthLead {
  id: string;
  multi_period_id: string;
  cycle_number: number;
  dept_i_growth_bps: number;
  dept_ii_growth_bps: number;
  lead_bps: number; // I − II, negative when Dept II grew faster
  lead_confirmed: boolean; // Dept I grew faster in this year
}

// Vol. III Ch. 1 — Cost-Price and Profit. Magnitudes are LabourMinutes; Marx's
// worked examples express them in £ (6s. = one social working-day).

export interface CapitalOutlayV3 {
  constant: number;
  variable: number;
  fixed_wear_and_tear: number;
  fixed_advanced: number;
}

export interface CostPriceResponse {
  id: string;
  outlay: CapitalOutlayV3;
  k: number;
  fixed_component: number;
  circulating_component: number;
  capital_advanced: number; // 0 = unstated
  fixed_remaining: number;
  created_at: string;
}

export interface ProfitScenario {
  selling_price: number;
  cost_price: number;
  commodity_value: number;
  amount: number;
  below_value: boolean;
}

export interface ProfitFormResponse {
  cost_price: number;
  surplus_value: number;
  profit: number;
  commodity_value: number;
  mystifies_origin: boolean;
  selling_price_scenarios: ProfitScenario[];
}

// Vol. III Ch. 2 — The Rate of Profit. The same surplus-value measured against
// the total capital C = c + v gives the rate of profit p′; measured against the
// variable capital v alone it gives the rate of surplus-value s′. Both rates are
// basis points (10000 bp = 100%). Mystification is the gap (s′ − p′)/s′ in bp.

export interface RateOfProfitV3 {
  surplus_value: number;
  total_capital: number;
  basis_points: number;
}

export interface ProfitRateAnalysisResponse {
  id: string;
  constant_capital: number;
  variable_capital: number;
  profit_rate: RateOfProfitV3;
  surplus_value_rate: number;
  mystification: number;
  created_at: string;
}

// Vol. III Ch. 3 — Relation of the Rate of Profit to the Rate of Surplus-Value.
// Marx's master equation p′ = s′·(v/C) resolves the rate of profit into two
// factors: the rate of surplus-value s′ and the value-composition v/C. In the
// formula struct, c is the constant component and v the variable component, so
// the total capital C = c + v. s_rate and every *_rate / *_bp field is in basis
// points (10000 bp = 100%).

export type VariationCase =
  | "s_constant_vc_variable"
  | "s_variable_vc_constant"
  | "both_variable";

export interface ProfitRateFormulaV3 {
  c: number;
  v: number;
  s_rate: number;
}

export interface CompositionRatioV3 {
  variable: number;
  total: number;
  basis_points: number;
}

export interface VariationAnalysisResponse {
  id: string;
  case: VariationCase;
  initial: ProfitRateFormulaV3;
  changed: ProfitRateFormulaV3;
  old_profit_rate: number;
  new_profit_rate: number;
  old_composition_bp: number;
  new_composition_bp: number;
  proportional_change: boolean;
  created_at: string;
}

export interface ProfitRateComparisonResponse {
  first: ProfitRateFormulaV3;
  second: ProfitRateFormulaV3;
  first_profit_rate: number;
  second_profit_rate: number;
  first_composition: CompositionRatioV3;
  second_composition: CompositionRatioV3;
  equal_surplus_rate: boolean;
}

// Vol. III Ch. 4 — The Effect of the Turnover on the Rate of Profit. Turnover
// corrects the rate of profit: across a year the variable capital yields its
// surplus once for every turnover, so the annual rate of profit is
// p′ = s′·n·(v/C). c is the total capital C, v the variable capital advanced (the
// v in C), s_rate is s′ and every *_rate / basis_points field is in basis points
// (10000 bp = 100%). n is the whole number of turnovers; annual_wages is the
// year's wage bill vn — what the capitalist's books show in place of v.

export interface AnnualProfitRateV3 {
  surplus_value_rate: number;
  // n in tenths of a turnover (85 = Marx's Manchester 8½).
  turnovers_tenths: number;
  variable_capital: number;
  total_capital: number;
  basis_points: number;
}

export interface TurnoverAnalysisResponse {
  id: string;
  c: number;
  v: number;
  s_rate: number;
  // n in tenths of a turnover (85 = 8½).
  n_tenths: number;
  annual_profit_rate: AnnualProfitRateV3;
  single_turnover_profit_rate: number;
  annual_surplus_value_rate: number;
  annual_wages: number;
  created_at: string;
}

// Vol. III Ch. 5 — Economy in the Employment of Constant Capital. A saving in
// constant capital raises the rate of profit s/(c+v) without touching s or v:
// the denominator shrinks while the surplus stays put. The economy takes various
// forms (the kind), and the analysis records the old rate, the new rate, and the
// gain between them, all in basis points (10000 bp = 100%). Magnitudes are
// LabourMinutes-typed, expressed in £ in Marx's examples (Part I convention: one
// stored unit = £1; not the pkg/money MELT of £1 = 2,400 LM).

export type EconomyKind =
  | "shared_conditions"
  | "waste_reduction"
  | "workday_extension"
  | "improved_machinery"
  | "raw_material_saving"
  // Vol. III Ch. 5 §II: economy in the conditions of labour at the labourers' expense.
  | "labour_conditions";

export interface ConstantCapitalEconomyV3 {
  kind: EconomyKind;
  constant_capital: number;
  variable_capital: number;
  surplus_value: number;
  saving: number;
}

export interface EconomyAnalysisResponse {
  id: string;
  economy: ConstantCapitalEconomyV3;
  old_profit_rate: number;
  new_profit_rate: number;
  profit_rate_gain: number;
  created_at: string;
}

// §III — conditions of production used in common: solo_cost is the aggregate the
// participants bear providing the condition each for itself; shared_cost is the
// single shared facility serving them all. The saving per participant is
// (solo_cost − shared_cost) / participant_count.
export interface SharedConditionResponse {
  kind: EconomyKind;
  solo_cost: number;
  shared_cost: number;
  participant_count: number;
}

// §IV — waste reclaimed and returned to production. The constant-capital saving
// is recovered_waste × price_per_unit.
export interface WasteReductionResponse {
  kind: EconomyKind;
  original_waste: number;
  recovered_waste: number;
  price_per_unit: number;
}

// Vol. III Ch. 6 — The Effect of Price Fluctuation on the Rate of Profit. The
// rate of profit p' = s/(c+v) moves with the price of the raw material that makes
// up the circulating part of c, though that price-movement adds no surplus-value.
// Only the circulating raw-material component fluctuates; the fixed component and
// v and s are held fixed. price_factor is the new raw-material price as a
// percentage of its original level (100 = unchanged, 200 = doubled, 50 = halved).
// Rates are basis points (10000 bp = 100%); magnitudes are LabourMinutes (£).

export type PriceFluctuationKind = "rise" | "fall";

export interface ConstantCapitalPriceEffectV3 {
  fixed_capital: number;
  original_material_capital: number;
  price_factor: number;
  variable_capital: number;
  surplus_value: number;
}

export interface PriceFluctuationAnalysisResponse {
  id: string;
  kind: PriceFluctuationKind;
  effect: ConstantCapitalPriceEffectV3;
  old_profit_rate: number;
  new_profit_rate: number;
  created_at: string;
}

// VariableCapitalRevaluationResult mirrors profit.VariableCapitalRevaluationResult
// (Vol. III Ch. 6 §II; #526, R-4f97ab): a depreciation of labour-power releases
// variable capital (released > 0), an appreciation ties it up (released < 0).
// The *_at_old_outlay fields are the "dual effect" on capital already engaged
// that keeps its old variable capital.
export type RevaluationKind = "depreciation" | "appreciation" | "none";

export interface VariableCapitalRevaluationInput {
  labourers: number;
  constant_capital: number;
  value_product: number;
  original_variable_capital: number;
  new_variable_capital: number;
}

export interface VariableCapitalRevaluationResult {
  kind: RevaluationKind;
  released: number;
  old_surplus_value: number;
  new_surplus_value: number;
  old_rate_of_surplus_value_bp: number;
  new_rate_of_surplus_value_bp: number;
  old_profit_rate_bp: number;
  new_profit_rate_bp: number;
  labourers_at_old_outlay: number;
  surplus_value_at_old_outlay: number;
  constant_capital_for_labourers: number;
}

// StockCapitalRelease mirrors profit.StockCapitalRelease (Vol. III Ch. 6).
// §II — the capital tied up in a stock of raw material. A price fall releases
// capital previously advanced to hold the stock; a price rise ties up more. For a
// given movement, released and tied-up are the same magnitude with opposite sign:
// stock_months × stock_units × (price delta).
export interface StockCapitalRelease {
  stock_months: number;
  stock_units: number;
  original_price_per_unit: number;
  new_price_per_unit: number;
}

// Vol. III Ch. 7 — Supplementary Remarks (on the rate of profit). Two threads:
// the organic-composition channel (two capitals of equal s and v but different c
// show different rates of profit) and the refutation of Rodbertus (a nominal
// money-value change, or a proportional change at constant composition, leaves
// the rate untouched; only an organic change moves it). Rates are basis points
// (10000 bp = 100%); magnitudes are LabourMinutes (£).

export interface OrganicCompositionEffectV3 {
  s_a: number;
  v_a: number;
  c_a: number;
  s_b: number;
  v_b: number;
  c_b: number;
}

export interface CompositionEffectAnalysisResponse {
  id: string;
  effect: OrganicCompositionEffectV3;
  profit_rate_a: number;
  profit_rate_b: number;
  rate_difference: number;
  created_at: string;
}

export type MagnitudeChangeKind =
  | "money_value_change"
  | "proportional_change"
  | "organic_change";

export interface CapitalMagnitudeChangeV3 {
  kind: MagnitudeChangeKind;
  original_capital: number;
  original_profit: number;
  factor: number;
  original_variable: number; // 0 when v is not stated
  new_variable: number;
}

export interface MagnitudeChangeAnalysisResponse {
  id: string;
  change: CapitalMagnitudeChangeV3;
  old_rate: number;
  new_rate: number;
  rate_unchanged: boolean;
  created_at: string;
}

// The Part I summary names the determinants of the rate of profit established
// across Chs. 1–6 and gathers the rate-of-profit analyses recorded so far.
export interface PartISummaryResponse {
  id: string;
  determinants: string[];
  analyses: ProfitRateAnalysisResponse[];
  created_at: string;
}

// Vol. III Ch. 8 — Different Compositions of Capitals in Different Branches.
// ProductionSphereResponse mirrors avgprofit.ProductionSphere. Rates in basis
// points (10000 = 100%); capital magnitudes in LabourMinutes.
export interface ProductionSphereResponse {
  id: string;
  name: string;
  c: number;
  v: number;
  s_rate: number;
  constant_capital: number;
  surplus_value: number;
  individual_profit_rate: number;
  variable_percent: number;
  labour_power_index: number;
  turnovers_tenths: number; // turnovers a year in tenths (10 = once)
  annual_profit_rate: number; // basis points; s·n/C
  technical_composition?: PricedTechnique;
  created_at: string;
}

// PricedTechnique mirrors avgprofit.PricedTechnique: a technical composition and
// the prices that turn it into a value composition (c and v).
export interface PricedTechnique {
  means_of_production: number; // physical units
  workers: number;
  unit_value: number; // value of one unit of means of production
  wage: number; // wage of one labourer
  mp_per_worker: number; // derived by the server
}

// ProductionSphereInput is the body of POST /v1/avgprofit/spheres. With a
// technical_composition, c and v are derived and may be omitted.
export interface ProductionSphereInput {
  name: string;
  c?: number;
  v?: number;
  s_rate: number;
  turnovers_tenths?: number; // default 10
  technical_composition?: Omit<PricedTechnique, "mp_per_worker">;
}

// OrganicCompositionResponse mirrors avgprofit.OrganicComposition with derived
// percentage fields for rendering.
export interface OrganicCompositionResponse {
  constant: number;
  variable: number;
  constant_percent: number;
  variable_percent: number;
}

// Vol. III Ch. 9 — Formation of a General Rate of Profit.

// GeneralRateInput is the body of the general-rate and social-aggregate posts.
// A sphere either states c, v and s_rate or names a money circuit; merchant's
// capital comes from one of the three sources, or none. Figures stated beside
// stored records are in decimal pence.
export interface GeneralRateInput {
  spheres: {
    name?: string;
    c?: number;
    v?: number;
    s_rate?: number;
    used_up_c?: number;
    money_circuit_id?: string;
  }[];
  commercial_capital?: number;
  commercial_capital_ids?: string[];
  merchant_turnover_id?: string;
  annual_purchases?: number; // goes with merchant_turnover_id
}

// GeneralProfitRateResponse mirrors avgprofit.GeneralProfitRate.
export interface GeneralProfitRateResponse {
  id: string;
  spheres: ProductionSphereResponse[];
  rate: number;                    // p̄′ in basis points
  sum_surplus_values: number;
  sum_total_capitals: number;
  average_variable_percent: number;
  commercial_capital: number; // merchant's capital B: rate = ΣS / (ΣC + B)
  created_at: string;
}

// PriceOfProductionResponse mirrors avgprofit.PriceOfProduction.
export interface PriceOfProductionResponse {
  id: string;
  sphere_name: string;
  cost_price: number;
  capital_advanced: number;        // the profit is taken on this, not on cost_price
  general_rate: number;
  commodity_value: number;
  average_profit: number;
  price: number;
  deviation: number;               // signed: price − value
  composition: string;             // "higher" | "lower" | "average" | ""
  created_at: string;
}

// ValuePriceDeviationResponse mirrors avgprofit.ValuePriceDeviation.
export interface ValuePriceDeviationResponse {
  value: number;
  price_of_production: number;
  deviation: number;               // signed: price − value
}

// GeneralRateAggregate mirrors avgprofit.GeneralRateAggregate.
export interface GeneralRateAggregate {
  spheres: ProductionSphereResponse[];
  weighted_general_rate: number;
  sum_surplus_values: number;
  sum_total_capitals: number;
  average_variable_percent: number;
  prices_of_production: PriceOfProductionResponse[];
  total_values: number;
  total_prices_of_production: number;
  sum_average_profits: number;
  value_conserved: boolean;
  profit_conserved: boolean;
  commercial_capital: number;
  merchant_profit: number; // merchant capital's share of ΣS
}

// MarketValueCase mirrors avgprofit.MarketValueCase: Marx's three
// determinations of market-value (Vol. III Ch. 10).
export type MarketValueCase = "average" | "worse" | "better";

// MarketValueResponse mirrors avgprofit.MarketValue. Unit values are
// labour-minutes; value = total_value / total_qty, rounded half-up.
export interface MarketValueResponse {
  id: string;
  sphere_name: string;
  bulk_condition_value: number;
  bulk_qty: number;
  best_condition_value: number;
  best_qty: number;
  worst_condition_value: number;
  worst_qty: number;
  total_qty: number;
  total_value: number; // sum of the individual values of the mass
  value: number;
  case: MarketValueCase;
  created_at: string;
}

// SurplusProfitResponse mirrors avgprofit.SurplusProfit.
export interface SurplusProfitResponse {
  id: string;
  firm_name: string;
  individual_value: number;
  market_value: number;
  output_qty: number;
  general_rate: number;
  amount: number; // signed: positive = extra profit, negative = shortfall
  created_at: string;
}

// CapitalFlowResponse mirrors avgprofit.CapitalFlow.
export interface CapitalFlowResponse {
  sphere_name: string;
  current_sphere_rate: number;
  general_rate: number;
  market_price: number;
  market_value: number;
  direction: "inflow" | "outflow" | "stable";
}

// EqualisationStepResponse mirrors avgprofit.EqualisationStep.
export interface EqualisationStepResponse {
  step: number;
  sphere_capital: number;
  supply: number;
  market_price: number;
  rate: number;          // bp
  capital_moved: number; // signed: + inflow, − outflow
}

// SocialEqualisationResponse mirrors avgprofit.SocialEqualisation: the social
// capital redistributed among all the spheres. Rates are basis points.
export interface SocialEqualisationResponse {
  spheres: {
    sphere_name: string;
    initial_capital: number;
    initial_rate: number;
    initial_profit: number;
    final_capital: number;
    capital_moved: number; // positive inflow, negative outflow
    final_profit: number;
    final_rate: number;
    direction: "inflow" | "outflow" | "stable";
  }[];
  general_rate: number;
  total_capital: number;
  total_profit: number;
}

// EqualisationResponse mirrors avgprofit.Equalisation.
export interface EqualisationResponse {
  id: string;
  sphere_name: string;
  initial_rate: number;
  target_rate: number;
  sphere_capital: number;
  unit_cost_price: number;
  flow_share_bp: number;
  social_demand: number;
  direction: "inflow" | "outflow" | "stable";
  path: EqualisationStepResponse[];
  final_capital: number;
  final_rate: number;
  is_converging: boolean;
  equalised: boolean;
  flow: CapitalFlowResponse;
  created_at: string;
}

// SphereWageOutcomeResponse mirrors avgprofit.SphereWageOutcome.
// old_price, new_price, price_change are in centi-units (÷100 for display).
export interface SphereWageOutcomeResponse {
  sphere_name: string;
  constant_capital: number;
  variable_capital: number;
  wage_factor: number;
  composition: "higher" | "average" | "lower";
  old_price: number;    // centi-units
  new_price: number;    // centi-units
  price_change: number; // signed centi-units
  direction: "rises" | "falls" | "unchanged";
}

// WageEffectAnalysisResponse mirrors avgprofit.WageEffectAnalysis.
export interface WageEffectAnalysisResponse {
  id: string;
  base_constant: number;
  base_variable: number;
  s_rate: number;
  wage_factor: number;
  kind: "rise" | "fall" | "";
  old_general_rate: number; // basis points
  new_general_rate: number; // basis points
  average_outcome: SphereWageOutcomeResponse;
  outcomes: SphereWageOutcomeResponse[];
  created_at: string;
}

// --- finance-service types (Vol. III Ch. 12: Supplementary Remarks) -----------

// PriceOfProductionChangeResponse mirrors avgprofit.PriceOfProductionChange.
export interface PriceOfProductionChangeResponse {
  id: string;
  sphere_name: string;
  cause: "general_rate_change" | "individual_value_change" | "both" | "";
  rate_changed: boolean;
  value_changed: boolean;
  price_changed: boolean;
  old_price: number; // whole units
  new_price: number; // whole units
  created_at: string;
}

// CompensationGroundResponse mirrors avgprofit.CompensationGround.
export interface CompensationGroundResponse {
  reason: string;
  appears_to_be: string;
  actually_is: string; // always "share in aggregate surplus-value"
  creates_value: boolean; // always false
}

// PartIISummaryResponse mirrors avgprofit.PartIISummary.
export interface PartIISummaryResponse {
  id: string;
  general_rate: number; // basis points
  sphere_count: number;
  prices_of_production_count: number;
  wage_effect_count: number;
  unvalued_count: number; // records with no stated value, left out of totals
  total_values: number;
  total_prices_of_production: number;
  value_conserved: boolean;
  average_composition_check: {
    total_surplus_value: number;
    total_average_profit: number;
    surplus_value_equals_average_profit: boolean;
  };
  created_at: string;
}

// --- finance-service types (Vol. III Ch. 13: The Law as Such) ----------------

// TrajectoryPeriodResponse mirrors tendency.TrajectoryPeriod.
export interface TrajectoryPeriodResponse {
  constant_capital: number; // c; LabourMinutes
  variable_capital: number; // v; LabourMinutes
  surplus_value: number; // s; LabourMinutes
  profit_rate: number; // p' in basis points
}

// CompositionTrajectoryResponse mirrors tendency.CompositionTrajectory.
export interface CompositionTrajectoryResponse {
  id: string;
  label: string;
  surplus_value_rate: number; // s' in basis points
  periods: TrajectoryPeriodResponse[];
  profit_rates: number[]; // derived basis-point rates
  created_at: string;
}

// RateMassContradictionResponse mirrors tendency.RateMassContradiction.
export interface RateMassContradictionResponse {
  id: string;
  old_c: number;
  old_rate: number; // basis points
  new_c: number;
  new_rate: number; // basis points
  old_mass: number;
  new_mass: number;
  mass_change: number; // signed
  created_at: string;
}

// --- finance-service types (Vol. III Ch. 14: Counteracting Influences) --------

// CounteractingForceKind mirrors tendency.CounteractingForceKind.
export type CounteractingForceKind =
  | "intensified_exploitation"
  | "depressed_wages"
  | "cheaper_constant_capital"
  | "relative_overpopulation"
  | "foreign_trade"
  | "stock_capital";

// CounteractingForceResponse mirrors tendency.CounteractingForce.
export interface CounteractingForceResponse {
  id: string;
  kind: CounteractingForceKind;
  excluded_from_general_rate: boolean;
  note: string;
  created_at: string;
}

// CounteractingScenarioResponse mirrors tendency.CounteractingScenario.
export interface CounteractingScenarioResponse {
  id: string;
  label: string;
  forces: CounteractingForceResponse[];
  base_trajectory: CompositionTrajectoryResponse;
  initial_profit_rate: number; // basis points
  final_profit_rate: number; // basis points
  modified_rates: number[]; // basis points per period
  created_at: string;
}

// --- finance-service types (Vol. III Ch. 15: Internal Contradictions of the Law) ---

// ContradictionKind mirrors tendency.ContradictionKind.
export type ContradictionKind =
  | "falling_rate_rising_mass"
  | "overproduction_underconsumption"
  | "overaccumulation_relative_overpopulation"
  | "concentration_centralisation";

// InternalContradictionResponse mirrors tendency.InternalContradiction.
export interface InternalContradictionResponse {
  id: string;
  kind: ContradictionKind;
  is_coexistent: boolean;
  note: string;
  created_at: string;
}

// CrisisResponse mirrors tendency.Crisis.
export interface CrisisResponse {
  id: string;
  constant_capital_writedown: number; // percent of c; integer 1-99
  constant_capital: number; // c before the writedown; LabourMinutes
  variable_capital: number; // LabourMinutes
  surplus_value: number; // LabourMinutes
  pre_crisis_profit_rate: number; // basis points; derived: s/(c+v)
  post_crisis_profit_rate: number; // basis points; derived: s/((1-w)c+v)
  signal: CrisisSignalKind;
  unrealised_value: number; // LabourMinutes
  excess_capital: number; // LabourMinutes
  created_at: string;
}

// CrisisSignalKind mirrors tendency.CrisisSignalKind; "" = writedown stated.
export type CrisisSignalKind =
  | ""
  | "realisation_failure"
  | "relative_overaccumulation"
  | "absolute_overaccumulation";

// CreateCrisisInput is the body of POST /v1/tendency/crisis: either a stated
// writedown, or the contradiction figures from which it is derived.
export interface CreateCrisisInput {
  constant_capital: number;
  variable_capital: number;
  surplus_value: number;
  constant_capital_writedown?: number;
  overproduction?: { excess_commodity_value: number; realisable_value: number };
  overaccumulation?: { excess_capital: number; average_profit_rate: number; actual_profit_rate: number };
}

// CapitalConcentrationResponse mirrors tendency.CapitalConcentration (value object).
export interface CapitalConcentrationResponse {
  initial_c: number; // LabourMinutes
  profit_rate: number; // p′ on the whole capital, basis points
  revenue_share: number; // share of profit consumed, basis points
  periods: number;
  final_c: number; // derived
  path: number[]; // per-period values including initial_c as [0]
}

// CapitalCentralisationResponse mirrors tendency.CapitalCentralisation (value object).
export interface CapitalCentralisationResponse {
  absorbed_capitals: number; // count
  absorbed_size: number; // LabourMinutes each
  resulting_capital: number; // derived
}

// PartIIISummaryResponse mirrors tendency.PartIIISummary.
export interface PartIIISummaryResponse {
  trajectory_count: number;
  scenario_count: number;
  crisis_count: number;
  contradiction_count: number;
  latest_trajectory?: CompositionTrajectoryResponse;
  latest_scenario?: CounteractingScenarioResponse;
  latest_crisis?: CrisisResponse;
  latest_contradiction?: InternalContradictionResponse;
}

// --- finance-service types (Vol. III Ch. 16: Commercial Capital) --------------

// CommercialCapitalFunction mirrors merchant.CommercialCapitalFunction.
// 0=realisation, 1=storage, 2=transport, 3=distribution.
export type CommercialCapitalFunction = 0 | 1 | 2 | 3;

// CommercialCapitalResponse mirrors merchant.CommercialCapital.
export interface CommercialCapitalResponse {
  id: string;
  money_advanced: number; // pence; >0
  commodity_description: string;
  function: CommercialCapitalFunction;
  surplus_value_produced: number; // always 0 — commercial capital produces no surplus-value
  created_at: string;
}

// CommodityCapitalFormResponse mirrors merchant.CommodityCapitalForm: the
// c+v+s of the commodity-capital the merchant takes over (decimal pence).
export interface CommodityCapitalFormResponse {
  constant_capital: number;
  variable_capital: number;
  surplus_value: number;
  source_capital: "industrial";
}

// MerchantCircuitResponse mirrors merchant.MerchantCircuit (value object).
// c+v <= money_advanced < money_returned - circulation_costs <= commodity_value
// (Vol. III Ch. 17): the merchant buys below value and sells at most at value,
// plus the circulation costs he must recover.
export interface MerchantCircuitResponse {
  commodity: CommodityCapitalFormResponse;
  money_advanced: number; // decimal pence; price paid to the industrial capitalist
  commodity_value: number; // decimal pence; = c+v+s
  circulation_costs: number; // decimal pence; >= 0, recovered in money_returned
  money_returned: number; // decimal pence; price realised on sale
}

// ── Vol. III Ch. 17 — Commercial Profit ─────────────────────────────────────

// CommercialProfitResponse mirrors merchant.CommercialProfit.
export interface CommercialProfitResponse {
  money_circuit_id?: string; // bounds the claim to that circuit's realised surplus
  id: string;
  productive_capital: number; // pence; >0
  commercial_capital: number; // pence; >0
  surplus_value: number;      // pence; >=0
  unadjusted_rate_bp: number; // s/productive_capital in bp, round-half-up
  adjusted_rate_bp: number;   // s/(productive+commercial) in bp — always <= unadjusted
  new_value_created: number;  // always 0
  created_at: string;
}

// SurplusValueDeductionResponse mirrors merchant.SurplusValueDeduction: s
// split pro rata between industrial and merchant's capital (decimal pence).
export interface SurplusValueDeductionResponse {
  total_surplus_value: number;
  productive_capitalist_share: number;
  merchant_share: number; // productive_capitalist_share + merchant_share == total_surplus_value
}

// CommercialPriceFormationResponse mirrors merchant.CommercialPriceFormation,
// returned by POST /v1/merchant/price-formation (Vol. III Ch. 17): industrial
// capital sells below value at c+v + its share; the merchant sells at value,
// plus the circulation costs, which add to the price but not to the value.
export interface CommercialPriceFormationResponse {
  commodity: CommodityCapitalFormResponse;
  merchant_capital: number; // decimal pence; > 0; circulation costs not included
  circulation_costs: number; // decimal pence; >= 0, advanced besides merchant_capital
  rates: AdjustedGeneralRateResponse; // commercial_capital = merchant_capital + circulation_costs
  deduction: SurplusValueDeductionResponse;
  industrial_price: number; // decimal pence; < value
  merchant_price: number;   // decimal pence; == c+v+s + circulation_costs
  circuit: MerchantCircuitResponse;
  new_value_created: number; // always 0
}

// AdjustedGeneralRateResponse mirrors merchant.AdjustedGeneralRate (value object).
export interface AdjustedGeneralRateResponse {
  productive_capital: number;
  commercial_capital: number;
  surplus_value: number;
  unadjusted_rate_bp: number;
  adjusted_rate_bp: number;
}

// MerchantTurnoverResponse mirrors merchant.MerchantTurnover (Vol. III Ch. 18).
export interface MerchantTurnoverResponse {
  id: string;
  money_advanced: number;          // pence; >0
  general_rate_bp: number;         // bp; >0
  turnover_count: number;          // count; >=1
  units_per_turnover: number;      // count; >0
  annual_merchant_profit: number;  // pence; derived = roundHalfUp(money_advanced*general_rate_bp, 10000)
  markup_per_unit: number;         // pence; derived (integer div) — inversely proportional to turnover
  markup_rate_per_turnover_bp: number; // general rate / turnover_count, half-up (15% over 5 → 3%)
  markup_per_unit_exact: FractionResponse; // exact markup per unit in decimal pence, reduced
  created_at: string;
}

// FractionResponse mirrors merchant.Fraction: an exact num/den in lowest terms.
export interface FractionResponse {
  num: number;
  den: number;
}

// TurnoverPointResponse mirrors merchant.TurnoverPoint (value object).
export interface TurnoverPointResponse {
  turnover_count: number;  // count
  total_units: number;     // = turnover_count * units_per_turnover
  markup_per_unit: number; // pence; annual_merchant_profit / total_units (integer div)
  markup_rate_bp: number; // general rate / turnover_count, half-up
  markup_per_unit_exact: FractionResponse;
}

// TurnoverEffectAnalysisResponse mirrors merchant.TurnoverEffectAnalysis (value object, not persisted).
export interface TurnoverEffectAnalysisResponse {
  money_advanced: number;
  general_rate_bp: number;
  annual_merchant_profit: number;
  points: TurnoverPointResponse[];
}

// MoneyOperationKind mirrors merchant.MoneyOperationKind (Vol. III Ch. 19).
// 1=Receipt, 2=Payment, 3=Exchange, 4=Safekeeping, 5=Bookkeeping.
export type MoneyOperationKind = 1 | 2 | 3 | 4 | 5;

// MoneyDealingCapitalResponse mirrors merchant.MoneyDealingCapital (Vol. III Ch. 19).
// MoneyDealingProfit = roundHalfUp(money_advanced * general_rate_bp, 10000).
// NewValueCreated is always 0 — money-dealing capital appropriates but does not create surplus-value.
// operation_kinds must name at least one technical operation (422 otherwise).
// Magnitudes are decimal pence (100 to the £).
export interface MoneyDealingCapitalResponse {
  id: string;
  money_advanced: number;       // pence; > 0
  general_rate_bp: number;      // bp; > 0
  operation_kinds: MoneyOperationKind[]; // each 1–5
  money_dealing_profit: number; // pence; derived
  new_value_created: number;    // always 0
  money_circuit_id?: string; // optional provenance: circuit whose P-node surplus bounds the profit
  general_rate_id?: string;   // optional provenance: stored general rate general_rate_bp was read from
  created_at: string;
}

// MoneyDealingCircuitResponse mirrors merchant.MoneyDealingCircuit (value object, M—M′ circuit).
export interface MoneyDealingCircuitResponse {
  money_advanced: number; // pence; > 0
  money_returned: number; // decimal pence; > money_advanced
}

// DevelopmentStage mirrors merchant.DevelopmentStage (Vol. III Ch. 20).
// 1=pre_capitalist, 2=transition, 3=subordinated.
export type DevelopmentStage = 1 | 2 | 3;

// HistoricalMerchantCapitalResponse mirrors merchant.HistoricalMerchantCapital (Vol. III Ch. 20).
// Invariant 1: pre-capitalist forms (stage=1) cannot employ wage-labour.
// Invariant 2 (inverse-development law): SubordinationIndex (degree of subjection
// to production, not a share of social capital) rises with Stage, so independence
// (10000 − subordination_index) falls.
export interface HistoricalMerchantCapitalResponse {
  id: string;
  name: string;
  stage: DevelopmentStage;
  profit_source: string;
  wage_labour: boolean;
  subordination_index: number; // bp [0, 10000]: degree of subjection to industrial capital
  created_at: string;
}

// HistoricalTradingSystemResponse mirrors merchant.HistoricalTradingSystem (Vol. III Ch. 20).
// Named historical exemplar (Venice/Genoa/Dutch) — value object, not persisted.
export interface HistoricalTradingSystemResponse {
  name: string;
  stage: DevelopmentStage;
  profit_source: string;
  wage_labour: boolean;
}

// ── Vol. III Part V — credit enum types ──────────────────────────────────────
// Named TS unions mirroring the Go integer enum types in
// services/finance-service/internal/credit/. The response interfaces below
// reference these instead of bare `number`, preserving the enum/range
// constraints across the wire boundary (Go marshals each as its underlying
// integer). Request (Create*Input) bodies keep `number` — form state is an
// unconstrained number until the server validates it.

// IndustrialCyclePhase mirrors credit.IndustrialCyclePhase.
// 1=Inactivity, 2=Revival, 3=Prosperity, 4=Overproduction, 5=Crisis.
export type IndustrialCyclePhase = 1 | 2 | 3 | 4 | 5;

// CapitalOwnershipForm mirrors credit.CapitalOwnershipForm.
// 1=OwnerOperator (own capital; interest still booked, to himself as his own lender),
// 2=Separated (borrower pays interest to a distinct money-capitalist).
export type CapitalOwnershipForm = 1 | 2;

// MystificationIndex mirrors credit.MystificationIndex — basis points in the
// closed range [0, 10000]. A named alias rather than a literal union (the range
// is too large to enumerate); the bound is enforced server-side, as in Go.
export type MystificationIndex = number;

// FictitiousKind mirrors credit.FictitiousKind.
// 1=bill, 2=bank-note, 3=public-debt, 4=share.
export type FictitiousKind = 1 | 2 | 3 | 4;

// BankActRegime mirrors credit.BankActRegime.
// 1=Pre-Act 1844, 2=Bank Act 1844, 3=Suspended.
export type BankActRegime = 1 | 2 | 3;

// CapitalReleaseCause mirrors credit.CapitalReleaseCause.
// 1=input-price fall, 2=merchant idle money, 3=rentier savings, 4=revenue passthrough.
export type CapitalReleaseCause = 1 | 2 | 3 | 4;

// InterestBearingCapital mirrors credit.InterestBearingCapital (Vol. III Ch. 21).
// Interest-bearing capital advances money at an interest rate for a loan term.
// InterestEarned = roundHalfUp(money_advanced * interest_rate_bp * loan_term_days, 10000 * 365):
// an annual rate accruing pro rata over the term (actual/365).
// MoneyReturned = money_advanced + interest_earned.
// interest_rate_bp < average_profit_rate_bp: interest is a part of profit.
// new_value_created is always 0 — interest-bearing capital creates no new value.
export interface InterestBearingCapital {
  id: string;
  money_advanced: number;    // decimal pence (100 to the £); > 0
  interest_rate_bp: number;  // annual rate, bp; > 0
  loan_term_days: number;    // > 0
  average_profit_rate_bp: number; // bp; required on create; 0 = unrecorded legacy row
  interest_earned: number;   // decimal pence; derived
  money_returned: number;    // decimal pence; derived
  new_value_created: number; // always 0
  money_circuit_id?: string;     // optional: circuit whose P-node surplus bounds interest_earned
  general_rate_id?: string;      // optional: stored general rate average_profit_rate_bp was read from
  rate_of_interest_id?: string;  // optional: stored RateOfInterest interest_rate_bp was read from
  created_at: string;
}

// MoneyCapitalCircuit mirrors credit.MoneyCapitalCircuit (Vol. III Ch. 21).
// The M—M′ circuit of interest-bearing capital. Invariant: money_returned == money_advanced + interest_earned.
export interface MoneyCapitalCircuit {
  money_advanced: number;  // decimal pence; > 0
  interest_earned: number; // decimal pence; >= 0
  money_returned: number;  // decimal pence; = money_advanced + interest_earned
}

// RateOfInterest mirrors credit.RateOfInterest (Vol. III Ch. 22).
// Observed market rate of interest in basis points. RateBP < AverageProfitRateBP.
// CyclePhase: 1=Inactivity, 2=Revival, 3=Prosperity, 4=Overproduction, 5=Crisis.
export interface RateOfInterest {
  id: string;
  rate_bp: number;                // bp; >= 0
  average_profit_rate_bp: number; // bp; > 0
  cycle_phase: IndustrialCyclePhase;            // 1..5
  period: string;
  general_rate_id?: string;       // stored general rate that supplied average_profit_rate_bp
  created_at: string;
}

// InterestRateAnalysis mirrors credit.InterestRateAnalysis (Vol. III Ch. 22).
// Compute-only split of average profit into interest and profit of enterprise.
// profit_of_enterprise_bp == average_profit_rate_bp - interest_rate_bp.
export interface InterestRateAnalysis {
  average_profit_rate_bp: number;  // bp; > 0
  interest_rate_bp: number;        // bp; >= 0
  profit_of_enterprise_bp: number; // bp; = avg - interest
}

// InterestRateBound mirrors credit.InterestRateBound (Vol. III Ch. 22).
// Theoretical bounds: max == average profit rate; min approaches but never reaches 0.
export interface InterestRateBound {
  max_bp: number; // bp; > 0
  min_bp: number; // bp; >= 0
}

// WagesOfSuperintendence mirrors credit.WagesOfSuperintendence (Vol. III Ch. 23).
// The labour component of the functioning capitalist's income in large joint-stock
// companies; their income = wages of skilled labour, not profit of enterprise.
export interface WagesOfSuperintendence {
  labour_minutes: number; // canonical value-magnitude unit; >= 0
}

// ProfitDivision mirrors credit.ProfitDivision (Vol. III Ch. 23).
// Splits total profit (= average profit) into interest and profit of enterprise.
// Invariant: total_profit_bp == interest_bp + profit_of_enterprise_bp.
// ownership_form: 1=OwnerOperator, 2=Separated.
export interface ProfitDivision {
  id: string;
  total_profit_bp: number;             // bp; > 0
  interest_bp: number;                 // bp; >= 0
  profit_of_enterprise_bp: number;     // bp; = total - interest; >= 0
  ownership_form: CapitalOwnershipForm;              // 1=OwnerOperator, 2=Separated
  wages_of_superintendence: WagesOfSuperintendence;
  mystification_index: MystificationIndex;         // bp [0,10000]
  rate_of_interest_id?: string;        // stored rate that supplied interest_bp
  general_rate_id?: string;            // stored general rate that supplied total_profit_bp
  created_at: string;
}

// CompoundInterestSchedule mirrors credit.CompoundInterestSchedule (Vol. III Ch. 24).
// FinalValue is derived by integer compound iteration (no float64).
// new_value_created is always 0 — the fetish form.
// fetish_form: 1=SimpleInterest, 2=CompoundInterest, 3=MM.
// A series that leaves int64 is refused (422), which is Marx's point about Price's penny.
export interface CompoundInterestSchedule {
  id: string;
  principal: number;           // decimal pence; > 0; base amount
  rate_bp: number;             // > 0; annual interest rate in basis points
  period_years: number;        // > 0; number of compounding periods
  final_value: number;         // DERIVED: integer compound
  new_value_created: number;   // always 0 — fetish form
  fetish_form: number;         // 1=SimpleInterest, 2=CompoundInterest, 3=MM
  created_at: string;
}

// BillOfExchange mirrors credit.BillOfExchange (Vol. III Ch. 25).
// A promissory note with a fixed maturity, circulating as commercial money
// before its due date. face_value and maturity_days must be > 0.
export interface BillOfExchange {
  id: string;
  drawer: string;              // issuer
  drawee: string;              // debtor
  face_value: number;          // > 0; decimal pence (100 to the £; decpence.Pence server-side)
  maturity_days: number;       // > 0
  description: string;
  created_at: string;
}

// FictitiousCapital mirrors credit.FictitiousCapital (Vol. III Ch. 25).
// A capitalised income stream: capitalised_value is DERIVED server-side as
// annual_income * 10000 / rate_bp rounded half up, law L-M3 (package capitalise,
// shared with fictitious-capital-valuation and rent). Magnitudes are decimal
// pence, 100 to the £ (decpence.Pence server-side). For public debt (kind=3) the
// original capital is consumed, so real_capital_exists is false.
// kind: 1=bill, 2=bank-note, 3=public-debt, 4=share.
export interface FictitiousCapital {
  id: string;
  kind: FictitiousKind;                // 1=bill, 2=bank-note, 3=public-debt, 4=share
  name: string;
  annual_income: number;       // > 0; decimal pence
  rate_bp: number;             // > 0; prevailing interest rate in basis points
  capitalised_value: number;   // DERIVED: capitalise(annual_income, rate_bp), decimal pence
  real_capital_exists: boolean; // false for public debt (consumed capital)
  description: string;
  rate_of_interest_id?: string; // optional: stored RateOfInterest rate_bp was read from
  created_at: string;
}

// ── Vol. III Ch. 26 — Accumulation of Money-Capital ──────────────────────────

// InterestCycleObservation mirrors credit.InterestCycleObservation (Vol. III Ch. 26).
// Records an interest-rate reading tied to a phase of the industrial cycle.
// phase: 1=Inactivity, 2=Revival, 3=Prosperity, 4=Overproduction, 5=Crisis.
export interface InterestCycleObservation {
  phase: IndustrialCyclePhase;             // 1..5
  interest_rate_bp: number;  // bp; >= 0
  period: string;
}

// LoanableCapitalSupply mirrors credit.LoanableCapitalSupply (Vol. III Ch. 26).
// Records the aggregate supply of loanable money-capital at the observed phase.
export interface LoanableCapitalSupply {
  amount: number;    // decimal pence; >= 0
  abundant: boolean; // true when supply exceeds demand
}

// IdleIndustrialCapital mirrors credit.IdleIndustrialCapital (Vol. III Ch. 26).
// Portion of industrial capital temporarily idle as money-capital.
export interface IdleIndustrialCapital {
  amount: number;      // decimal pence; >= 0
  description: string;
}

// AccumulationGap mirrors credit.AccumulationGap (Vol. III Ch. 26).
// Sets the growth of loanable money-capital against the growth of real capital;
// gap_bp is DERIVED server-side (money_growth_bp - real_growth_bp).
export interface AccumulationGap {
  gap_bp: number;      // bp; DERIVED: money_growth_bp - real_growth_bp
  description: string;
  money_growth_bp: number; // growth of loanable money-capital, bp; signed
  real_growth_bp: number;  // growth of real (productive) capital, bp; signed
}

// MoneyCapitalAccumulation mirrors credit.MoneyCapitalAccumulation (Vol. III Ch. 26).
// Persisted entity for an observation of money-capital accumulation across
// the industrial cycle. Invariants: phase ∈ {1..5}, interest_rate_bp >= 0,
// idle_capital.amount >= 0, loanable_supply.amount >= 0.
export interface MoneyCapitalAccumulation {
  id: string;
  name: string;
  cycle_observation: InterestCycleObservation;
  loanable_supply: LoanableCapitalSupply;
  idle_capital: IdleIndustrialCapital;
  gap: AccumulationGap;
  description: string;
  created_at: string;
}

// CreateMoneyCapitalAccumulationInput is the flat request body for
// POST /v1/credit/money-capital-accumulation.
export interface CreateMoneyCapitalAccumulationInput {
  name: string;
  phase: number;
  interest_rate_bp: number;
  period: string;
  loanable_amount: number;
  loanable_abundant: boolean;
  idle_amount: number;
  idle_description: string;
  gap_bp?: number; // ignored by the server: the gap is derived from the two growth rates
  gap_description: string;
  description: string;
  money_growth_bp: number;
  real_growth_bp: number;
}

// ── Vol. III Ch. 27 — The Role of Credit in Capitalist Production ─────────────

// Manager mirrors credit.Manager (Vol. III Ch. 27).
// wage_minutes > 0 — wages of superintendence, NOT profit of enterprise.
export interface Manager {
  name: string;
  title: string;
  wage_minutes: number; // > 0
}

// StockCompany mirrors credit.StockCompany (Vol. III Ch. 27).
// Invariant: total_capital == fixed_capital + floating_capital.
export interface StockCompany {
  id: string;
  name: string;
  fixed_capital: number;    // pence
  floating_capital: number; // pence
  total_capital: number;    // pence; == fixed + floating
  manager: Manager;
  annual_dividend: number;  // pence; profit received as interest; 0 = unstated
  dividend_rate_bp: number; // derived: dividend / total capital
  description: string;
  created_at: string;
}

// CreateStockCompanyInput is the request body for POST /v1/credit/stock-companies.
export interface CreateStockCompanyInput {
  name: string;
  fixed_capital: number;
  floating_capital: number;
  total_capital: number;
  manager_name: string;
  manager_title: string;
  manager_wage_minutes: number;
  annual_dividend?: number;
  description: string;
}

// CooperativeFactory mirrors credit.CooperativeFactory (Vol. III Ch. 27).
// Invariant: worker_owned == true.
export interface CooperativeFactory {
  id: string;
  name: string;
  worker_owned: boolean;    // always true
  worker_count: number;
  capital_advanced: number; // pence
  description: string;
  created_at: string;
}

// CreateCooperativeFactoryInput is the request body for POST /v1/credit/cooperative-factories.
export interface CreateCooperativeFactoryInput {
  name: string;
  worker_owned: boolean;
  worker_count: number;
  capital_advanced: number;
  description: string;
}

// ── Vol. III Ch. 28 — Medium of Circulation and Capital (Tooke and Fullarton) ─

// CreditReserveFund mirrors credit.ReserveFund (Vol. III Ch. 28). Named apart
// from circulation's ReserveFund: TypeScript merges same-named interfaces.
// amount >= 0 — cash reserve held against convertibility demands.
export interface CreditReserveFund {
  amount: number;        // pence; >= 0
  description: string;
}

// CurrencyObservation mirrors credit.CurrencyObservation (Vol. III Ch. 28).
// Invariants:
//   total_currency_outstanding > 0
//   coin_function_amount + capital_transfer_amount <= total_currency_outstanding
//   reserve_fund.amount >= 0
export interface CurrencyObservation {
  id: string;
  name: string;
  total_currency_outstanding: number; // pence; > 0
  coin_function_amount: number;       // pence; revenue expenditure (coin function)
  capital_transfer_amount: number;    // pence; productive-capital transfers
  reserve_fund: CreditReserveFund;
  description: string;
  created_at: string;
}

// CreateCurrencyObservationInput is the flat request body for
// POST /v1/credit/currency-observations.
export interface CreateCurrencyObservationInput {
  name: string;
  total_currency_outstanding: number;
  coin_function_amount: number;
  capital_transfer_amount: number;
  reserve_amount: number;
  reserve_description: string;
  description: string;
}

// ── Vol. III Ch. 30 — Money-Capital and Real Capital, I ──────────────────────

// AccumulationCorrespondence mirrors credit.AccumulationCorrespondence (Vol. III Ch. 30).
// The two growth rates MAY diverge — there is no equality invariant; either may be
// negative (the crisis configuration: money-capital grows while real capital shrinks).
export interface AccumulationCorrespondence {
  money_capital_growth_bp: number; // bp; may be positive or negative
  real_capital_growth_bp: number;  // bp; may be positive or negative
  corresponds: boolean;            // true when the two accumulations align
  explanation: string;
}

// CommercialCreditCircuit mirrors credit.CommercialCreditCircuit (Vol. III Ch. 30).
// A value type — the chain of bills producers draw on one another (spinner →
// weaver → manufacturer → exporter). total_bills_amount > 0.
export interface CommercialCreditCircuit {
  id: string;
  stages: string[];
  total_bills_amount: number; // pence; > 0
  description: string;
}

// RealCapitalAccumulation mirrors credit.RealCapitalAccumulation (Vol. III Ch. 30).
// Invariants:
//   phase ∈ {1,2,3,4,5}
//   credit_limit.reserve_capital >= 0
export interface RealCapitalAccumulation {
  id: string;
  name: string;
  phase: IndustrialCyclePhase; // 1..5
  accumulation_correspondence: AccumulationCorrespondence;
  credit_limit: {
    reserve_capital: number; // decimal pence; >= 0; the drawers' own reserve
    returns: { expected_days: number; actual_days: number }; // the second limit: the returns
    description: string;
  };
  commercial_credit_contracts: boolean;
  cause_is_money_scarcity: boolean;
  description: string;
  created_at: string;
}

// CreateRealCapitalAccumulationInput is the flat request body for
// POST /v1/credit/real-capital-accumulation.
export interface CreateRealCapitalAccumulationInput {
  expected_return_days?: number;
  actual_return_days?: number;
  name: string;
  phase: number;
  money_capital_growth_bp: number;
  real_capital_growth_bp: number;
  corresponds: boolean;
  correspondence_explanation: string;
  reserve_capital: number;
  credit_limit_description: string;
  commercial_credit_contracts: boolean;
  cause_is_money_scarcity: boolean;
  description: string;
}

// ── Vol. III Ch. 31 — Money-Capital and Real Capital, II ─────────────────────

// LoanCapitalVelocity mirrors credit.LoanCapitalVelocity (Vol. III Ch. 31).
// The same money lent repeatedly performs a larger mass of loan capital:
// loan_capital_created == money_amount × times_lent (the same £20 lent 5× = £100).
export interface LoanCapitalVelocity {
  money_amount: number;          // pence
  times_lent: number;            // >= 1
  loan_capital_created: number;  // = money_amount × times_lent
  // Purchases or payments the money served between the loans; lending alone
  // creates no loan capital, so intervening_purchases >= times_lent - 1.
  intervening_purchases: number;
}

// FloatingCapital mirrors credit.FloatingCapital (Vol. III Ch. 31).
// source: 1 = simple transformation of idle money into loan capital (inverse to
//   real accumulation); 2 = conversion of capital/revenue into money that becomes
//   loan capital (accompanies real accumulation); 3 = the technique of banking
//   (growth without real accumulation).
// Invariants: amount >= 0; loan_capital_velocity.times_lent >= 1;
//   circulation_reserve_saving.amount >= 0.
export interface FloatingCapital {
  id: string;
  name: string;
  amount: number; // pence; >= 0
  source: number; // 1, 2, 3 or 4
  loan_capital_velocity: LoanCapitalVelocity;
  circulation_reserve_saving: {
    amount: number; // pence; >= 0
    description: string;
  };
  description: string;
  created_at: string;
}

// CreateFloatingCapitalInput is the flat request body for
// POST /v1/credit/floating-capital. The velocity and reserve-saving sub-objects
// are flattened; loan_capital_created is derived server-side.
export interface CreateFloatingCapitalInput {
  name: string;
  amount: number;
  source: number;
  velocity_money_amount: number;
  velocity_times_lent: number;
  velocity_intervening_purchases: number; // >= velocity_times_lent - 1
  reserve_saving_amount: number;
  reserve_saving_description: string;
  description: string;
}

// ── Vol. III Ch. 32 — Money-Capital and Real Capital, III (Conclusion) ────────

// LoanCapitalOverstatement mirrors credit.LoanCapitalOverstatement (Vol. III Ch. 32).
// The gap between apparent (loanable money-capital) and real (productive)
// accumulation, in basis points. Always >= 0.
export interface LoanCapitalOverstatement {
  overstatement_pct: number; // basis points; >= 0
  description: string;
}

// MeansOfPaymentDemand mirrors credit.MeansOfPaymentDemand (Vol. III Ch. 32).
// In a crisis (phase 5) the demand for loan capital is a demand for means of
// payment (convertibility), not productive capital: is_productive_capital_demand
// is false.
export interface MeansOfPaymentDemand {
  id: string;
  phase: IndustrialCyclePhase; // 1..5
  amount: number; // pence
  is_productive_capital_demand: boolean;
  description: string;
}

// CapitalRelease mirrors credit.CapitalRelease (Vol. III Ch. 32).
// cause: 1 = input (raw-material) price fall; 2 = merchants' idle money;
//   3 = rentier-class savings; 4 = revenue passing through money form.
// The verdict follows the cause: a price-fall release promotes real accumulation
// (reinvested only says whether the opportunity is taken), merchant idle money
// obstructs it; for rentier savings and revenue it follows reinvested.
// Invariants: released_amount >= 0; loan_capital_overstatement.overstatement_pct
//   >= 0, and exactly 0 when cause == 1 (not applicable to a price-fall release).
export interface CapitalRelease {
  id: string;
  name: string;
  released_amount: number; // pence; >= 0
  cause: CapitalReleaseCause; // 1..4
  reinvested: boolean;
  loan_capital_overstatement: LoanCapitalOverstatement;
  description: string;
  created_at: string;
}

// CreateCapitalReleaseInput is the flat request body for
// POST /v1/credit/capital-release. The overstatement sub-object is flattened.
export interface CreateCapitalReleaseInput {
  name: string;
  released_amount: number;
  cause: number;
  reinvested: boolean;
  overstatement_pct: number;
  overstatement_description: string;
  description: string;
}

// ── Vol. III Ch. 29 — Component Parts of Bank Capital ────────────────────────

// BankCapitalComponentKind mirrors credit.BankCapitalComponentKind (Vol. III Ch. 29).
//   1=cash, 2=bill of exchange, 3=government bond, 4=stock, 5=mortgage.
export type BankCapitalComponentKind = 1 | 2 | 3 | 4 | 5;

// BankCapitalComponent mirrors credit.BankCapitalComponent (Vol. III Ch. 29).
export interface BankCapitalComponent {
  amount: number; // pence
  kind: BankCapitalComponentKind;
  description: string;
}

// BankCapital mirrors credit.BankCapital (Vol. III Ch. 29).
// Invariant: total_capital == cash_amount + securities_amount (server-computed).
export interface BankCapital {
  id: string;
  name: string;
  cash_amount: number;       // pence; gold + notes
  securities_amount: number; // pence; bills + public securities
  total_capital: number;     // DERIVED: cash + securities
  components: BankCapitalComponent[];
  description: string;
  created_at: string;
}

// CreateBankCapitalInput is the request body for POST /v1/credit/bank-capital.
export interface CreateBankCapitalInput {
  name: string;
  cash_amount: number;
  securities_amount: number;
  components: BankCapitalComponent[];
  description: string;
}

// FictitiousCapitalValuation mirrors credit.FictitiousCapitalValuation (Vol. III Ch. 29).
// Invariants:
//   interest_rate_bp > 0
//   market_value == roundHalfUp(annual_income*10000, interest_rate_bp)
//   market value moves inversely with the rate of interest
export interface FictitiousCapitalValuation {
  id: string;
  name: string;
  nominal_value: number;    // pence; face / par value
  annual_income: number;    // pence; yearly yield
  interest_rate_bp: number; // > 0; prevailing rate in bp
  dividend_rate_bp: number; // optional; for stocks, in bp
  market_value: number;     // DERIVED: roundHalfUp(income*10000, rate_bp)
  description: string;
  rate_of_interest_id?: string; // optional: stored RateOfInterest interest_rate_bp was read from
  created_at: string;
}

// CreateFictitiousCapitalValuationInput is the request body for
// POST /v1/credit/fictitious-capital-valuation.
export interface CreateFictitiousCapitalValuationInput {
  name: string;
  nominal_value: number;
  annual_income: number;
  interest_rate_bp: number;
  dividend_rate_bp: number;
  description: string;
  rate_of_interest_id?: string; // optional; sources interest_rate_bp (send 0 for the number)
}

// DepositEntry mirrors credit.DepositEntry (Vol. III Ch. 29) — a book-entry
// deposit; the purest form of fictitious bank capital. Value type only.
export interface DepositEntry {
  id: string;
  amount: number; // pence; >= 0
  description: string;
}

// ClearingHouseSettlement mirrors credit.ClearingHouseSettlement (Vol. III Ch. 33).
// The clearing house nets mutual claims among banks; only the balance is settled
// in actual money, so net_balance == money_used. The claims crossed out are
// total_claims - money_used (derived client-side). money_used <= total_claims.
export interface ClearingHouseSettlement {
  id: string;
  name: string;
  description: string;
  total_claims: number; // pence; > 0
  money_used: number;   // pence; >= 0, <= total_claims
  net_balance: number;  // pence; the balance settled in money == money_used
  created_at: string;
}

// CreateClearingHouseSettlementInput is the request body for
// POST /v1/credit/clearing-house-settlements.
export interface CreateClearingHouseSettlementInput {
  name: string;
  description: string;
  total_claims: number;
  money_used: number;
}

// NoteIssueConstraint mirrors credit.NoteIssueConstraint (Vol. III Ch. 34).
// Peel's Bank Act 1844 split the Bank of England into Issue and Banking departments;
// MaxNotes = GoldBacking + UnbackedLimit. Regime encodes the legal period.
export interface NoteIssueConstraint {
  id: string;
  name: string;
  regime: BankActRegime;          // 1=Pre-Act 1844, 2=Bank Act 1844, 3=Suspended
  max_notes: number;       // pence; gold_backing + unbacked_limit; 0 = no statutory maximum (regime 1)
  gold_backing: number;    // pence; >= 0
  unbacked_limit: number;  // pence; >= 0
  notes_beyond_max: number; // pence; >= 0
  description: string;
  created_at: string;
}

// CreateNoteIssueConstraintInput is the request body for
// POST /v1/credit/note-issue-constraints.
// max_notes is server-derived (gold_backing + unbacked_limit).
export interface CreateNoteIssueConstraintInput {
  name: string;
  regime: number;
  gold_backing: number;
  unbacked_limit: number;
  notes_beyond_max: number;
  description: string;
}

// GoldReserve mirrors credit.GoldReserve (Vol. III Ch. 35).
// The BoE gold reserve is the pivot of the credit system; a falling reserve
// raises the rate of exchange and triggers gold inflows to restore it.
export interface GoldReserve {
  id: string;
  name: string;
  amount: number;      // pence; central-bank gold stock
  description: string;
  created_at: string;
}

export interface CreateGoldReserveInput {
  name: string;
  amount: number;
  description: string;
}

// RateOfExchange mirrors credit.RateOfExchange (Vol. III Ch. 35).
// Tracks deviation from mint parity in basis points (signed; positive = above par).
// Determined by the balance of PAYMENTS, not the balance of trade.
export interface RateOfExchange {
  id: string;
  name: string;
  deviation_bp: number;  // signed basis points from mint parity
  description: string;
  created_at: string;
}

export interface CreateRateOfExchangeInput {
  name: string;
  deviation_bp: number;
  description: string;
}

// UsurersCapital mirrors credit.UsurersCapital (Vol. III Ch. 36).
// Usury's capital is the oldest antediluvian form of interest-bearing capital —
// it predates wage-labour and operates on simple commodity circulation alone.
// Under developed capitalism it is disciplined and subordinated to the
// general rate of profit through the credit system.
export interface UsurersCapital {
  id: string;
  name: string;
  stage: number;              // UsuryDevelopmentStage: 1=Antiquity, 2=Mediaeval, 3=Transition, 4=Subordinated
  wage_labour: boolean;       // false in pre-capitalist stages; true only when subordinated
  borrowers: string[];        // debtor classes (peasants, petty producers, nobles, etc.)
  interest_rate_bp: number | null; // basis points (2000 = 20%); null = unstated
  subordinated_to: string;    // empty unless stage=4; e.g. "industrial_capital"
  description: string;
  created_at: string;
}

export interface CreateUsurersCapitalInput {
  name: string;
  stage: number;
  wage_labour: boolean;
  borrowers: string[];
  interest_rate_bp: number | null;
  subordinated_to: string;
  description: string;
}

// LandParcel mirrors rent.LandParcel (Vol. III Ch. 37 — opens Part VI).
// fertility_grade: 1=A (worst, regulating) … 4=D (best).
export interface LandParcel {
  id: string;
  owner_id: string;
  fertility_grade: number;
  area_hectares: number;
  location: string;
  created_at: string;
}
export interface CreateLandParcelInput {
  owner_id: string;
  fertility_grade: number;
  area_hectares: number;
  location: string;
}
// GroundRent mirrors rent.GroundRent. form: 1=Differential, 2=Absolute, 3=Monopoly.
export interface GroundRent {
  money_circuit_id?: string; // bounds the claim to that circuit's realised surplus
  id: string;
  parcel_id: string;
  capitalist_id: string;
  land_owner_id: string;
  form: number;
  amount_labour_minutes: number;
  period_years: number;
  created_at: string;
}
export interface CreateGroundRentInput {
  money_circuit_id?: string; // bounds the claim to that circuit's realised surplus
  parcel_id: string;
  capitalist_id: string;
  land_owner_id: string;
  form: number;
  amount_labour_minutes: number;
  period_years: number;
}

// Vol. III Ch. 38 — Differential Rent: General Remarks
export interface PriceOfProductionSurplusProfit {
  id: string;
  capital_id: string;
  general_price_of_production_bp: number;
  individual_price_of_production_bp: number;
  surplus_profit_bp: number;
  created_at: string;
}
export interface CreatePoPSurplusProfitInput {
  capital_id: string;
  general_price_of_production_bp: number;
  individual_price_of_production_bp: number;
}
export interface MonopolisedNaturalForce {
  id: string;
  kind: string;
  is_monopolisable: boolean;
  parcel_id: string;
  created_at: string;
}
export interface CreateMonopolisedNaturalForceInput {
  kind: string;
  is_monopolisable: boolean;
  parcel_id: string;
}
export interface DifferentialRentRecord {
  id: string;
  parcel_id: string;
  surplus_profit_bp: number;
  annual_rent_labour_minutes: number;
  created_at: string;
}
export interface CreateDifferentialRentInput {
  parcel_id: string;
  surplus_profit_bp: number;
  annual_rent_labour_minutes: number;
}
export interface CapitalisedRentPrice {
  id: string;
  parcel_id: string;
  annual_rent_labour_minutes: number;
  interest_rate_bp: number;
  capitalised_price_labour_minutes: number;
  created_at: string;
}
export interface CreateCapitalisedRentPriceInput {
  parcel_id: string;
  annual_rent_labour_minutes: number;
  interest_rate_bp: number;
}

// Vol. III Ch. 39 — Differential Rent I
export type SoilGrade = 1 | 2 | 3 | 4;
export interface DifferentialRentIEntry {
  id: string;
  table_id: string;
  grade: SoilGrade;
  capital_advanced_bp: number;
  output_quarters: number;
  price_of_production_bp: number;
  surplus_product_qtrs: number;
  money_rent_bp: number;
  created_at: string;
}
export interface DifferentialRentITable {
  id: string;
  description: string;
  total_rental_bp: number;
  regulating_grade: SoilGrade;
  created_at: string;
}
export interface DifferentialRentITableWithEntries {
  table: DifferentialRentITable;
  entries: DifferentialRentIEntry[];
}
export interface LocationRentFactor {
  id: string;
  parcel_id: string;
  transport_cost_bp: number;
  rent_equivalent_bp: number;
  created_at: string;
}
export interface CreateDifferentialRentIEntryInput {
  grade: SoilGrade;
  capital_advanced_bp: number;
  output_quarters: number;
  price_of_production_bp: number;
}
export interface CreateDifferentialRentITableInput {
  description: string;
  entries: CreateDifferentialRentIEntryInput[];
}
export interface CreateLocationRentFactorInput {
  parcel_id: string;
  transport_cost_bp: number;
  rent_equivalent_bp: number;
}

// Vol. III Ch. 40 — Differential Rent II
export interface SuccessiveInvestment {
  id: string;
  parcel_id: string;
  tranche_number: number;
  capital_bp: number;
  output_quarters: number;
  surplus_profit_bp: number;
  created_at: string;
}
export interface DifferentialRentIITable {
  id: string;
  parcel_id: string;
  total_capital_bp: number;
  total_output_quarters: number;
  total_surplus_profit_bp: number;
  total_rent_bp: number;
  tenant_surplus_profit_bp: number;
  rent_per_acre_bp: number;
  lease_term_id?: string;
}
export interface DifferentialRentIITableWithInvestments {
  table: DifferentialRentIITable;
  investments: SuccessiveInvestment[];
}
export interface LeaseTerm {
  id: string;
  parcel_id: string;
  start_year: number;
  duration_years: number;
  fixed_rent_bp: number;
  created_at: string;
}
export interface CreateSuccessiveInvestmentInput {
  parcel_id: string;
  /** The DR I table whose regulating soil the tranche is measured against. */
  dr1_table_id: string;
  tranche_number: number;
  capital_bp: number;
  output_quarters: number;
}
export interface CreateLeaseTermInput {
  parcel_id: string;
  start_year: number;
  duration_years: number;
  fixed_rent_bp: number;
}

// Vol. III Ch. 41 — DR II Constant Price
export type CapitalProductivityCase = 1 | 2 | 3 | 4;
export interface DifferentialRentIIOutcome {
  id: string;
  parcel_id: string;
  case: CapitalProductivityCase;
  additional_capital_bp: number;
  new_rent_per_acre_bp: number;
  total_rental_bp: number;
  rate_of_surplus_profit_bp: number;
  created_at: string;
}
export interface CreateDifferentialRentIIOutcomeInput {
  case: CapitalProductivityCase;
  investments: Array<{
    parcel_id: string;
    tranche_number: number;
    capital_bp: number;
    output_quarters: number;
    surplus_profit_bp: number;
  }>;
}
export interface IntensiveExtensiveComparison {
  id: string;
  intensive_rent_per_acre_bp: number;
  extensive_rent_per_acre_bp: number;
  total_capital_bp: number;
  total_rental_same_bp: number;
  created_at: string;
}
export interface CreateIntensiveExtensiveComparisonInput {
  intensive_rent_per_acre_bp: number;
  extensive_rent_per_acre_bp: number;
  total_capital_bp: number;
  total_rental_same_bp: number;
}

// Vol. III Ch. 42 — DR II Falling Price of Production
export type FallingPriceVariant = 1 | 2 | 3;
export interface SoilExclusionEvent {
  id: string;
  excluded_grade: number;
  new_regulating_grade: number;
  /** 0 on events recorded before the old price was kept. */
  old_price_of_production_bp: number;
  new_price_of_production_bp: number;
  /** Variant III: soil A's whole price of production and output, when none is excluded. */
  regulator_price_of_production_bp?: number;
  regulator_output_quarters?: number;
  created_at: string;
}
export interface FallingPriceDR2Outcome {
  id: string;
  variant: FallingPriceVariant;
  exclusion_event_id: string;
  total_money_rental_bp: number;
  total_grain_rent_qtrs: number;
  total_output_quarters: number;
  total_capital_bp: number;
  /** The rent before the price fell; 0 when not recorded. */
  baseline_grain_rent_qtrs: number;
  baseline_money_rental_bp: number;
  created_at: string;
}
export interface NormalCapitalPerAcre {
  id: string;
  period_label: string;
  capital_per_acre_bp: number;
  created_at: string;
}
export interface CreateSoilExclusionEventInput {
  excluded_grade: number;
  new_regulating_grade: number;
  old_price_of_production_bp: number;
  new_price_of_production_bp?: number;
  regulator_tranches?: Array<{ price_of_production_bp: number; output_quarters: number }>;
}
export interface CreateFallingPriceDR2OutcomeInput {
  variant: FallingPriceVariant;
  exclusion_event_id: string;
  investments: Array<{
    parcel_id: string;
    capital_bp: number;
    output_quarters: number;
    grain_rent_qtrs: number;
  }>;
  baseline_grain_rent_qtrs?: number;
}
export interface CreateNormalCapitalPerAcreInput {
  period_label: string;
  capital_per_acre_bp: number;
}

// Vol. III Ch. 43 — DR II Rising Price of Production
export type RisingPriceVariant = 1 | 2 | 3 | 4 | 5 | 6;
export interface RisingPriceDR2Outcome {
  id: string;
  variant: RisingPriceVariant;
  total_capital_shillings: number;
  /** Old pence, 12 to the shilling. */
  total_rent_pence: number;
  total_output_bushels: number;
  /** Old pence, 12 to the shilling: 7½s = 90. */
  price_per_bushel_pence: number;
  created_at: string;
}
export interface CreateRisingPriceDR2OutcomeInput {
  variant: RisingPriceVariant;
  total_capital_shillings: number;
  /** Old pence, 12 to the shilling. */
  total_rent_pence: number;
  total_output_bushels: number;
  /** Old pence, 12 to the shilling: 7½s = 90. */
  price_per_bushel_pence: number;
}
export interface RentSequence {
  id: string;
  base_rent: number;
  increment: number;
  num_grades: number;
  created_at: string;
}
export interface CreateRentSequenceInput {
  base_rent: number;
  increment: number;
  num_grades: number;
}
export interface CreateRentSequenceResponse extends RentSequence {
  sequence: number[];
}
export interface EngelsTableEntry {
  id: string;
  table_number: number;
  soil_grade_label: string;
  output_bushels: number;
  rent_pence: number;
  capital_shillings: number;
  created_at: string;
}
export interface CreateEngelsTableEntryInput {
  table_number: number;
  soil_grade_label: string;
  output_bushels: number;
  rent_pence: number;
  capital_shillings: number;
}

// Vol. III Ch. 44 — Differential Rent on the Worst Cultivated Soil
export type RentEmergenceMechanism = 1 | 2 | 3;
export interface RentOnWorstSoil {
  id: string;
  parcel_id: string;
  mechanism: RentEmergenceMechanism;
  old_price_of_production_bp: number;
  new_price_of_production_bp: number;
  rent_per_acre_bp: number;
  total_output_quarters?: number;
  total_price_of_production_bp?: number;
  created_at: string;
}
export interface CreateRentOnWorstSoilInput {
  parcel_id: string;
  mechanism: RentEmergenceMechanism;
  old_price_of_production_bp: number;
  new_price_of_production_bp: number;
  /** Mechanism 2 only: A's whole output (1/100 qr) and price of production. */
  total_output_quarters?: number;
  total_price_of_production_bp?: number;
}
export interface SoilImprovementCapital {
  id: string;
  parcel_id: string;
  capital_invested_bp: number;
  productivity_gain_bp: number;
  amortisation_years: number;
  amortised_years: number;
  created_at: string;
}
export interface CreateSoilImprovementCapitalInput {
  parcel_id: string;
  capital_invested_bp: number;
  productivity_gain_bp: number;
  amortisation_years: number;
  amortised_years: number;
}
export interface RegulatingPriceShift {
  id: string;
  from_grade: number;
  to_grade: number;
  old_price_bp: number;
  new_price_bp: number;
  created_at: string;
}
export interface CreateRegulatingPriceShiftInput {
  from_grade: number;
  to_grade: number;
  old_price_bp: number;
  new_price_bp: number;
}

// Vol. III Ch. 45 — Absolute Ground-Rent
export interface AgriculturalComposition {
  id: string;
  constant_capital_bp: number;
  variable_capital_bp: number;
  composition_ratio_bp: number;
  social_average_ratio_bp: number;
  is_below_average: boolean;
  created_at: string;
}
export interface CreateAgriculturalCompositionInput {
  constant_capital_bp: number;
  variable_capital_bp: number;
  social_average_ratio_bp: number;
}
export interface ValuePriceGap {
  id: string;
  product_id: string;
  value_labour_minutes: number;
  price_of_production_labour_minutes: number;
  gap_labour_minutes: number;
  created_at: string;
}
export interface CreateValuePriceGapInput {
  product_id: string;
  value_labour_minutes: number;
  price_of_production_labour_minutes: number;
}
export interface AbsoluteRent {
  id: string;
  parcel_id: string;
  value_price_gap_id: string;
  /** Empty on records from before the composition was kept. */
  agricultural_composition_id: string;
  surplus_value_labour_minutes: number;
  average_profit_labour_minutes: number;
  absolute_rent_labour_minutes: number;
  created_at: string;
}
export interface CreateAbsoluteRentInput {
  parcel_id: string;
  value_price_gap_id: string;
  agricultural_composition_id: string;
  surplus_value_labour_minutes: number;
  average_profit_labour_minutes: number;
  /** The part of the excess taken as rent; omitted, the whole of it. */
  absolute_rent_labour_minutes?: number;
}
export interface AbsoluteRentLimit {
  id: string;
  max_rent_labour_minutes: number;
  actual_rent_labour_minutes: number;
  is_at_limit: boolean;
  created_at: string;
}
export interface CreateAbsoluteRentLimitInput {
  max_rent_labour_minutes: number;
  actual_rent_labour_minutes: number;
}
export interface GeneralRateExclusionInput {
  spheres: Array<{ name: string; c: number; v: number; s_rate: number }>;
  agricultural_capital: number;
  agricultural_surplus_value: number;
  rent_taken?: number;
}
export interface GeneralRateExclusion {
  general_rate_bp: number;
  agricultural_capital: number;
  agricultural_surplus_value: number;
  average_profit_at_general_rate: number;
  rent_labour_minutes: number;
  equalised_excess_labour_minutes: number;
  rent_enters_general_rate: boolean;
}

// Vol. III Ch. 46 — Building Site Rent, Rent in Mining, Price of Land
export type LandPriceScenarioKind = 1 | 2 | 3 | 4 | 5;
export interface BuildingSiteRent { id: string; parcel_id: string; location_grade: number; annual_rent_labour_minutes: number; lease_term_years: number; improved_annual_rent_labour_minutes?: number; created_at: string; }
export interface CreateBuildingSiteRentInput { parcel_id: string; location_grade: number; annual_rent_labour_minutes: number; lease_term_years: number; improved_annual_rent_labour_minutes?: number; }
export interface MiningRent { id: string; parcel_id: string; ore_grade: number; annual_rent_labour_minutes: number; surplus_profit_bp: number; created_at: string; }
export interface CreateMiningRentInput { parcel_id: string; ore_grade: number; annual_rent_labour_minutes: number; surplus_profit_bp: number; }
export interface MonopolyPriceRent { id: string; parcel_id: string; product_kind: string; value_labour_minutes: number; monopoly_sale_price_labour_minutes: number; monopoly_rent_labour_minutes: number; created_at: string; }
export interface CreateMonopolyPriceRentInput { parcel_id: string; product_kind: string; value_labour_minutes: number; monopoly_sale_price_labour_minutes: number; }
export interface LandPriceScenario { id: string; kind: LandPriceScenarioKind; parcel_id: string; old_annual_rent_bp: number; new_annual_rent_bp: number; old_interest_rate_bp: number; new_interest_rate_bp: number; old_incorporated_interest_bp: number; new_incorporated_interest_bp: number; old_product_price_bp: number; new_product_price_bp: number; old_capital_bp: number; new_capital_bp: number; old_land_price_bp: number; new_land_price_bp: number; created_at: string; }
export interface CreateLandPriceScenarioInput { kind: LandPriceScenarioKind; parcel_id: string; old_annual_rent_bp: number; new_annual_rent_bp: number; old_interest_rate_bp: number; new_interest_rate_bp: number; old_incorporated_interest_bp?: number; new_incorporated_interest_bp?: number; old_product_price_bp?: number; new_product_price_bp?: number; old_capital_bp?: number; new_capital_bp?: number; }

// Vol. III Ch. 47 — Genesis of Capitalist Ground-Rent
export type RentFormStage = 1 | 2 | 3 | 4;
export interface RentHistoricalForm { id: string; stage: RentFormStage; name: string; coercion_kind: string; surplus_form: string; example_region: string; example_period: string; created_at: string; }
/** The three distinct parties capitalist ground-rent (stage 4) presupposes; required for stage 4. */
export interface ThreeClassSeparation { landowner_id: string; capitalist_id: string; labourer_id: string; }
export interface CreateRentHistoricalFormInput { stage: RentFormStage; name: string; coercion_kind: string; surplus_form: string; example_region: string; example_period: string; classes?: ThreeClassSeparation; }
/** The fork out of money-rent; "" on every other transition. */
export type OutcomeBranch = "capitalist_tenancy" | "peasant_freehold" | "";
export interface HistoricalRentTransition { id: string; from_stage: RentFormStage; to_stage: RentFormStage | 0; preconditions: string; driving_force: string; outcome_branch: OutcomeBranch; created_at: string; }
export interface CreateHistoricalRentTransitionInput { from_stage: RentFormStage; to_stage: RentFormStage | 0; preconditions: string; driving_force: string; outcome_branch?: OutcomeBranch; }
export interface SmallPeasantProduction { id: string; parcel_id: string; landowner_id: string; capitalist_id: string; labourer_id: string; total_income_bp: number; rent_component_bp: number; profit_component_bp: number; wages_component_bp: number; is_conflated: boolean; created_at: string; }
export interface CreateSmallPeasantProductionInput extends ThreeClassSeparation { parcel_id: string; rent_component_bp: number; profit_component_bp: number; wages_component_bp: number; }

// Vol. III Ch. 48 — The Trinity Formula
export type RevenueSourceKind = 1 | 2 | 3;
export interface RevenueStream { id: string; source: RevenueSourceKind; apparent_revenue: number; actual_source: number; is_fetishised: boolean; created_at: string; }
export interface TrinityFormula { id: string; capital_stream_id: string; land_stream_id: string; labour_stream_id: string; total_surplus_value: number; total_apparent_revenue: number; created_at: string; }
export interface RevenueFetishForm { id: string; source: RevenueSourceKind; surface_formula: string; real_relation: string; mystification_kind: string; created_at: string; }
export interface TrinityStreamInput { apparent_revenue: number; actual_source: number; is_fetishised: boolean; }
/** total_surplus_value is the surplus-value that profit after rent and ground-rent divide. */
export interface CreateTrinityFormulaInput { total_surplus_value: number; capital_stream: TrinityStreamInput; land_stream: TrinityStreamInput; labour_stream: TrinityStreamInput; }
export interface TrinityFormulaResponse { formula: TrinityFormula; streams: RevenueStream[]; }

// Vol. III Ch. 49 — Concerning the Analysis of the Process of Production
export interface AnnualValueComposition { id: string; constant_capital_labour_minutes: number; variable_capital_labour_minutes: number; surplus_value_labour_minutes: number; total_value_labour_minutes: number; new_value_labour_minutes: number; created_at: string; }
export interface RevenueLimit { id: string; composition_id: string; max_distributable_revenue_lm: number; constant_capital_replacement: number; created_at: string; }
export interface AnnualCompositionResponse { composition: AnnualValueComposition; revenue_limit: RevenueLimit; }
export interface CreateAnnualCompositionInput { constant_capital_labour_minutes: number; variable_capital_labour_minutes: number; surplus_value_labour_minutes: number; }
export interface SurplusValuePartition { id: string; composition_id: string; total_surplus_value_lm: number; profit_enterprise_lm: number; interest_lm: number; ground_rent_lm: number; residual_surplus_lm: number; created_at: string; }
export interface CreateSurplusPartitionInput { composition_id: string; profit_enterprise_lm: number; interest_lm: number; ground_rent_lm: number; residual_surplus_lm: number; }

// Vol. III Ch. 50 — Illusions Created by Competition
export interface CompetitionIllusion { id: string; name: string; surface_appearance: string; real_relation: string; produced_by: string; created_at: string; }
export interface CostPriceFetish { id: string; constant_capital: number; variable_capital: number; cost_price: number; profit: number; actual_value: number; created_at: string; }
export interface CreateCostPriceFetishInput { constant_capital: number; variable_capital: number; profit: number; }
export interface AnnualRevenueAccount { id: string; new_value_created_lm: number; wages_share_lm: number; profit_and_rent_share_lm: number; constant_capital_lm: number; total_social_product_lm: number; created_at: string; }
export interface CreateAnnualRevenueAccountInput { constant_capital_lm: number; wages_share_lm: number; profit_and_rent_share_lm: number; new_value_created_lm?: number; }
export interface ValueAppearanceContrast { id: string; illusion_id: string; surface: string; reality: string; created_at: string; }

// Vol. III Ch. 51 — Distribution Relations and Production Relations
export interface ProductionRelationBasis { id: string; name: string; characteristic_feature: string; is_historically_specific: boolean; created_at: string; }
export interface DistributionRelation { id: string; form: string; production_basis_id: string; apparent_character: string; real_character: string; corresponds_to_surplus_form: string; created_at: string; }
export interface HistoricalTransience { id: string; distribution_form_id: string; mode_of_production: string; precondition: string; succeeding_form: string; created_at: string; }
export interface ProductiveForceContradiction { id: string; productive_force: string; social_form: string; contradiction_nature: string; crisis_signal: string; created_at: string; }
export interface CreateProductiveForceContradictionInput { productive_force: string; social_form: string; contradiction_nature: string; crisis_signal: string; }

// Vol. III Ch. 52 — Classes
export interface SocialClass { id: string; name: string; relation_to_means_of_production: string; primary_revenue_form: string; historical_precondition: string; created_at: string; }
export interface ClassIncomeSource { id: string; class_id: string; revenue_form: string; surplus_value_component_bp: number; created_at: string; }
export interface ClassTendency { id: string; class_id: string; description: string; direction: string; created_at: string; }
export interface ClassAmbiguity { id: string; intermediate_group: string; income_source: string; why_not_a_class: string; created_at: string; }
export interface SocialClassDetail { class: SocialClass; income_sources: ClassIncomeSource[]; tendencies: ClassTendency[]; }

// --- Atlas Observatory (simulation-engine: GET /v1/observatory/snapshot) ---

export interface FieldCapital {
  id: string;
  name: string;
  total_pence: number;
  money_pence: number;
  production_pence: number;
  commodity_pence: number;
  cost_price_pence: number;
  surplus_pence: number;
  constant_pence: number;
  variable_pence: number;
  surplus_rate_bp: number; // its own s′, not the average
  profit_pence: number; // what it receives of Σs − rent
  status: string;
  turnover_number: number; // turnovers a year of the circulating capital
  fixed_pence: number;
  circulating_pence: number; // the advance that keeps materials and wages in motion
  annual_surplus_rate_bp: number; // s′ × n
  turnover_days: TurnoverDays;
  merchant_capital_pence: number; // part of total_pence
  merchant_profit_pence: number; // part of profit_pence
  average_profit_pence: number; // equals profit_pence at full mobility
  rent_pence: number; // paid to landowners, by farming alone
  department: Department;
  opening_share_bp: number; // of the total capital
  share_bp: number;
  growth_ppm: number; // its capital now ÷ at the opening
  invested_from_others_pence: number; // new capital received less its own accumulated profit
  firms: Firm[]; // the capitals the trade is divided into; they sum to total_pence
}

// One of the capitals of a trade (Vol. I Ch. 25 §2).
export interface Firm {
  number: number; // in the order of founding within the trade
  pence: number;
  share_bp: number; // of the capital of the trade
  founded_year: number; // 0 for those standing at the opening
}

export interface Centralisation {
  series: CentralisationYear[]; // since the opening, thinned
  events: FirmEvent[]; // the latest, oldest first
}

export interface CentralisationYear {
  period: number;
  capitals: number;
  largest_share_bp: number; // in its trade, averaged over the trades
  absorbed: number; // since the opening
  founded: number;
}

export interface FirmEvent {
  period: number;
  trade: string; // the id of the trade's capital
  name: string;
  number: number;
  by: number; // the capital that absorbed it; 0 for a new capital
  pence: number;
}

export type Department = "I" | "II";

// One turnover, 360 ÷ n days, by phase. The selling days fix the merchant's
// capital and the bills due; the rest is illustrative.
export interface TurnoverDays {
  work: number;
  nature: number;
  stock: number;
  sell: number;
  buy: number;
}

export interface AggregateVitals {
  total_social_capital_pence: number;
  cost_price_pence: number;
  surplus_pence: number;
  avg_rate_of_profit_bp: number; // (s − rent) ÷ capital: what capitals draw
  surplus_rate_on_capital_bp: number; // s ÷ capital: the rate whose fall is a law
  capital_mobility_bp: number; // 10000 = profits fully equalised
}

export interface GeneralLawTrendPoint {
  period: number;
  wage_pence: number;
  rate_of_exploitation_bp: number;
  reserve_army_count: number;
  organic_composition_bp: number;
}

export interface AbodeReadout {
  total_variable_pence: number;
  total_surplus_pence: number;
  rate_of_exploitation_bp: number;
  necessary_labour_minutes: number;
  surplus_labour_minutes: number;
  organic_composition_bp: number;
  reserve_army_count: number;
  reserve_army_pressure_bp: number;
  employed_count: number;
  wage_pence: number;
  total_population: number;
  surplus_rate_base_bp: number;
  base_wage_pence: number;
  accumulation_rate_bp: number;
  law_series: GeneralLawTrendPoint[];
}

export interface LeverUpdate {
  surplus_rate_base_bp?: number;
  base_wage_pence?: number;
  accumulation_rate_bp?: number;
  capital_mobility_bp?: number;
  landed_power_bp?: number;
  yield_fall_bp?: number;
}

export interface LeverState {
  surplus_rate_base_bp: number;
  base_wage_pence: number;
  accumulation_rate_bp: number;
  capital_mobility_bp: number;
  landed_power_bp: number;
  yield_fall_bp: number;
}

// --- Atlas Observatory — deeper strata (Vol II + Vol III) ---

export interface DeptCVS {
  c: number;
  v: number;
  s: number;
}

export interface CirculationSnapshot {
  departments: { I: DeptCVS; II: DeptCVS };
  keystone_exchange_pence: number; // what the people of I buy from II
  dept_ii_constant_pence: number; // what II buys from I
  accumulation_rate_bp: number;
  extended: boolean;
  plant_by_age: number[]; // by completed years of use
  plant_awaiting_pence: number;
  hoard_pence: number;
  hoarded_pence: number; // this year, net; may be negative
  cycle_series: CycleYear[];
  money_series: MoneyYear[]; // the same years
  freed_by_ten_days_pence: number; // if every trade sold ten days sooner
  accumulated_pence: number; // this year's profit; more than the rate where goods to consume run short
  standing_share_bp: number; // of the product, made by Department I
  called_for_share_bp: number; // the same, as sales call for it
  reserves_pence: number; // put aside as the year closes
  unspent_pence: number; // incomes that found no goods, of all years
  money_put_aside_pence: number; // the two, less the unsold goods
  market_series: MarketYear[];
}

// A year of exchange between the departments (Vol. II Ch. 20–21).
export interface MarketYear {
  period: number;
  I: DeptMarket;
  II: DeptMarket;
  supplied_ppm: number; // of the plant and new materials wanted
  crisis: boolean;
  crashed_departments: Department[];
}

export interface DeptMarket {
  made_pence: number;
  wanted_pence: number;
  bought_pence: number;
  written_off_pence: number;
  unsold_pence: number; // as the year closes
  closed_pence: number; // the capital of works closed in a crash
}

// The money form of all capitals at the start of a year (Vol. II Ch. 2, 8, 15).
export interface MoneyYear {
  period: number;
  purchase_pence: number; // for materials and labour-power
  wear_pence: number; // recovered from plant in use
  awaiting_pence: number; // recovered from plant that was scrapped in a crisis or could not be replaced
  hoard_pence: number;
  crisis: boolean;
}

export interface CycleYear {
  period: number;
  advanced_pence: number;
  renewed_pence: number;
  invested_pence: number;
  crisis: boolean;
}

export interface CrisisRecord {
  period: number;
  destroyed_pence: number;
  advanced_pence: number;
  rate_before_bp: number;
  rate_bp: number;
  rate_after_bp: number; // 0 until the next year
}

// One year of the run; the last point is the present. A long run is thinned, so
// years of crisis may be missing.
export interface DistSeriesPoint {
  period: number;
  pprime_bp: number;
  profit_mass_pence: number;
  composition_bp: number;
  crisis: boolean;
  without_causes_bp: number; // the rate without the counteracting causes (Vol. III Ch. 14)
}

export interface CreditYear {
  period: number;
  pprime_bp: number; // the rate of profit after rent
  interest_ppm: number | null; // of the total capital, in millionths
  average_interest_ppm: number | null;
  idle_money_pence: number;
  advanced_pence: number;
  share_price_pence: number | null;
  stock_price_pence: number | null;
  crisis: boolean;
}

export interface TrinityRevenues {
  wages_pence: number;
  profit_pence: number; // interest and profit of enterprise
  rent_pence: number;
  interest_pence: number;
  enterprise_pence: number;
}

// Vol. III Ch. 37–46: ground-rent. Farming invests in turn on soils of unequal
// fertility; the worst investment in use regulates the price.
export interface RentSoil {
  id: string; // "A" to "E", worst first
  bushels: number;
}

export interface RentInvestment {
  soil: string;
  order: number; // 1 for the first on its soil
  capital_pence: number; // at opening prices of plant
  yield_thousandths: number; // of a bushel, for equal capital
  differential_rent_pence: number;
  absolute_rent_pence: number;
}

export interface RentYear {
  period: number;
  rent_pence: number;
  surplus_pence: number;
  grain_price_ppm: number; // against the opening
  land_price_pence: number | null;
  crisis: boolean;
}

export interface RentSnapshot {
  soils: RentSoil[]; // empty without farming, like investments
  investments: RentInvestment[]; // best first; the last regulates the price
  regulating_yield_thousandths: number;
  differential_pence: number;
  absolute_pence: number;
  absolute_limit_pence: number; // at the full power of landed property
  total_rent_pence: number;
  value_pence: number; // of the farm's yearly product
  cost_pence: number;
  average_profit_pence: number; // on the farm's capital
  price_pence: number; // at which the product sells
  price_index_ppm: number; // of grain, against the opening
  reduced: boolean; // the rents reckoned exceeded all surplus-value and were cut to it
  land_price_pence: number | null; // null without an average rate of interest above 0
  landed_power_bp: number;
  yield_fall_bp: number; // from one investment on a soil to the next, at most 1000
  series: RentYear[]; // the last 60 years, never thinned
}

export interface DistributionSnapshot {
  general_rate_bp: number; // after rent
  merchant_capital_pence: number;
  merchant_profit_pence: number;
  producers_rate_bp: number; // (s − rent) ÷ the producers' capital alone
  idle_money_pence: number; // the hoards as the year opens
  loanable_pence: number; // with the year's accumulation
  bills_due_pence: number; // met in money only in a crisis
  interest_pence: number;
  enterprise_pence: number; // s − rent − interest
  // The rates are null without idle money, the prices without an average rate above 0.
  interest_share_bp: number | null; // of the profit left after rent
  interest_rate_bp: number | null;
  average_interest_ppm: number | null; // of ten years, in millionths
  share_price_pence: number | null; // a share of £100 in the total capital
  stock_price_pence: number | null; // a government stock paying £3 a year
  fictitious_pence: number | null; // all titles, if the whole capital were held in shares
  credit_series: CreditYear[]; // the last 60 years, never thinned
  dist_series: DistSeriesPoint[];
  crises: CrisisRecord[]; // every crisis of the run, never thinned
  rent: RentSnapshot;
  trinity: TrinityRevenues;
}

export interface ObservatorySnapshot {
  tick: number;
  running: boolean;
  interval_ms: number;
  capitals: FieldCapital[];
  aggregate: AggregateVitals;
  abode: AbodeReadout;
  circulation: CirculationSnapshot;
  distribution: DistributionSnapshot;
  centralisation: Centralisation;
}

export interface EngineStatus {
  running: boolean;
  tick: number;
  last_tick_at?: string;
  interval_ms: number;
  tickers: string[];
}

export interface EngineTick {
  id: string;
  sequence: number;
  occurred_at: string;
  duration_ms: number;
  tickers_run: number;
  entities_advanced: number;
  error_count: number;
}
