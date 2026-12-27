import type {
  MoneyCircuit,
  CreateMoneyCircuitInput,
  ProductiveState,
  MoneyCircuitCommodityCapital,
  Realisation,
  CircuitMoment,
  ExtendedReproductionInput,
  ExtendedReproductionResult,
  RepaymentPeriodInput,
  RepaymentPeriodResult,
  SimpleReproductionInput,
  SimpleReproductionResult,
  SplitSurplusInput,
  SplitSurplusResult,
  Agent,
  AgentCircuitLeg,
  CapitalCircuit,
  CapitalCompositionResult,
  Circuit,
  CircuitProof,
  Commodity,
  ComputeCircuitInput,
  ComputePriceInput,
  CreateAgentCircuitInput,
  CreateAgentInput,
  CreateCircuitInput,
  CreateCommodityInput,
  CreateExchangeInput,
  CreateHoardInput,
  CreateLabourCapitalistInput,
  CreateLabourPowerOfferingInput,
  CreateLabourPowerPurchaseInput,
  CreateLabourWorkerInput,
  CreateOfferInput,
  CreateOwnerInput,
  CreatePaymentObligationInput,
  CreateProductionAccountInput,
  CreateWorldMoneyTransferInput,
  DecomposeCapitalInput,
  DecomposeCapitalResult,
  Exchange,
  ExchangeRatio,
  ExchangeSimulation,
  Hoard,
  LabourCapitalist,
  LabourPowerOffering,
  LabourPowerPurchase,
  LabourWorker,
  MoneyCommodity,
  Offer,
  Owner,
  PaymentObligation,
  Price,
  ProductionAccountResult,
  RateOfSurplusValueInput,
  RateOfSurplusValueResult,
  ProductPartsInput,
  ProductPartsResult,
  WorkingDayRevisionInput,
  WorkingDayRevisionResult,
  SimulateExchangeInput,
  SocialRelations,
  UniversalEquivalent,
  UpdateAgentInput,
  UpdateCommodityInput,
  ValueResponse,
  WorldMoneyTransfer,
  RunLabourProcessInput,
  RunLabourProcessResult,
  CreateWorkingDayInput,
  ValidateWorkingDayInput,
  ValidateWorkingDayResponse,
  WorkingDayResponse,
  CreateRelayScheduleInput,
  RelaySchedule,
  ComputeMassInput,
  ThirdLawInput,
  ThirdLawResult,
  SurplusLimitsResponse,
  SurplusValueSnapshot,
  ProductionWorkingDay,
  ShortenWorkingDayResponse,
  ProductionRateResult,
  ExtraSurplusValueResult,
  RecordWorkingDayInput,
  ShortenWorkingDayInput,
  ExtraSurplusValueInput,
  Cooperation,
  CreateCooperationInput,
  CollectiveWorkingDayResult,
  AverageSocialLabourResult,
  MinimumCapitalInput,
  MinimumCapitalResult,
  CommonUseEconomyInput,
  CommonUseSaving,
  Manufacture,
  CreateManufactureInput,
  ProportionalGroupSizeResult,
  ManufactureMinimumCapitalResult,
  ManufactureForm,
  Machine,
  CreateMachineInput,
  CreateFactoryInput,
  Factory,
  MachineWearResponse,
  FactoryTickResult,
  RelativeSurplusInput,
  RelativeSurplusFromSourceInput,
  RelativeSurplusResult,
  FactoryTick,
  AbsoluteSurplusValueInput,
  AbsoluteSurplusValueResult,
  LabourScenarioInput,
  LabourScenarioResult,
  LabourScenarioCompareInput,
  ChangeAttribution,
  NominalWageComputeInput,
  NominalWageComputeResult,
  RelativeSurplusValueInput,
  RelativeSurplusValueResult,
  SurplusValueRateResult,
  RatesOfSurplusValueInput,
  RatesOfSurplusValueResult,
  CreateWageFormInput,
  WageForm,
  ComputeHourlyPriceInput,
  HourlyPriceOfLabour,
  CreateWorkingSessionInput,
  WorkingSession,
  ComputePiecePriceInput,
  ComputePiecePriceResult,
  CreatePieceWageInput,
  PieceWage,
  PiecePricePoint,
  RepricePieceWageInput,
  RepricePieceWageResult,
  CreateSubContractInput,
  SubContract,
  NationalIntensity,
  DayWage,
  StandardisedWage,
  WageComparison,
  RegisterIntensityInput,
  RegisterDayWageInput,
  OrganicCompositionInput,
  OrganicCompositionResult,
  LabourDemandInput,
  LabourDemandResult,
  ReserveArmyInput,
  ReserveArmyResult,
  GeneralLawScenarioInput,
  GeneralLawScenarioResult,
  HistoricalStage,
  HistoricalStageInput,
  SeedScenarioInput,
  SeedScenarioResult,
  EnclosureEvent,
  EnclosureEventInput,
  ExpropriationEpisodes,
  WageStatute,
  WageStatuteInput,
  VagrancyLaw,
  VagrancyLawInput,
  StatutoryWage,
  LabourDisciplineRegime,
  FarmTenure,
  FarmTenureInput,
  RealRentResult,
  DomesticIndustryInput,
  DomesticIndustry,
  MarketFormationInput,
  MarketFormation,
  HomeMarketSize,
  CapitalOriginInput,
  CapitalOrigin,
  ColonialTransferInput,
  ColonialTransfer,
  NationalDebtInput,
  NationalDebt,
  IndustrialCapitalGenesis,
  AccumulationTrajectory,
  ColonialLabourMarket,
  ComputeIndependenceInput,
  CreateColonialLabourMarketInput,
  NegationOfNegationResponse,
  RegulateColonialMarketInput,
  RunCentralisationInput,
  WageWorkerIndependence,
  ProductiveCircuit,
  CreateProductiveCircuitInput,
  LatentMoneyCapital,
  RevenueCircuit,
  CapitalisationStep,
  ReserveFund,
  ReserveDraw,
  ExitCommodityCapital,
  ExitRealisation,
  RecordExitCommodityInput,
  RecordRealisationInput,
  CommodityCircuit,
  CreateCommodityCircuitInput,
  SuccessivePartialSale,
  MeansOfProductionSource,
  CommodityCircuitAggregate,
  TurnoverTime,
  CreateTurnoverTimeInput,
  SellingPhase,
  ValueLoss,
  BuyingPhase,
  NaturalProcessSpan,
  LatentProductiveCapital,
  Perishability,
  MarketSeparation,
  ActiveFractionResponse,
  ObservatorySnapshot,
  EngineStatus,
  EngineTick,
} from "./types";
import { atlasSessionHeader } from "./atlas/session";

const BASE = "/api";

// --- Owner-only write guard (mirrors services/api-gateway/internal/auth/allowlist.go) ---
// Keep COMPUTE_PATHS + matcher in sync with that Go file.
const COMPUTE_PATHS: string[] = [
  "/v1/observatory/levers",
  "/v1/product-parts",
  "/v1/working-day-revision",
  "/v1/surplus/mass",
  "/v1/surplus/third-law",
  "/v1/production/working-day",
  "/v1/production/working-day/shorten",
  "/v1/production/extra-surplus-value",
  "/v1/production/relative-surplus",
  "/v1/production/relative-surplus-from-productivity",
  "/v1/surplus-value/absolute",
  "/v1/surplus-value/relative",
  "/v1/surplus-value/rates",
  "/v1/labour-scenarios",
  "/v1/labour-scenarios/compare",
  "/v1/cooperations/minimum-capital",
  "/v1/cooperations/common-use-economy",
  "/v1/cooperations/{id}/collective-working-day",
  "/v1/cooperations/{id}/average-social-labour",
  "/v1/manufactures/{id}/proportional-group-size",
  "/v1/manufactures/{id}/scale",
  "/v1/circuit-probes",
  "/v1/exchange-simulations",
  "/v1/piece-price",
  "/v1/time-wages/hourly-price",
  "/v1/time-wages/nominal-wage",
  "/v1/reproductions/simple",
  "/v1/reproductions/repayment-period",
  "/v1/reproductions/extended",
  "/v1/reproductions/split-surplus",
  "/v1/accumulation/organic-composition",
  "/v1/accumulation/labour-demand",
  "/v1/accumulation/reserve-army",
  "/v1/accumulation/centralisation",
  "/v1/statutory-wages/compare",
  "/v1/farm-tenures/real-rent",
  "/v1/market-formation",
  "/v1/colonial-markets/{id}/independence",
  "/v1/profit/profit-form",
  "/v1/profit/compare",
  "/v1/avgprofit/social-equalisation",
  "/v1/avgprofit/social-aggregate",
  "/v1/avgprofit/compensation-ground",
  "/v1/merchant/turnover-effect",
  "/v1/merchant/price-formation",
  "/v1/credit/interest-rate-analysis",
];

let canWriteFlag = false;

/** Set by AuthContext whenever auth state changes. */
export function setCanWrite(v: boolean): void {
  canWriteFlag = v;
}

function segs(p: string): string[] {
  const clean = p.split("?")[0].replace(/^\/+|\/+$/g, "");
  return clean === "" ? [] : clean.split("/");
}

function matchSegs(entry: string[], path: string[]): boolean {
  if (entry.length !== path.length) return false;
  return entry.every((e, i) =>
    e.startsWith("{") && e.endsWith("}") ? path[i] !== "" : e === path[i]
  );
}

function isComputePath(path: string): boolean {
  const p = segs(path);
  return COMPUTE_PATHS.some((entry) => matchSegs(segs(entry), p));
}

function isWriteMethod(method?: string): boolean {
  const m = (method ?? "GET").toUpperCase();
  return m !== "GET" && m !== "HEAD" && m !== "OPTIONS";
}

/** Thrown (client-side) when a non-owner attempts a persisting write. */
export class ReadOnlyError extends Error {
  constructor() {
    super("Sign in as the owner to make changes.");
    this.name = "ReadOnlyError";
  }
}

async function http<T>(path: string, init?: RequestInit): Promise<T> {
  if (isWriteMethod(init?.method) && !isComputePath(path) && !canWriteFlag) {
    throw new ReadOnlyError();
  }
  const res = await fetch(`${BASE}${path}`, {
    ...init,
    headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
  });
  if (res.status === 204) {
    return undefined as T;
  }
  const text = await res.text();
  if (!res.ok) {
    let msg = res.statusText;
    try {
      const body = JSON.parse(text) as { error?: string };
      if (body.error) msg = body.error;
    } catch {
      // ignore
    }
    throw new Error(`${res.status}: ${msg}`);
  }
  return text ? (JSON.parse(text) as T) : (undefined as T);
}

export const api = {
  // --- Atlas Observatory (simulation-engine) ---
  getObservatorySnapshot: (advance = 1) =>
    http<ObservatorySnapshot>(`/v1/observatory/snapshot?advance=${advance}`, {
      headers: atlasSessionHeader,
    }),

  setObservatoryLevers: (u: import("./types").LeverUpdate) =>
    http<import("./types").LeverState>("/v1/observatory/levers", {
      method: "POST",
      headers: atlasSessionHeader,
      body: JSON.stringify(u),
    }),

  getEngineStatus: () => http<EngineStatus>("/v1/engine/status"),

  startEngine: () =>
    http<{ status: EngineStatus }>("/v1/engine/start", { method: "POST" }),

  stopEngine: () =>
    http<{ status: EngineStatus }>("/v1/engine/stop", { method: "POST" }),

  listEngineTicks: (limit = 60) =>
    http<EngineTick[]>(`/v1/engine/ticks?limit=${limit}`),

  listCommodities: () =>
    http<{ items: Commodity[] }>("/v1/commodities").then((r) => r.items),

  getCommodity: (id: string) => http<Commodity>(`/v1/commodities/${id}`),

  createCommodity: (input: CreateCommodityInput) =>
    http<Commodity>("/v1/commodities", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  updateCommodity: (id: string, input: UpdateCommodityInput) =>
    http<Commodity>(`/v1/commodities/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    }),

  deleteCommodity: (id: string) =>
    http<void>(`/v1/commodities/${id}`, { method: "DELETE" }),

  computeValue: (id: string, quantity: number) =>
    http<ValueResponse>(`/v1/commodities/${id}/value`, {
      method: "POST",
      body: JSON.stringify({ quantity }),
    }),

  exchangeRatio: (baseId: string, quoteId: string, baseQty: number) =>
    http<ExchangeRatio>("/v1/exchange-ratio", {
      method: "POST",
      body: JSON.stringify({
        base_id: baseId,
        quote_id: quoteId,
        base_qty: baseQty,
      }),
    }),

  socialRelations: (id: string) =>
    http<SocialRelations>(`/v1/commodities/${id}/social-relations`),

  // --- market-service (Ch. 2) ---

  listOwners: () =>
    http<{ items: Owner[] }>("/v1/owners").then((r) => r.items),

  createOwner: (input: CreateOwnerInput) =>
    http<Owner>("/v1/owners", { method: "POST", body: JSON.stringify(input) }),

  listOffers: () =>
    http<{ items: Offer[] }>("/v1/offers").then((r) => r.items),

  createOffer: (input: CreateOfferInput) =>
    http<Offer>("/v1/offers", { method: "POST", body: JSON.stringify(input) }),

  deleteOffer: (id: string) =>
    http<void>(`/v1/offers/${id}`, { method: "DELETE" }),

  listExchanges: () =>
    http<{ items: Exchange[] }>("/v1/exchanges").then((r) => r.items),

  createExchange: (input: CreateExchangeInput) =>
    http<Exchange>("/v1/exchanges", { method: "POST", body: JSON.stringify(input) }),

  getUniversalEquivalent: () =>
    http<UniversalEquivalent>("/v1/universal-equivalent"),

  setUniversalEquivalent: (commodityId: string) =>
    http<UniversalEquivalent>("/v1/universal-equivalent", {
      method: "POST",
      body: JSON.stringify({ commodity_id: commodityId }),
    }),

  getMoneyCommodity: () =>
    http<MoneyCommodity>("/v1/money-commodity"),

  setMoneyCommodity: (commodityId: string) =>
    http<MoneyCommodity>("/v1/money-commodity", {
      method: "POST",
      body: JSON.stringify({ commodity_id: commodityId }),
    }),

  listPrices: () =>
    http<{ items: Price[] }>("/v1/prices").then((r) => r.items),

  computePrice: (input: ComputePriceInput) =>
    http<Price>("/v1/prices", { method: "POST", body: JSON.stringify(input) }),

  // --- market-service (Ch. 3: Money) ---

  getMoneyRequired: (sumOfPrices: number, velocity: number) =>
    http<{ money_required: number }>(
      `/v1/circulation/money-required?sum_of_prices=${sumOfPrices}&velocity=${velocity}`
    ),

  listCircuits: () =>
    http<{ items: Circuit[] }>("/v1/circuits").then((r) => r.items),

  createCircuit: (input: CreateCircuitInput) =>
    http<Circuit>("/v1/circuits", { method: "POST", body: JSON.stringify(input) }),

  listHoards: () =>
    http<{ items: Hoard[] }>("/v1/hoards").then((r) => r.items),

  createHoard: (input: CreateHoardInput) =>
    http<Hoard>("/v1/hoards", { method: "POST", body: JSON.stringify(input) }),

  listPaymentObligations: () =>
    http<{ items: PaymentObligation[] }>("/v1/payment-obligations").then((r) => r.items),

  createPaymentObligation: (input: CreatePaymentObligationInput) =>
    http<PaymentObligation>("/v1/payment-obligations", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  settlePaymentObligation: (id: string) =>
    http<PaymentObligation>(`/v1/payment-obligations/${id}/settle`, { method: "POST" }),

  listWorldMoneyTransfers: () =>
    http<{ items: WorldMoneyTransfer[] }>("/v1/world-money-transfers").then((r) => r.items),

  createWorldMoneyTransfer: (input: CreateWorldMoneyTransferInput) =>
    http<WorldMoneyTransfer>("/v1/world-money-transfers", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- agent-service (Ch. 4) ---

  listAgents: (classFilter?: string) =>
    http<{ items: Agent[] }>(
      classFilter ? `/v1/agents?class=${encodeURIComponent(classFilter)}` : "/v1/agents"
    ).then((r) => r.items),

  createAgent: (input: CreateAgentInput) =>
    http<Agent>("/v1/agents", { method: "POST", body: JSON.stringify(input) }),

  getAgent: (id: string) => http<Agent>(`/v1/agents/${id}`),

  updateAgent: (id: string, input: UpdateAgentInput) =>
    http<Agent>(`/v1/agents/${id}`, { method: "PATCH", body: JSON.stringify(input) }),

  deleteAgent: (id: string) =>
    http<void>(`/v1/agents/${id}`, { method: "DELETE" }),

  createAgentCircuit: (agentId: string, input: CreateAgentCircuitInput) =>
    http<CapitalCircuit>(`/v1/agents/${agentId}/circuits`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listAgentCircuits: (agentId: string) =>
    http<{ items: CapitalCircuit[] }>(`/v1/agents/${agentId}/circuits`).then((r) => r.items),

  listAgentCircuitLegs: (agentId: string) =>
    http<AgentCircuitLeg[]>(`/v1/agents/${agentId}/circuit-legs`),

  reinvestAgent: (agentId: string, commodityId: string, mReturned: number) =>
    http<CapitalCircuit>(`/v1/agents/${agentId}/reinvest`, {
      method: "POST",
      body: JSON.stringify({ commodity_id: commodityId, m_returned: mReturned }),
    }),

  hoardAgent: (agentId: string) =>
    http<Agent>(`/v1/agents/${agentId}/hoard`, { method: "POST", body: JSON.stringify({}) }),

  // --- agent-service (Ch. 5) ---

  computeCircuit: (input: ComputeCircuitInput) =>
    http<CircuitProof>("/v1/circuit-probes", { method: "POST", body: JSON.stringify(input) }),

  simulateExchange: (input: SimulateExchangeInput) =>
    http<ExchangeSimulation>("/v1/exchange-simulations", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- agent-service (Ch. 6: Labour-Power) ---

  listLabourWorkers: () =>
    http<{ items: LabourWorker[] }>("/v1/workers").then((r) => r.items),

  createLabourWorker: (input: CreateLabourWorkerInput) =>
    http<LabourWorker>("/v1/workers", { method: "POST", body: JSON.stringify(input) }),

  getLabourWorker: (id: string) => http<LabourWorker>(`/v1/workers/${id}`),

  listLabourCapitalists: () =>
    http<{ items: LabourCapitalist[] }>("/v1/capitalists").then((r) => r.items),

  createLabourCapitalist: (input: CreateLabourCapitalistInput) =>
    http<LabourCapitalist>("/v1/capitalists", { method: "POST", body: JSON.stringify(input) }),

  getLabourCapitalist: (id: string) => http<LabourCapitalist>(`/v1/capitalists/${id}`),

  listOfferings: () =>
    http<{ items: LabourPowerOffering[] }>("/v1/labour-power/offerings").then((r) => r.items),

  createOffering: (input: CreateLabourPowerOfferingInput) =>
    http<LabourPowerOffering>("/v1/labour-power/offerings", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listLabourPurchases: () =>
    http<{ items: LabourPowerPurchase[] }>("/v1/labour-power/purchases").then((r) => r.items),

  createLabourPurchase: (input: CreateLabourPowerPurchaseInput) =>
    http<LabourPowerPurchase>("/v1/labour-power/purchases", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getLabourPurchase: (id: string) =>
    http<LabourPowerPurchase>(`/v1/labour-power/purchases/${id}`),

  // --- agent-service (Ch. 7: Labour-Process) ---

  runLabourProcess: (input: RunLabourProcessInput) =>
    http<RunLabourProcessResult>("/v1/labour-processes", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getLabourProcess: (id: string) =>
    http<RunLabourProcessResult>(`/v1/labour-processes/${id}`),

  // --- commodity-service (Ch. 8: Constant & Variable Capital) ---

  decomposeCapital: (input: DecomposeCapitalInput) =>
    http<DecomposeCapitalResult>("/v1/capital/decompose", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getCapitalComposition: (constantValue: number, variableValue: number) =>
    http<CapitalCompositionResult>(
      `/v1/capital/composition?constant_value=${constantValue}&variable_value=${variableValue}`
    ),

  // --- commodity-service (Ch. 9: Rate of Surplus-Value) ---

  createProductionAccount: (input: CreateProductionAccountInput) =>
    http<ProductionAccountResult>("/v1/production-accounts", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listProductionAccounts: () =>
    http<{ items: ProductionAccountResult[] }>("/v1/production-accounts").then(
      (r) => r.items
    ),

  getProductionAccount: (id: string) =>
    http<ProductionAccountResult>(`/v1/production-accounts/${id}`),

  computeRateOfSurplusValue: (input: RateOfSurplusValueInput) =>
    http<RateOfSurplusValueResult>("/v1/rate-of-surplus-value", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  apportionProduct: (input: ProductPartsInput) =>
    http<ProductPartsResult>("/v1/product-parts", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  reviseWorkingDay: (input: WorkingDayRevisionInput) =>
    http<WorkingDayRevisionResult>("/v1/working-day-revision", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- agent-service (Ch. 10: The Working-Day) ---

  createWorkingDay: (input: CreateWorkingDayInput) =>
    http<WorkingDayResponse>("/v1/working-days", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getWorkingDay: (id: string) =>
    http<WorkingDayResponse>(`/v1/working-days/${id}`),

  validateWorkingDay: (input: ValidateWorkingDayInput) =>
    http<ValidateWorkingDayResponse>("/v1/working-days/validate", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createRelaySchedule: (input: CreateRelayScheduleInput) =>
    http<RelaySchedule>("/v1/relay-schedules", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getRelaySchedule: (id: string) =>
    http<RelaySchedule>(`/v1/relay-schedules/${id}`),

  // --- simulation-engine (Ch. 11: Rate and Mass of Surplus-Value) ---

  computeSurplusMass: (input: ComputeMassInput) =>
    http<SurplusValueSnapshot>("/v1/surplus/mass", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  produceByCapitals: (input: ThirdLawInput) =>
    http<ThirdLawResult>("/v1/surplus/third-law", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getSurplusLimits: (labourPowerValue?: number, workerCount?: number) => {
    const params = new URLSearchParams();
    if (labourPowerValue !== undefined) params.set("labour_power_value", String(labourPowerValue));
    if (workerCount !== undefined) params.set("worker_count", String(workerCount));
    const qs = params.toString();
    return http<SurplusLimitsResponse>(`/v1/surplus/limits${qs ? `?${qs}` : ""}`);
  },

  // --- simulation-engine (Ch. 12: Relative Surplus-Value) ---

  recordWorkingDay: (input: RecordWorkingDayInput) =>
    http<ProductionWorkingDay>("/v1/production/working-day", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  shortenWorkingDay: (input: ShortenWorkingDayInput) =>
    http<ShortenWorkingDayResponse>("/v1/production/working-day/shorten", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getProductionRate: (necessary: number, surplus: number) =>
    http<ProductionRateResult>(
      `/v1/production/rate-of-surplus-value?necessary=${necessary}&surplus=${surplus}`
    ),

  computeExtraSurplusValue: (input: ExtraSurplusValueInput) =>
    http<ExtraSurplusValueResult>("/v1/production/extra-surplus-value", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- agent-service (Ch. 13: Co-operation) ---

  listCooperations: (capitalistId?: string) =>
    http<{ items: Cooperation[] }>(
      capitalistId
        ? `/v1/cooperations?capitalist_id=${encodeURIComponent(capitalistId)}`
        : "/v1/cooperations"
    ).then((r) => r.items),

  getCooperation: (id: string) => http<Cooperation>(`/v1/cooperations/${id}`),

  createCooperation: (input: CreateCooperationInput) =>
    http<Cooperation>("/v1/cooperations", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  computeCollectiveWorkingDay: (id: string) =>
    http<CollectiveWorkingDayResult>(`/v1/cooperations/${id}/collective-working-day`, {
      method: "POST",
      body: JSON.stringify({}),
    }),

  computeAverageSocialLabour: (id: string) =>
    http<AverageSocialLabourResult>(`/v1/cooperations/${id}/average-social-labour`, {
      method: "POST",
      body: JSON.stringify({}),
    }),

  computeMinimumCapital: (input: MinimumCapitalInput) =>
    http<MinimumCapitalResult>("/v1/cooperations/minimum-capital", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  computeCommonUseEconomy: (input: CommonUseEconomyInput) =>
    http<CommonUseSaving>("/v1/cooperations/common-use-economy", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- agent-service (Ch. 14: Division of Labour and Manufacture) ---

  listManufactures: (filters?: { capitalistId?: string; form?: ManufactureForm }) => {
    const q = new URLSearchParams();
    if (filters?.capitalistId) q.set("capitalist_id", filters.capitalistId);
    if (filters?.form) q.set("form", filters.form);
    const qs = q.toString();
    return http<{ items: Manufacture[] }>(
      qs ? `/v1/manufactures?${qs}` : "/v1/manufactures"
    ).then((r) => r.items);
  },

  getManufacture: (id: string) => http<Manufacture>(`/v1/manufactures/${id}`),

  createManufacture: (input: CreateManufactureInput) =>
    http<Manufacture>("/v1/manufactures", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  proportionalGroupSize: (id: string, targetOutputRate: number) =>
    http<ProportionalGroupSizeResult>(
      `/v1/manufactures/${id}/proportional-group-size`,
      {
        method: "POST",
        body: JSON.stringify({ target_output_rate: targetOutputRate }),
      }
    ),

  scaleManufacture: (id: string, multiplier: number) =>
    http<Manufacture>(`/v1/manufactures/${id}/scale`, {
      method: "POST",
      body: JSON.stringify({ multiplier }),
    }),

  getManufactureMinimumCapital: (id: string, rawMaterialCostFactor: number) =>
    http<ManufactureMinimumCapitalResult>(
      `/v1/manufactures/${id}/minimum-capital?raw_material_cost_factor=${encodeURIComponent(
        String(rawMaterialCostFactor)
      )}`
    ),

  // --- simulation-engine (Ch. 15: Machinery and Modern Industry) ---

  listMachines: () =>
    http<{ items: Machine[] }>("/v1/machines").then((r) => r.items),

  getMachine: (id: string) => http<Machine>(`/v1/machines/${id}`),

  createMachine: (input: CreateMachineInput) =>
    http<Machine>("/v1/machines", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getMachineWear: (id: string) =>
    http<MachineWearResponse>(`/v1/machines/${id}/wear`),

  listFactories: () =>
    http<{ items: Factory[] }>("/v1/factories").then((r) => r.items),

  getFactory: (id: string) => http<Factory>(`/v1/factories/${id}`),

  createFactory: (input: CreateFactoryInput) =>
    http<Factory>("/v1/factories", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  tickFactory: (id: string) =>
    http<FactoryTickResult>(`/v1/factories/${id}/tick`, {
      method: "POST",
      body: JSON.stringify({}),
    }),

  listFactoryTicks: (id: string, limit?: number) => {
    const qs = limit ? `?limit=${limit}` : "";
    return http<{ items: FactoryTick[] }>(`/v1/factories/${id}/ticks${qs}`).then((r) => r.items);
  },

  // --- simulation-engine (Part IV bridge: Ch.13/14/15 → Ch.12) ---

  relativeSurplus: (input: RelativeSurplusInput) =>
    http<RelativeSurplusResult>("/v1/production/relative-surplus", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  relativeSurplusFromSource: (input: RelativeSurplusFromSourceInput) =>
    http<RelativeSurplusResult>("/v1/production/relative-surplus-from-productivity", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- simulation-engine (Ch. 16: Absolute and Relative Surplus-Value) ---

  computeAbsoluteSurplusValue: (input: AbsoluteSurplusValueInput) =>
    http<AbsoluteSurplusValueResult>("/v1/surplus-value/absolute", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  computeRelativeSurplusValue: (input: RelativeSurplusValueInput) =>
    http<RelativeSurplusValueResult>("/v1/surplus-value/relative", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getSurplusValueRate: (params: {
    surplus_labour: number;
    necessary_labour: number;
    total_capital: number;
    surplus_value?: number;
  }) => {
    const qs = new URLSearchParams();
    qs.set("surplus_labour", String(params.surplus_labour));
    qs.set("necessary_labour", String(params.necessary_labour));
    qs.set("total_capital", String(params.total_capital));
    if (params.surplus_value !== undefined) qs.set("surplus_value", String(params.surplus_value));
    return http<SurplusValueRateResult>(`/v1/surplus-value/rate?${qs.toString()}`);
  },

  // --- agent-service (Ch. 17: Changes of Magnitude in the Price of Labour-Power and in Surplus-Value) ---

  computeLabourScenario: (input: LabourScenarioInput) =>
    http<LabourScenarioResult>("/v1/labour-scenarios", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Stateless and guest-callable (listed in COMPUTE_PATHS): which magnitude
  // moved between two scenarios, and in what order the change follows.
  compareLabourScenarios: (input: LabourScenarioCompareInput) =>
    http<ChangeAttribution>("/v1/labour-scenarios/compare", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- simulation-engine (Ch. 18: Various Formula for the Rate of Surplus-Value) ---

  computeRatesOfSurplusValue: (input: RatesOfSurplusValueInput) =>
    http<RatesOfSurplusValueResult>("/v1/surplus-value/rates", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- agent-service (Ch. 19: The Transformation of the Value of Labour-Power into Wages) ---

  createWageForm: (input: CreateWageFormInput) =>
    http<WageForm>("/v1/wage-forms", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getWageForm: (agentID: string) =>
    http<WageForm>(`/v1/wage-forms/${agentID}`),

  listWageForms: () =>
    http<WageForm[]>("/v1/wage-forms"),

  // --- agent-service (Ch. 20: Time-Wages) ---

  computeHourlyPrice: (input: ComputeHourlyPriceInput) =>
    http<HourlyPriceOfLabour>("/v1/time-wages/hourly-price", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  computeNominalWage: (input: NominalWageComputeInput) =>
    http<NominalWageComputeResult>("/v1/time-wages/nominal-wage", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createWorkingSession: (input: CreateWorkingSessionInput) =>
    http<WorkingSession>("/v1/time-wages/sessions", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getWorkingSession: (id: string) =>
    http<WorkingSession>(`/v1/time-wages/sessions/${id}`),

  listWorkingSessions: (agentID: string) =>
    http<WorkingSession[]>(`/v1/agents/${agentID}/time-wages/sessions`),

  // --- agent-service (Ch. 21: Piece-Wages) ---

  computePiecePrice: (input: ComputePiecePriceInput) =>
    http<ComputePiecePriceResult>("/v1/piece-price", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createPieceWage: (agentID: string, input: CreatePieceWageInput) =>
    http<PieceWage>(`/v1/agents/${agentID}/piece-wages`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getPieceWage: (agentID: string) =>
    http<PieceWage>(`/v1/agents/${agentID}/piece-wages`),

  listPieceWages: () => http<PieceWage[]>("/v1/piece-wages"),

  // Ch. 21 (#219): apply a productivity factor and append a price point.
  repricePieceWage: (agentID: string, input: RepricePieceWageInput) =>
    http<RepricePieceWageResult>(`/v1/piece-wages/${agentID}/reprice`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listPiecePricePoints: (agentID: string) =>
    http<PiecePricePoint[]>(`/v1/piece-wages/${agentID}/price-points`),

  createSubContract: (input: CreateSubContractInput) =>
    http<SubContract>("/v1/sub-contracts", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getSubContract: (id: string) =>
    http<SubContract>(`/v1/sub-contracts/${id}`),

  // --- agent-service (Ch. 22: National Differences of Wages) ---

  registerIntensity: (input: RegisterIntensityInput) =>
    http<NationalIntensity>("/v1/intensities", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listIntensities: () =>
    http<{ items: NationalIntensity[] }>("/v1/intensities"),

  registerDayWage: (input: RegisterDayWageInput) =>
    http<DayWage>("/v1/wages", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getStandardisedWage: (country: string, referenceDayMinutes = 600) =>
    http<StandardisedWage>(`/v1/wages/${country}/standardised?reference_day_minutes=${referenceDayMinutes}`),

  getWageComparison: (referenceDayMinutes = 600) =>
    http<WageComparison>(`/v1/comparisons?reference_day_minutes=${referenceDayMinutes}`),

  // --- simulation-engine (Ch. 23: Simple Reproduction) ---

  runSimpleReproduction: (input: SimpleReproductionInput) =>
    http<SimpleReproductionResult>("/v1/reproductions/simple", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  computeRepaymentPeriod: (input: RepaymentPeriodInput) =>
    http<RepaymentPeriodResult>("/v1/reproductions/repayment-period", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- simulation-engine (Ch. 24: The Transformation of Surplus-Value into Capital) ---

  runExtendedReproduction: (input: ExtendedReproductionInput) =>
    http<ExtendedReproductionResult>("/v1/reproductions/extended", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  splitSurplus: (input: SplitSurplusInput) =>
    http<SplitSurplusResult>("/v1/reproductions/split-surplus", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- simulation-engine (Ch. 25: The General Law of Capitalist Accumulation) ---

  computeOrganicComposition: (input: OrganicCompositionInput) =>
    http<OrganicCompositionResult>("/v1/accumulation/organic-composition", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  computeLabourDemand: (input: LabourDemandInput) =>
    http<LabourDemandResult>("/v1/accumulation/labour-demand", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  computeReserveArmy: (input: ReserveArmyInput) =>
    http<ReserveArmyResult>("/v1/accumulation/reserve-army", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createGeneralLawScenario: (input: GeneralLawScenarioInput) =>
    http<GeneralLawScenarioResult>("/v1/accumulation/scenarios", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getGeneralLawScenario: (id: string) =>
    http<GeneralLawScenarioResult>(`/v1/accumulation/scenarios/${id}`),

  // --- simulation-engine (Ch. 26: The Secret of Primitive Accumulation) ---

  createHistoricalStage: (input: HistoricalStageInput) =>
    http<HistoricalStage>("/v1/historical-stages", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listHistoricalStages: () =>
    http<HistoricalStage[]>("/v1/historical-stages"),

  seedScenarioFromStage: (id: string, input: SeedScenarioInput) =>
    http<SeedScenarioResult>(`/v1/historical-stages/${id}/seed-scenario`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // --- simulation-engine (Ch. 27: Expropriation of the Agricultural Population) ---

  createEnclosureEvent: (input: EnclosureEventInput) =>
    http<EnclosureEvent>("/v1/enclosure-events", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listEnclosureEvents: () =>
    http<EnclosureEvent[]>("/v1/enclosure-events"),

  listExpropriationEpisodes: (stageId: string) =>
    http<ExpropriationEpisodes>(`/v1/historical-stages/${stageId}/expropriation-episodes`),

  // --- simulation-engine (Ch. 28: Bloody Legislation Against the Expropriated) ---

  createWageStatute: (stageId: string, input: WageStatuteInput) =>
    http<WageStatute>(`/v1/historical-stages/${stageId}/wage-statutes`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createVagrancyLaw: (stageId: string, input: VagrancyLawInput) =>
    http<VagrancyLaw>(`/v1/historical-stages/${stageId}/vagrancy-laws`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getLabourDiscipline: (stageId: string) =>
    http<LabourDisciplineRegime>(`/v1/historical-stages/${stageId}/labour-discipline`),

  compareStatutoryWage: (acted: number, market: number) =>
    http<StatutoryWage>("/v1/statutory-wages/compare", {
      method: "POST",
      body: JSON.stringify({ acted_wage_halfpence: acted, market_wage_halfpence: market }),
    }),

  // --- simulation-engine (Ch. 29: Genesis of the Capitalist Farmer) ---

  createFarmTenure: (stageId: string, input: FarmTenureInput) =>
    http<FarmTenure>(`/v1/historical-stages/${stageId}/farm-tenures`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listFarmTenures: (stageId: string) =>
    http<FarmTenure[]>(`/v1/historical-stages/${stageId}/farm-tenures`),

  computeRealRent: (nominalRentPence: number, depreciationFactor: number, wageCostsPence?: number) =>
    http<RealRentResult>("/v1/farm-tenures/real-rent", {
      method: "POST",
      body: JSON.stringify({ nominal_rent_pence: nominalRentPence, depreciation_factor: depreciationFactor, wage_costs_pence: wageCostsPence }),
    }),

  // --- simulation-engine (Ch. 30: Reaction of the Agricultural Revolution on Industry) ---

  createDomesticIndustry: (stageId: string, input: DomesticIndustryInput) =>
    http<DomesticIndustry>(`/v1/historical-stages/${stageId}/domestic-industries`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  computeMarketFormation: (input: MarketFormationInput) =>
    http<MarketFormation>("/v1/market-formation", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getHomeMarket: (stageId: string, expropriated?: number) =>
    http<HomeMarketSize>(
      `/v1/historical-stages/${stageId}/home-market` +
        (expropriated === undefined ? "" : `?expropriated=${expropriated}`),
    ),

  // --- simulation-engine (Ch. 31: Genesis of the Industrial Capitalist) ---

  createCapitalOrigin: (stageId: string, input: CapitalOriginInput) =>
    http<CapitalOrigin>(`/v1/historical-stages/${stageId}/capital-origins`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createColonialTransfer: (stageId: string, input: ColonialTransferInput) =>
    http<ColonialTransfer>(`/v1/historical-stages/${stageId}/colonial-transfers`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createNationalDebt: (stageId: string, input: NationalDebtInput) =>
    http<NationalDebt>(`/v1/historical-stages/${stageId}/national-debts`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getIndustrialCapitalGenesis: (stageId: string) =>
    http<IndustrialCapitalGenesis>(`/v1/historical-stages/${stageId}/genesis`),

  // --- simulation-engine (Ch. 32: Historical Tendency of Capitalist Accumulation) ---

  getNegationOfNegation: () =>
    http<NegationOfNegationResponse>("/v1/accumulation/negation-of-negation"),

  runCentralisation: (input: RunCentralisationInput) =>
    http<AccumulationTrajectory>("/v1/accumulation/centralisation", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listAccumulationTrajectories: () =>
    http<AccumulationTrajectory[]>("/v1/accumulation/trajectories"),

  getAccumulationTrajectory: (id: string) =>
    http<AccumulationTrajectory>(`/v1/accumulation/trajectories/${id}`),

  // --- simulation-engine (Ch. 33: The Modern Theory of Colonisation) ---

  createColonialMarket: (input: CreateColonialLabourMarketInput) =>
    http<ColonialLabourMarket>("/v1/colonial-markets", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listColonialMarkets: () =>
    http<ColonialLabourMarket[]>("/v1/colonial-markets"),

  regulateColonialMarket: (id: string, input: RegulateColonialMarketInput) =>
    http<ColonialLabourMarket>(`/v1/colonial-markets/${id}/regulate`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  recordColonialLandSale: (id: string) =>
    http<ColonialLabourMarket>(`/v1/colonial-markets/${id}/land-sales`, {
      method: "POST",
    }),

  computeIndependence: (id: string, input: ComputeIndependenceInput) =>
    http<WageWorkerIndependence>(`/v1/colonial-markets/${id}/independence`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Vol. II Ch. 2 — The Circuit of Productive Capital
  listProductiveCircuits: () =>
    http<ProductiveCircuit[]>("/v1/productive-circuits"),

  createProductiveCircuit: (input: CreateProductiveCircuitInput) =>
    http<ProductiveCircuit>("/v1/productive-circuits", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getProductiveCircuit: (id: string) =>
    http<ProductiveCircuit>(`/v1/productive-circuits/${id}`),

  recordRevenue: (id: string, amount: number) =>
    http<RevenueCircuit>(`/v1/productive-circuits/${id}/revenue`, {
      method: "POST",
      body: JSON.stringify({ amount }),
    }),

  accumulateLatentCapital: (id: string, amount: number) =>
    http<LatentMoneyCapital>(`/v1/productive-circuits/${id}/accumulate`, {
      method: "POST",
      body: JSON.stringify({ amount }),
    }),

  capitaliseCircuit: (id: string, amount: number, delta_constant_pence: number, delta_variable_pence: number) =>
    http<CapitalisationStep>(`/v1/productive-circuits/${id}/capitalise`, {
      method: "POST",
      body: JSON.stringify({ amount, delta_constant_pence, delta_variable_pence }),
    }),

  depositReserve: (id: string, amount: number) =>
    http<ReserveFund>(`/v1/productive-circuits/${id}/reserve/deposit`, {
      method: "POST",
      body: JSON.stringify({ amount }),
    }),

  drawReserve: (id: string, amount: number, reason: string) =>
    http<ReserveDraw>(`/v1/productive-circuits/${id}/reserve/draw`, {
      method: "POST",
      body: JSON.stringify({ amount, reason }),
    }),

  recordProductiveCommodity: (id: string, input: RecordExitCommodityInput) =>
    http<ExitCommodityCapital>(`/v1/productive-circuits/${id}/commodity`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  realiseProductiveCircuit: (id: string, input: RecordRealisationInput) =>
    http<ExitRealisation>(`/v1/productive-circuits/${id}/realise`, {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Vol. II Ch. 10 — Theories of Fixed and Circulating Capital: Physiocrats and Adam Smith.
  listEconomistAttributions: (theorist?: string) => {
    const url = theorist
      ? `/v1/circulation/economist-attributions?theorist=${encodeURIComponent(theorist)}`
      : "/v1/circulation/economist-attributions";
    return http<import("./types").EconomistAttribution[]>(url);
  },

  // Vol. II Ch. 12 — The Working Period
  createWorkingPeriod: (input: import("./types").CreateWorkingPeriodInput) =>
    http<import("./types").WorkingPeriod>("/v1/working-periods", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listWorkingPeriods: (params?: {
    industrial_capital_id?: string;
    mode?: string;
    commodity_id?: string;
  }) => {
    const q = new URLSearchParams();
    if (params?.industrial_capital_id)
      q.set("industrial_capital_id", params.industrial_capital_id);
    if (params?.mode) q.set("mode", params.mode);
    if (params?.commodity_id) q.set("commodity_id", params.commodity_id);
    const qs = q.toString();
    return http<import("./types").WorkingPeriod[]>(
      qs ? `/v1/working-periods?${qs}` : "/v1/working-periods"
    );
  },

  getWorkingPeriod: (id: string) =>
    http<import("./types").WorkingPeriod>(`/v1/working-periods/${id}`),

  recordWorkingPeriodInterruption: (
    id: string,
    input: import("./types").CreateWorkingPeriodInterruptionInput
  ) =>
    http<import("./types").WorkingPeriodInterruption>(
      `/v1/working-periods/${id}/interruptions`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  recordWorkingPeriodShortening: (
    id: string,
    input: import("./types").CreateWorkingPeriodShorteningInput
  ) =>
    http<import("./types").WorkingPeriodShortening>(
      `/v1/working-periods/${id}/shortenings`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  recordWorkingPeriodCreditFinancing: (
    id: string,
    input: import("./types").CreateWorkingPeriodCreditFinancingInput
  ) =>
    http<import("./types").WorkingPeriodCreditFinancing>(
      `/v1/working-periods/${id}/credit-financing`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  createNaturalConstraint: (
    input: import("./types").CreateNaturalConstraintInput
  ) =>
    http<import("./types").NaturalWorkingPeriodConstraint>(
      "/v1/natural-constraints",
      { method: "POST", body: JSON.stringify(input) }
    ),

  listNaturalConstraints: () =>
    http<import("./types").NaturalWorkingPeriodConstraint[]>(
      "/v1/natural-constraints"
    ),

  // Vol. II Ch. 13 — The Time of Production
  recordProductionLabourGap: (
    id: string,
    input: import("./types").CreateProductionLabourGapInput
  ) =>
    http<import("./types").ProductionLabourGap>(
      `/v1/working-periods/${id}/production-labour-gap`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  getProductionLabourGap: (id: string) =>
    http<import("./types").ProductionLabourGap>(
      `/v1/working-periods/${id}/production-labour-gap`
    ),

  recordNaturalProcessActivation: (
    id: string,
    input: import("./types").CreateNaturalProcessActivationInput
  ) =>
    http<import("./types").NaturalProcessActivation>(
      `/v1/working-periods/${id}/natural-activations`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  listNaturalProcessActivations: (id: string) =>
    http<import("./types").NaturalProcessActivation[]>(
      `/v1/working-periods/${id}/natural-activations`
    ),

  recordNaturalSubject: (
    id: string,
    input: import("./types").CreateNaturalSubjectInput
  ) =>
    http<import("./types").NaturalSubject>(
      `/v1/working-periods/${id}/natural-subject`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  getNaturalSubject: (id: string) =>
    http<import("./types").NaturalSubject>(
      `/v1/working-periods/${id}/natural-subject`
    ),

  createIndustryBenchmark: (
    input: import("./types").CreateIndustryBenchmarkInput
  ) =>
    http<import("./types").NaturalProcessIndustry>(
      "/v1/industry-benchmarks",
      { method: "POST", body: JSON.stringify(input) }
    ),

  listIndustryBenchmarks: () =>
    http<import("./types").NaturalProcessIndustry[]>(
      "/v1/industry-benchmarks"
    ),
};

// Vol. II Ch. 3 — The Circuit of Commodity-Capital
export const commodityCircuitApi = {
  list: (agentId?: string) => {
    const qs = agentId ? `?agent_id=${encodeURIComponent(agentId)}` : "";
    return http<CommodityCircuit[]>(`/v1/commodity-circuits${qs}`);
  },

  create: (input: CreateCommodityCircuitInput) =>
    http<CommodityCircuit>("/v1/commodity-circuits", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  get: (id: string) => http<CommodityCircuit>(`/v1/commodity-circuits/${id}`),

  aggregate: () => http<CommodityCircuitAggregate>("/v1/commodity-circuits/aggregate"),

  recordPartialSale: (id: string, quantity: number, realisedPence: number) =>
    http<SuccessivePartialSale>(`/v1/commodity-circuits/${id}/partial-sales`, {
      method: "POST",
      body: JSON.stringify({ quantity, realised_pence: realisedPence }),
    }),

  branchMoney: (id: string, revenuePence: number) =>
    http<import("./types").MoneyBranching>(`/v1/commodity-circuits/${id}/money-branching`, {
      method: "POST",
      body: JSON.stringify({ revenue_pence: revenuePence }),
    }),

  linkMPSource: (
    id: string,
    sourceKind: MeansOfProductionSource["source_kind"],
    sourceCommodityCircuitId?: string,
    additionalMeansPence = 0,
  ) =>
    http<MeansOfProductionSource>(`/v1/commodity-circuits/${id}/mp-source`, {
      method: "POST",
      body: JSON.stringify({
        source_kind: sourceKind,
        ...(sourceCommodityCircuitId ? { source_commodity_circuit_id: sourceCommodityCircuitId } : {}),
        additional_means_pence: additionalMeansPence,
      }),
    }),

  close: (id: string, terminal: { constant_pence: number; variable_pence: number; surplus_pence: number; capitalised_pence: number; pounds_total: number; living_labour_minutes: number }) =>
    http<CommodityCircuit>(`/v1/commodity-circuits/${id}/close`, {
      method: "POST",
      body: JSON.stringify(terminal),
    }),
};

// Vol. II Ch. 1 — The Circuit of Money-Capital
export const moneyCircuitApi = {
  list: (agentId?: string, moment?: CircuitMoment) => {
    const qs = new URLSearchParams();
    if (agentId) qs.set("agent_id", agentId);
    if (moment) qs.set("moment", moment);
    const q = qs.toString();
    return http<MoneyCircuit[]>(`/v1/money-circuits${q ? `?${q}` : ""}`);
  },

  create: (input: CreateMoneyCircuitInput) =>
    http<MoneyCircuit>("/v1/money-circuits", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  get: (id: string) => http<MoneyCircuit>(`/v1/money-circuits/${id}`),

  recordPurchase: (
    id: string,
    legs: {
      // Omit labour_amount when labour_power_purchase_id is given: the leg
      // is then the purchase's wage bill at the MELT (#526).
      labour_amount?: number;
      // Omit with labour_power_purchase_id: the hours are the purchase's.
      labour_power_hours?: number;
      means_amount: number;
      means_capacity_hours: number;
      labour_power_purchase_id?: string;
    }
  ) =>
    http<MoneyCircuit>(`/v1/money-circuits/${id}/purchase`, {
      method: "POST",
      body: JSON.stringify(legs),
    }),

  recordProduce: (
    id: string,
    state: Pick<ProductiveState, "constant_pence" | "variable_pence"> & { entered_at?: string }
  ) =>
    http<MoneyCircuit>(`/v1/money-circuits/${id}/produce`, {
      method: "POST",
      body: JSON.stringify(state),
    }),

  recordCommodity: (
    id: string,
    cc: Pick<MoneyCircuitCommodityCapital, "value_original" | "value_surplus"> & {
      commodity_id?: string;
    }
  ) =>
    http<MoneyCircuit>(`/v1/money-circuits/${id}/commodity`, {
      method: "POST",
      body: JSON.stringify(cc),
    }),

  recordRealise: (
    id: string,
    rl: Pick<Realisation, "realised_pence"> & { sold_at?: string }
  ) =>
    http<MoneyCircuit>(`/v1/money-circuits/${id}/realise`, {
      method: "POST",
      body: JSON.stringify(rl),
    }),
};

// Vol. II Ch. 5 — The Time of Circulation
export const turnoverTimeApi = {
  list: () =>
    http<TurnoverTime[]>("/v1/turnover-time"),

  create: (input: CreateTurnoverTimeInput) =>
    http<TurnoverTime>("/v1/turnover-time", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  get: (id: string) =>
    http<TurnoverTime>(`/v1/turnover-time/${id}`),

  addLabourTime: (id: string, nanos: number) =>
    http<TurnoverTime>(`/v1/turnover-time/${id}/labour-time`, {
      method: "POST",
      body: JSON.stringify({ nanos }),
    }),

  addLabourInterruption: (id: string, nanos: number) =>
    http<TurnoverTime>(`/v1/turnover-time/${id}/labour-interruption`, {
      method: "POST",
      body: JSON.stringify({ nanos }),
    }),

  recordLatentMP: (id: string, pence: number, industrial_capital_id: string) =>
    http<LatentProductiveCapital>(`/v1/turnover-time/${id}/latent-mp`, {
      method: "POST",
      body: JSON.stringify({ industrial_capital_id, pence, held_at: new Date().toISOString() }),
    }),

  // Closes a latent span: the held means of production enter the process,
  // adding entered − held to production.latent_nanos (Vol. II Ch. 5).
  enterLatentProduction: (id: string, lpcId: string, entered_production_at: string) =>
    http<LatentProductiveCapital>(`/v1/turnover-time/${id}/latent-mp/${lpcId}/enter-production`, {
      method: "POST",
      body: JSON.stringify({ entered_production_at }),
    }),

  recordNaturalProcess: (id: string, industrial_capital_id: string, process: NaturalProcessSpan["process"], duration_nanos: number) =>
    http<NaturalProcessSpan>(`/v1/turnover-time/${id}/natural-process`, {
      method: "POST",
      body: JSON.stringify({ industrial_capital_id, process, duration_nanos, started_at: new Date().toISOString() }),
    }),

  openSellingPhase: (
    id: string,
    industrial_capital_id: string,
    commodity_circuit_id: string,
    commodity_id = "",
    // Omit to take W(C′) from simulation-engine; a stated value must equal it,
    // in canonical pence (#564).
    commodity_value_pence?: number,
  ) =>
    http<SellingPhase>(`/v1/turnover-time/${id}/selling-phase`, {
      method: "POST",
      body: JSON.stringify({
        industrial_capital_id,
        commodity_circuit_id,
        commodity_id,
        ...(commodity_value_pence === undefined ? {} : { commodity_value_pence }),
        opened_at: new Date().toISOString(),
      }),
    }),

  listValueLosses: (id: string) =>
    http<ValueLoss[]>(`/v1/turnover-time/${id}/value-losses`),

  closeSellingPhase: (id: string, selling_phase_id: string, outcome: SellingPhase["outcome"]) =>
    http<SellingPhase>(`/v1/turnover-time/${id}/selling-phase`, {
      method: "POST",
      body: JSON.stringify({ selling_phase_id, outcome }),
    }),

  openBuyingPhase: (id: string, industrial_capital_id: string, money_circuit_id: string, market_location: string) =>
    http<BuyingPhase>(`/v1/turnover-time/${id}/buying-phase`, {
      method: "POST",
      body: JSON.stringify({ industrial_capital_id, money_circuit_id, market_location, opened_at: new Date().toISOString() }),
    }),

  closeBuyingPhase: (id: string, buying_phase_id: string) =>
    http<BuyingPhase>(`/v1/turnover-time/${id}/buying-phase`, {
      method: "POST",
      body: JSON.stringify({ buying_phase_id }),
    }),

  getActiveFraction: (id: string, year_minutes?: 504000 | 525600) =>
    http<ActiveFractionResponse>(
      `/v1/turnover-time/${id}/active-fraction${year_minutes ? `?year_minutes=${year_minutes}` : ""}`
    ),

  setPerishability: (commodity_id: string, window_nanos: number) =>
    http<Perishability>("/v1/perishability", {
      method: "POST",
      body: JSON.stringify({ commodity_id, window_nanos }),
    }),

  setMarketSeparation: (industrial_capital_id: string, selling_market_id: string, buying_market_id: string) =>
    http<MarketSeparation>("/v1/market-separation", {
      method: "POST",
      body: JSON.stringify({ industrial_capital_id, selling_market_id, buying_market_id }),
    }),
};

// Vol. II Ch. 6 — Costs of Circulation
export const circulationCostsApi = {
  list: (industrial_capital_id?: string, kind?: string, nature?: string) => {
    const params = new URLSearchParams();
    if (industrial_capital_id) params.set("industrial_capital_id", industrial_capital_id);
    if (kind) params.set("kind", kind);
    if (nature) params.set("nature", nature);
    const qs = params.toString();
    return http<{ items: import("./types").CirculationCost[] }>(`/v1/circulation-costs${qs ? `?${qs}` : ""}`);
  },

  get: (id: string) =>
    http<import("./types").CirculationCost>(`/v1/circulation-costs/${id}`),

  create: (
    industrial_capital_id: string,
    kind: import("./types").CirculationCostKind,
    pence: number,
    commodity_supply_id?: string,
  ) =>
    http<import("./types").CirculationCost>("/v1/circulation-costs", {
      method: "POST",
      body: JSON.stringify({ industrial_capital_id, kind, pence, commodity_supply_id }),
    }),

  // surplus: s in pence (240 per £), or "circuit" to read it from the capital's C′.
  aggregate: (industrial_capital_id: string, period?: string, surplus?: number | "circuit") => {
    const params = new URLSearchParams({ industrial_capital_id });
    if (period) params.set("period", period);
    if (surplus === "circuit") params.set("surplus_source", "circuit");
    else if (surplus !== undefined) params.set("surplus_value_pence", String(surplus));
    return http<import("./types").AggregateCirculationCostsResult>(`/v1/circulation-costs/aggregate?${params}`);
  },

  systemFauxFrais: (period?: string) => {
    const qs = period ? `?period=${encodeURIComponent(period)}` : "";
    return http<import("./types").SystemFauxFraisResult>(`/v1/circulation-costs/system-faux-frais${qs}`);
  },

  createAgent: (
    industrial_capital_id: string,
    role: string,
    wage_rate_pence: number,
    labour_minutes_necessary: number,
    labour_minutes_surplus: number,
  ) =>
    http<import("./types").CirculationAgent>("/v1/circulation-agents", {
      method: "POST",
      body: JSON.stringify({ industrial_capital_id, role, wage_rate_pence, labour_minutes_necessary, labour_minutes_surplus }),
    }),

  createMoneyAsFauxFrais: (pence: number, annual_replacement_pence: number, industrial_capital_id?: string) =>
    http<import("./types").MoneyAsFauxFrais>("/v1/money-as-faux-frais", {
      method: "POST",
      body: JSON.stringify({ pence, annual_replacement_pence, industrial_capital_id }),
    }),

  createCommoditySupply: (
    industrial_capital_id: string,
    pence: number,
    is_voluntary: boolean,
    commodity_id?: string,
    stage_block_id?: string,
  ) =>
    http<import("./types").CommoditySupply>("/v1/commodity-supplies", {
      method: "POST",
      body: JSON.stringify({ industrial_capital_id, pence, is_voluntary, commodity_id, stage_block_id }),
    }),

  addStorageCost: (
    supply_id: string,
    cost: Omit<import("./types").StorageCost, "id" | "commodity_supply_id" | "nature">,
  ) =>
    http<import("./types").StorageCost>(`/v1/commodity-supplies/${supply_id}/storage-cost`, {
      method: "POST",
      body: JSON.stringify(cost),
    }),

  setTransportTariff: (
    commodity_id: string,
    base_centipence_per_ton_mile: number,
    fragility_multiplier_basis_points: number,
    breakage_risk_multiplier_basis_points: number,
  ) =>
    http<import("./types").TransportTariff>("/v1/transport-tariffs", {
      method: "POST",
      body: JSON.stringify({ commodity_id, base_centipence_per_ton_mile, fragility_multiplier_basis_points, breakage_risk_multiplier_basis_points }),
    }),

  createTransportLeg: (leg: {
    commodity_id: string;
    quantity: number;
    origin_id: string;
    destination_id: string;
    distance_meters: number;
    weight_grams: number;
    labour_cost_pence: number;
    means_of_transport_pence: number;
    surplus_pence: number;
  }) =>
    http<import("./types").TransportLeg>("/v1/transport-legs", {
      method: "POST",
      body: JSON.stringify(leg),
    }),
};

// Vol. II Ch. 7 — The Turnover Time and the Number of Turnovers
export const turnoversApi = {
  create: (t: { industrial_capital_id?: string; lens: string; turnover_time_minutes: number }) =>
    http<import("./types").Turnover>("/v1/turnovers", {
      method: "POST",
      body: JSON.stringify(t),
    }),

  get: (id: string) => http<import("./types").Turnover>(`/v1/turnovers/${id}`),

  list: (params?: { industrial_capital_id?: string; lens?: string }) => {
    const qs = new URLSearchParams();
    if (params?.industrial_capital_id) qs.set("industrial_capital_id", params.industrial_capital_id);
    if (params?.lens) qs.set("lens", params.lens);
    const q = qs.toString();
    return http<{ items: import("./types").Turnover[] }>(`/v1/turnovers${q ? "?" + q : ""}`);
  },

  recordCycle: (
    id: string,
    cycle: {
      started_at: string;
      ended_at: string;
      advance_pence: number;
      returned_pence: number;
      production_minutes: number;
      circulation_minutes: number;
      returned_form: "money" | "productive";
    },
  ) =>
    http<import("./types").TurnoverCycle>(`/v1/turnovers/${id}/cycles`, {
      method: "POST",
      body: JSON.stringify(cycle),
    }),

  recomputeNumber: (id: string) =>
    http<import("./types").TurnoverNumber>(`/v1/turnovers/${id}/recompute-number`, {
      method: "POST",
    }),

  getNumber: (id: string) => http<import("./types").TurnoverNumber>(`/v1/turnovers/${id}/number`),
};


// Vol. II Ch. 8 — Fixed Capital and Circulating Capital
export const compositionApi = {
  createComponent: (c: Omit<import("./types").CapitalComponent, "id" | "entered_at">) =>
    http<import("./types").CapitalComponent>("/v1/capital-components", {
      method: "POST",
      body: JSON.stringify(c),
    }),

  getComponent: (id: string) =>
    http<import("./types").CapitalComponent>(`/v1/capital-components/${id}`),

  listComponents: (params?: { industrial_capital_id?: string; kind?: string; role?: string }) => {
    const q = new URLSearchParams();
    if (params?.industrial_capital_id) q.set("industrial_capital_id", params.industrial_capital_id);
    if (params?.kind) q.set("kind", params.kind);
    if (params?.role) q.set("role", params.role);
    const qs = q.toString();
    return http<import("./types").CapitalComponent[]>(`/v1/capital-components${qs ? "?" + qs : ""}`);
  },

  registerFixedItem: (item: Omit<import("./types").FixedCapitalItem, "id" | "purchased_at">) =>
    http<import("./types").FixedCapitalItem>("/v1/fixed-items", {
      method: "POST",
      body: JSON.stringify(item),
    }),

  getFixedItem: (id: string) =>
    http<import("./types").FixedCapitalItem>(`/v1/fixed-items/${id}`),

  recordSubcomponent: (itemId: string, sub: Omit<import("./types").FixedCapitalSubcomponent, "id" | "fixed_capital_item_id">) =>
    http<import("./types").FixedCapitalSubcomponent>(`/v1/fixed-items/${itemId}/subcomponents`, {
      method: "POST",
      body: JSON.stringify(sub),
    }),

  recordWear: (itemId: string, wear: Omit<import("./types").WearAndTear, "id" | "fixed_capital_item_id" | "calculated_at">) =>
    http<import("./types").WearAndTear>(`/v1/fixed-items/${itemId}/wear`, {
      method: "POST",
      body: JSON.stringify(wear),
    }),

  recordAutoWear: (itemId: string, periodMinutes: number, speedBP?: number) =>
    http<import("./types").WearAndTear>(
      `/v1/fixed-items/${itemId}/wear/auto?period_minutes=${periodMinutes}` +
        (speedBP === undefined ? "" : `&speed_bp=${speedBP}`),
      { method: "POST" },
    ),

  getSinkingFund: (itemId: string) =>
    http<import("./types").SinkingFundForItem>(`/v1/fixed-items/${itemId}/sinking-fund`),

  recordRepair: (itemId: string, repair: Omit<import("./types").Repair, "id" | "fixed_capital_item_id">) =>
    http<import("./types").Repair>(`/v1/fixed-items/${itemId}/repairs`, {
      method: "POST",
      body: JSON.stringify(repair),
    }),

  recordReinvestment: (itemId: string, r: Omit<import("./types").SinkingFundReinvestment, "id" | "fixed_capital_item_id" | "occurred_at">) =>
    http<import("./types").SinkingFundReinvestment>(`/v1/fixed-items/${itemId}/reinvestments`, {
      method: "POST",
      body: JSON.stringify(r),
    }),

  recordCirculatingCycle: (c: Omit<import("./types").CirculatingCycle, "id">) =>
    http<import("./types").CirculatingCycle>("/v1/circulating-cycles", {
      method: "POST",
      body: JSON.stringify(c),
    }),
};

// Vol. II Ch. 9 — The Aggregate Turnover of Advanced Capital
export const aggregateTurnoverApi = {
  create: (body: {
    industrial_capital_id: string;
    contributions: Array<{
      capital_component_id?: string;
      kind: string;
      advanced_pence: number;
      turnover_number_basis_points: number;
      difference_kind?: string;
    }>;
  }) =>
    http<import("./types").AggregateTurnover>("/v1/aggregate-turnovers", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  list: (industrial_capital_id?: string) => {
    const qs = industrial_capital_id
      ? `?industrial_capital_id=${encodeURIComponent(industrial_capital_id)}`
      : "";
    return http<import("./types").AggregateTurnover[]>(`/v1/aggregate-turnovers${qs}`);
  },

  get: (id: string) =>
    http<import("./types").AggregateTurnover>(`/v1/aggregate-turnovers/${id}`),

  recompute: (id: string) =>
    http<import("./types").AggregateTurnover>(`/v1/aggregate-turnovers/${id}/recompute`, {
      method: "POST",
      body: "{}",
    }),

  recordLifetimeCycle: (id: string, duration_minutes: number) =>
    http<import("./types").LifetimeCycle>(`/v1/aggregate-turnovers/${id}/lifetime-cycle`, {
      method: "POST",
      body: JSON.stringify({ duration_minutes }),
    }),

  recordCrisisPhase: (id: string, phase: string, notes?: string) =>
    http<import("./types").CrisisCyclePhaseRecord>(
      `/v1/aggregate-turnovers/${id}/crisis-phase`,
      {
        method: "POST",
        body: JSON.stringify({ phase, notes }),
      }
    ),
};

// Vol. II Ch. 14 — The Time of Circulation (refined)
export const circulationTimeV2Api = {
  listDistanceLagRelations: () =>
    http<{ items: import("./types").DistanceLagRelation[] }>("/v1/distance-lag"),
  createDistanceLagRelation: (input: import("./types").CreateDistanceLagRelationInput) =>
    http<import("./types").DistanceLagRelation>("/v1/distance-lag", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  listSpeedImprovements: (market_id?: string) => {
    const qs = market_id ? `?market_id=${encodeURIComponent(market_id)}` : "";
    return http<{ items: import("./types").CirculationSpeedImprovement[] }>(`/v1/circulation-speed-improvements${qs}`);
  },
  createSpeedImprovement: (input: import("./types").CreateCirculationSpeedImprovementInput) =>
    http<import("./types").SpeedImprovementApplied>("/v1/circulation-speed-improvements", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  moneyCapitalAdvance: (input: import("./types").MoneyCapitalAdvanceInput) => {
    const qs = new URLSearchParams(
      Object.entries(input).map(([k, v]) => [k, String(v)])
    ).toString();
    return http<import("./types").MoneyCapitalAdvanceResult>(`/v1/money-capital-advance?${qs}`);
  },
  circulationSpeedEffect: (input: import("./types").CirculationSpeedEffectInput) => {
    const qs = new URLSearchParams(
      Object.entries(input).map(([k, v]) => [k, String(v)])
    ).toString();
    return http<import("./types").MoneyCapitalChange>(`/v1/circulation-speed-effect?${qs}`);
  },
  upgradeSellingPhase: (turnoverID: string, phaseID: string, input: import("./types").CreateSellingPhaseDetailedInput) =>
    http<import("./types").SellingPhaseDetailed>(
      `/v1/turnover-time/${turnoverID}/selling-phase/${phaseID}/detail`,
      { method: "POST", body: JSON.stringify(input) }
    ),
  getAnnualSurplusPenalty: (turnoverID: string, period: string) =>
    http<import("./types").AnnualSurplusPenalty>(
      `/v1/turnover-time/${turnoverID}/annual-surplus-penalty?period=${encodeURIComponent(period)}`
    ),
};

// ── Vol. II Ch. 4 — capital parts and supply/demand ─────────────────────────

export const industrialCapitalApi = {
  list: () => http<import("./types").IndustrialCapital[]>("/v1/industrial-capitals"),
  get: (id: string) => http<import("./types").IndustrialCapital>(`/v1/industrial-capitals/${id}`),
  movePart: (id: string, partId: string, input: { stage: import("./types").CapitalStage; pence?: number }) =>
    http<import("./types").CapitalPartMove>(`/v1/industrial-capitals/${id}/parts/${partId}/move`, {
      method: "POST",
      body: JSON.stringify(input),
    }),
  getSupplyDemand: (id: string, period: string) =>
    http<import("./types").SupplyDemandImbalance>(
      `/v1/industrial-capitals/${id}/supply-demand?period=${encodeURIComponent(period)}`
    ),
};

// ── Vol. II Ch. 15 §§I-IV — capital for the time of circulation ─────────────

export const circulationCapitalApi = {
  list: () => http<{ items: import("./types").CirculationCapital[] }>("/v1/circulation-capitals"),
  create: (input: import("./types").CreateCirculationCapitalInput) =>
    http<import("./types").CirculationCapital>("/v1/circulation-capitals", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  change: (id: string, circulationPeriodMinutes: number) =>
    http<import("./types").CirculationChange>(
      `/v1/circulation-capitals/${id}/change?circulation_period_minutes=${circulationPeriodMinutes}`
    ),
};

// ── Vol. II Ch. 15 — The Effects of a Change of Prices ──────────────────────

export const priceRevolutionApi = {
  create: (input: import("./types").CreatePriceRevolutionInput) =>
    http<import("./types").PriceRevolutionRecord>("/v1/price-revolutions", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  get: (id: string) =>
    http<import("./types").PriceRevolutionRecord>(`/v1/price-revolutions/${id}`),

  recordPriceCase: (
    id: string,
    input: { fall_case?: string; rise_case?: string }
  ) =>
    http<import("./types").PriceCaseRecord>(
      `/v1/price-revolutions/${id}/price-case`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  recordInventoryRevaluation: (
    input: import("./types").RecordInventoryRevaluationInput
  ) =>
    http<import("./types").InventoryRevaluation>("/v1/inventory-revaluations", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  recordSpeculativeHold: (
    input: import("./types").RecordSpeculativeHoldInput
  ) =>
    http<import("./types").SpeculativeHold>("/v1/speculative-holds", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getCompound: (industrialCapitalId: string, period: string) =>
    http<import("./types").CompoundCapitalAdjustment>(
      `/v1/price-revolutions/compound?industrial_capital_id=${encodeURIComponent(industrialCapitalId)}&period=${encodeURIComponent(period)}`
    ),
};

// Vol. II Ch. 16 — The Turnover of Variable Capital
export const annualSurplusRateApi = {
  createAdvance: (input: import("./types").CreateVariableCapitalAdvanceInput) =>
    http<import("./types").VariableCapitalAdvance>("/v1/variable-capital-advances", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getAdvance: (id: string) =>
    http<import("./types").VariableCapitalAdvance>(`/v1/variable-capital-advances/${id}`),

  listAdvances: (industrialCapitalId?: string) =>
    http<{ items: import("./types").VariableCapitalAdvance[] }>(
      `/v1/variable-capital-advances${industrialCapitalId ? `?industrial_capital_id=${encodeURIComponent(industrialCapitalId)}` : ""}`
    ),

  recordPerCircuitRate: (
    id: string,
    input: { surplus_pence: number; variable_pence: number }
  ) =>
    http<import("./types").PerCircuitSurplusRate>(
      `/v1/variable-capital-advances/${id}/per-circuit-rate`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  computeAnnualRate: (id: string, period: string) =>
    http<import("./types").AnnualSurplusRate>(
      `/v1/variable-capital-advances/${id}/compute-annual-rate?period=${encodeURIComponent(period)}`,
      { method: "POST", body: "{}" }
    ),

  listAnnualRates: (industrialCapitalId?: string, period?: string) => {
    const params = new URLSearchParams();
    if (industrialCapitalId) params.set("industrial_capital_id", industrialCapitalId);
    if (period) params.set("period", period);
    const qs = params.toString();
    return http<{ items: import("./types").AnnualSurplusRate[] }>(
      `/v1/annual-surplus-rates${qs ? `?${qs}` : ""}`
    );
  },

  createContrast: (input: {
    capital_a_id: string;
    capital_b_id: string;
    period: string;
  }) =>
    http<import("./types").AnnualSurplusRateContrast>(
      "/v1/annual-surplus-rate-contrasts",
      { method: "POST", body: JSON.stringify(input) }
    ),

  getReproduction: (id: string, yearMinutes?: 504000 | 525600) => {
    const qs = yearMinutes ? `?year_minutes=${yearMinutes}` : "";
    return http<import("./types").VariableCapitalReproduction>(
      `/v1/variable-capital-reproductions/${id}${qs}`
    );
  },
};

// Vol. II Ch. 18 — The Role of Money-Capital in Reproduction
export const moneyCapitalApi = {
  listApportionments: () =>
    http<import("./types").MoneySupplyApportionment[]>("/v1/reproduction/apportionments"),

  listInterDepartmentSettlements: () =>
    http<import("./types").InterDepartmentSettlement[]>("/v1/reproduction/inter-department-settlements"),

  createApportionment: (input: {
    total_social_money_pence: number;
    dept_i_reserve_pence: number;
    dept_ii_reserve_pence: number;
    wage_rotation_pence: number;
    idle_hoard_pence: number;
    period: string;
  }) =>
    http<import("./types").MoneySupplyApportionment>("/v1/reproduction/apportionments", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  checkApportionmentBalance: (id: string) =>
    http<import("./types").ApportionmentBalanceCheck>(
      `/v1/reproduction/apportionments/${id}/balance-check`
    ),

  createDepartmentReserve: (input: {
    department: string;
    reserve_pence: number;
    reserve_purpose: string;
    period: string;
  }) =>
    http<import("./types").DepartmentMoneyReserve>("/v1/reproduction/department-reserves", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createCirculatingMoneyMass: (input: {
    money_stock_pence: number;
    velocity_per_year_basis_points: number;
    period: string;
  }) =>
    http<import("./types").CirculatingMoneyMass>("/v1/reproduction/circulating-money-masses", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createWageRotationFund: (input: {
    fund_pence: number;
    wage_cycle_frequency: number;
    department: string;
    period: string;
  }) =>
    http<import("./types").WageRotationFund>("/v1/reproduction/wage-rotation-funds", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  createInterDepartmentSettlement: (input: {
    from_department: string;
    to_department: string;
    settled_pence: number;
    settlement_purpose: string;
    period: string;
  }) =>
    http<import("./types").InterDepartmentSettlement>("/v1/reproduction/inter-department-settlements", {
      method: "POST",
      body: JSON.stringify(input),
    }),
};

// Vol. II Ch. 17 — The Circulation of Surplus-Value
export const surplusCirculationApi = {
  create: (input: { period: string; total_surplus_pence?: number }) =>
    http<import("./types").SurplusCirculation>("/v1/reproduction/surplus-circulations", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  get: (id: string) =>
    http<import("./types").SurplusCirculation>(`/v1/reproduction/surplus-circulations/${id}`),

  list: () =>
    http<{ items: import("./types").SurplusCirculation[] }>("/v1/reproduction/surplus-circulations"),

  recordSource: (id: string, input: { source: string; pence: number }) =>
    http<import("./types").RealisationSourceEntry>(
      `/v1/reproduction/surplus-circulations/${id}/realisation-source`,
      { method: "POST", body: JSON.stringify(input) }
    ),

  socialAggregate: (period: string) =>
    http<import("./types").SocialCapitalAggregate>(
      `/v1/reproduction/social-aggregate?period=${encodeURIComponent(period)}`
    ),

  realisationPuzzles: () =>
    http<{ items: import("./types").RealisationPuzzle[] }>("/v1/reproduction/realisation-puzzles"),
};

// Vol. II Ch. 20 — Simple Reproduction
export const simpleReproductionApi = {
  createScheme: (input: { period: string }) =>
    http<import("./types").SimpleReproductionScheme>("/v1/reproduction/simple/schemes", {
      method: "POST", body: JSON.stringify(input),
    }),

  getScheme: (id: string) =>
    http<import("./types").SimpleReproductionScheme>(`/v1/reproduction/simple/schemes/${id}`),

  listSchemes: (period?: string) =>
    http<import("./types").SimpleReproductionScheme[]>(
      `/v1/reproduction/simple/schemes${period ? `?period=${encodeURIComponent(period)}` : ""}`
    ),

  addDepartment: (id: string, input: { department: string; constant_pence: number; variable_pence: number; surplus_pence: number; total_pence: number; turnover_number_bp?: number }) =>
    http<import("./types").DepartmentalCapital>(`/v1/reproduction/simple/schemes/${id}/departments`, {
      method: "POST", body: JSON.stringify(input),
    }),

  recordExchange: (id: string, input: { from_department: string; to_department: string; pence: number; kind: string; description: string }) =>
    http<import("./types").InterDepartmentExchange>(`/v1/reproduction/simple/schemes/${id}/exchanges`, {
      method: "POST", body: JSON.stringify(input),
    }),

  advanceTick: (id: string, input?: { worker_pool_size?: number; subsistence_basket_pence?: number }) =>
    http<import("./types").ReproductionTick>(`/v1/reproduction/simple/schemes/${id}/tick`, {
      method: "POST", body: JSON.stringify(input ?? {}),
    }),

  balanceCheck: (id: string) =>
    http<import("./types").BalanceCheckResult>(`/v1/reproduction/simple/schemes/${id}/balance-check`),

  buildFromAnnualRates: (input: { period: string; departments: { department: string; constant_pence: number; variable_pence: number; annual_surplus_bp: number }[] }) =>
    http<import("./types").SimpleReproductionScheme>(`/v1/reproduction/simple/schemes/from-annual-rates`, {
      method: "POST", body: JSON.stringify(input),
    }),

  recordMoneyLoop: (id: string, input: { period: string }) =>
    http<import("./types").MoneyClosedLoop>(`/v1/reproduction/simple/schemes/${id}/money-loop`, {
      method: "POST", body: JSON.stringify(input),
    }),
};

// Vol. II Ch. 21 — Extended Reproduction
export const extendedReproductionApi = {
  listSchemes: (period?: string) =>
    http<import("./types").ExtendedReproductionScheme[]>(
      `/v1/reproduction/extended/schemes${period ? `?period=${encodeURIComponent(period)}` : ""}`
    ),

  createScheme: (input: { period: string; accumulation_rate_i_bps: number; accumulation_rate_ii_bps: number }) =>
    http<import("./types").ExtendedReproductionScheme>("/v1/reproduction/extended/schemes", {
      method: "POST", body: JSON.stringify(input),
    }),

  getScheme: (id: string) =>
    http<import("./types").ExtendedReproductionScheme>(`/v1/reproduction/extended/schemes/${id}`),

  addDepartment: (id: string, input: { department: string; constant_pence: number; variable_pence: number; surplus_pence: number; total_pence: number; turnover_number_bp?: number }) =>
    http<import("./types").DepartmentalCapital>(`/v1/reproduction/extended/schemes/${id}/departments`, {
      method: "POST", body: JSON.stringify(input),
    }),

  createReinvestment: (id: string, input: { department: string; delta_constant_pence: number; delta_variable_pence: number; consumed_surplus_pence: number; cycle_number: number }) =>
    http<import("./types").Reinvestment>(`/v1/reproduction/extended/schemes/${id}/reinvestments`, {
      method: "POST", body: JSON.stringify(input),
    }),

  tickScheme: (id: string) =>
    http<import("./types").ExtendedReproductionScheme>(`/v1/reproduction/extended/schemes/${id}/tick`, {
      method: "POST", body: "{}",
    }),

  getMoneyRequirement: (id: string, baseMoneyPence?: number) =>
    http<import("./types").ExtendedMoneyRequirement>(
      `/v1/reproduction/extended/schemes/${id}/money-requirement${baseMoneyPence !== undefined ? `?base_money_pence=${baseMoneyPence}` : ""}`
    ),

  createMultiPeriodScheme: (
    input:
      | { label: string; scheme_ids: string[] }
      | { label: string; initial_scheme_id: string; length_cycles: number },
  ) =>
    http<import("./types").MultiPeriodScheme>("/v1/reproduction/extended/multi-period", {
      method: "POST", body: JSON.stringify(input),
    }),

  getMultiPeriodScheme: (id: string) =>
    http<import("./types").MultiPeriodScheme>(`/v1/reproduction/extended/multi-period/${id}`),

  listCompositionShifts: (id: string) =>
    http<import("./types").CompositionShift[]>(`/v1/reproduction/extended/multi-period/${id}/composition-shift`),

  listGrowthLeads: (id: string) =>
    http<import("./types").DepartmentIGrowthLead[]>(`/v1/reproduction/extended/multi-period/${id}/growth-lead`),
};

// Vol. III Ch. 1 — Cost-Price and Profit
export const financeApi = {
  listCostPrices: () =>
    http<{ items: import("./types").CostPriceResponse[] }>("/v1/profit/cost-price").then((r) => r.items),

  getCostPrice: (id: string) =>
    http<import("./types").CostPriceResponse>(`/v1/profit/cost-price/${id}`),

  computeCostPrice: (input: {
    constant: number;
    variable: number;
    fixed_wear_and_tear?: number;
    fixed_advanced?: number;
  }) =>
    http<import("./types").CostPriceResponse>("/v1/profit/cost-price", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getProfitForm: (input: { cost_price: number; surplus_value: number }) =>
    http<import("./types").ProfitFormResponse>("/v1/profit/profit-form", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Vol. III Ch. 2 — The Rate of Profit
  listProfitRates: () =>
    http<{ items: import("./types").ProfitRateAnalysisResponse[] }>("/v1/profit/rate").then((r) => r.items),

  getProfitRate: (id: string) =>
    http<import("./types").ProfitRateAnalysisResponse>(`/v1/profit/rate/${id}`),

  computeProfitRate: (input: { constant: number; variable: number; surplus_value: number }) =>
    http<import("./types").ProfitRateAnalysisResponse>("/v1/profit/rate", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Vol. III Ch. 3 — Relation of the Rate of Profit to the Rate of Surplus-Value
  listVariations: () =>
    http<{ items: import("./types").VariationAnalysisResponse[] }>("/v1/profit/variation").then((r) => r.items),

  getVariation: (id: string) =>
    http<import("./types").VariationAnalysisResponse>(`/v1/profit/variation/${id}`),

  analyseVariation: (input: {
    initial: { c: number; v: number; s_rate: number };
    changed: { c: number; v: number; s_rate: number };
  }) =>
    http<import("./types").VariationAnalysisResponse>("/v1/profit/variation", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  compareProfitRates: (input: {
    first: { c: number; v: number; s_rate: number };
    second: { c: number; v: number; s_rate: number };
  }) =>
    http<import("./types").ProfitRateComparisonResponse>("/v1/profit/compare", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Vol. III Ch. 4 — The Effect of the Turnover on the Rate of Profit
  listTurnoverAnalyses: () =>
    http<{ items: import("./types").TurnoverAnalysisResponse[] }>("/v1/profit/turnover-analysis").then((r) => r.items),

  getTurnoverAnalysis: (id: string) =>
    http<import("./types").TurnoverAnalysisResponse>(`/v1/profit/turnover-analysis/${id}`),

  // n comes as n_tenths, or from Vol. II as n_basis_points, or as
  // turnover_time_minutes with a named year_minutes (#526, R-0ff316).
  createTurnoverAnalysis: (input: {
    c: number; v: number; s_rate: number; n_tenths?: number;
    n_basis_points?: number; turnover_time_minutes?: number; year_minutes?: 504000 | 525600;
    money_circuit_id?: string; turnover_id?: string;
  }) =>
    http<import("./types").TurnoverAnalysisResponse>("/v1/profit/turnover-analysis", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Vol. III Ch. 5 — Economy in the Employment of Constant Capital
  listEconomyAnalyses: () =>
    http<{ items: import("./types").EconomyAnalysisResponse[] }>("/v1/profit/economy").then((r) => r.items),

  getEconomyAnalysis: (id: string) =>
    http<import("./types").EconomyAnalysisResponse>(`/v1/profit/economy/${id}`),

  createEconomyAnalysis: (input: {
    kind: import("./types").EconomyKind;
    constant: number;
    variable: number;
    surplus_value: number;
    saving: number;
  }) =>
    http<import("./types").EconomyAnalysisResponse>("/v1/profit/economy", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Vol. III Ch. 6 — The Effect of Price Fluctuation on the Rate of Profit
  listPriceFluctuationAnalyses: () =>
    http<{ items: import("./types").PriceFluctuationAnalysisResponse[] }>("/v1/profit/price-fluctuation").then((r) => r.items),

  getPriceFluctuationAnalysis: (id: string) =>
    http<import("./types").PriceFluctuationAnalysisResponse>(`/v1/profit/price-fluctuation/${id}`),

  createPriceFluctuationAnalysis: (input: {
    fixed: number;
    original_material: number;
    price_factor: number;
    variable: number;
    surplus_value: number;
  }) =>
    http<import("./types").PriceFluctuationAnalysisResponse>("/v1/profit/price-fluctuation", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // §II — release and tie-up of variable capital (pure compute, GET).
  variableCapitalRevaluation: (input: import("./types").VariableCapitalRevaluationInput) => {
    const params = new URLSearchParams(
      Object.entries(input).map(([k, v]) => [k, String(v)] as [string, string]),
    );
    return http<import("./types").VariableCapitalRevaluationResult>(
      `/v1/profit/variable-capital-revaluation?${params}`,
    );
  },

  // Vol. III Ch. 7 — Supplementary Remarks (on the rate of profit)
  listCompositionEffects: () =>
    http<{ items: import("./types").CompositionEffectAnalysisResponse[] }>("/v1/profit/composition-effect").then((r) => r.items),

  getCompositionEffect: (id: string) =>
    http<import("./types").CompositionEffectAnalysisResponse>(`/v1/profit/composition-effect/${id}`),

  computeCompositionEffect: (input: {
    s_a: number;
    v_a: number;
    c_a: number;
    s_b: number;
    v_b: number;
    c_b: number;
  }) =>
    http<import("./types").CompositionEffectAnalysisResponse>("/v1/profit/composition-effect", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  listMagnitudeChanges: () =>
    http<{ items: import("./types").MagnitudeChangeAnalysisResponse[] }>("/v1/profit/magnitude-change").then((r) => r.items),

  getMagnitudeChange: (id: string) =>
    http<import("./types").MagnitudeChangeAnalysisResponse>(`/v1/profit/magnitude-change/${id}`),

  computeMagnitudeChange: (input: {
    kind: import("./types").MagnitudeChangeKind;
    original_capital: number;
    original_profit: number;
    factor: number;
    original_variable?: number;
    new_variable?: number;
  }) =>
    http<import("./types").MagnitudeChangeAnalysisResponse>("/v1/profit/magnitude-change", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  getPartISummary: () =>
    http<import("./types").PartISummaryResponse>("/v1/profit/summary"),

  // Vol. III Ch. 8 — Different Compositions of Capitals in Different Branches
  listProductionSpheres: () =>
    http<{ items: import("./types").ProductionSphereResponse[] }>("/v1/avgprofit/spheres").then((r) => r.items),
  getProductionSphere: (id: string) =>
    http<import("./types").ProductionSphereResponse>(`/v1/avgprofit/spheres/${id}`),
  createProductionSphere: (input: import("./types").ProductionSphereInput) =>
    http<import("./types").ProductionSphereResponse>("/v1/avgprofit/spheres", { method: "POST", body: JSON.stringify(input) }),

  // Vol. III Ch. 9 — Formation of a General Rate of Profit
  computeGeneralProfitRate: (input: import("./types").GeneralRateInput) =>
    http<import("./types").GeneralProfitRateResponse>("/v1/avgprofit/general-rate", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  getGeneralProfitRate: (id: string) =>
    http<import("./types").GeneralProfitRateResponse>(`/v1/avgprofit/general-rate/${id}`),
  createPriceOfProduction: (input: { sphere_name: string; cost_price: number; capital_advanced?: number; general_rate: number; commodity_value: number; variable_capital?: number; social_variable_capital?: number; social_total_capital?: number }) =>
    http<import("./types").PriceOfProductionResponse>("/v1/avgprofit/price-of-production", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  listPricesOfProduction: () =>
    http<{ items: import("./types").PriceOfProductionResponse[] }>("/v1/avgprofit/price-of-production").then((r) => r.items),
  getPriceOfProduction: (id: string) =>
    http<import("./types").PriceOfProductionResponse>(`/v1/avgprofit/price-of-production/${id}`),
  computeSocialAggregate: (input: import("./types").GeneralRateInput) =>
    http<import("./types").GeneralRateAggregate>("/v1/avgprofit/social-aggregate", {
      method: "POST",
      body: JSON.stringify(input),
    }),

  // Vol. III Ch. 10 — Equalisation of the General Rate of Profit Through Competition
  createMarketValue: (input: { sphere_name: string; bulk_condition_value: number; bulk_qty: number; best_condition_value: number; best_qty: number; worst_condition_value: number; worst_qty: number }) =>
    http<import("./types").MarketValueResponse>("/v1/avgprofit/market-value", { method: "POST", body: JSON.stringify(input) }),
  getMarketValue: (id: string) =>
    http<import("./types").MarketValueResponse>(`/v1/avgprofit/market-value/${id}`),
  computeSurplusProfit: (input: { firm_name: string; individual_value: number; market_value: number; output_qty: number; general_rate: number }) =>
    http<import("./types").SurplusProfitResponse>("/v1/avgprofit/surplus-profit", { method: "POST", body: JSON.stringify(input) }),
  getSurplusProfit: (id: string) =>
    http<import("./types").SurplusProfitResponse>(`/v1/avgprofit/surplus-profit/${id}`),
  createCapitalFlow: (input: { sphere_name: string; current_sphere_rate: number; general_rate: number; market_price: number; market_value: number; sphere_capital: number; unit_cost_price: number; flow_share_bp: number }) =>
    http<import("./types").EqualisationResponse>("/v1/avgprofit/capital-flow", { method: "POST", body: JSON.stringify(input) }),
  getEqualisation: (id: string) =>
    http<import("./types").EqualisationResponse>(`/v1/avgprofit/equalisation/${id}`),
  computeSocialEqualisation: (input: { spheres: { sphere_name: string; sphere_capital: number; initial_rate: number }[] }) =>
    http<import("./types").SocialEqualisationResponse>("/v1/avgprofit/social-equalisation", { method: "POST", body: JSON.stringify(input) }),

  // Vol. III Ch. 11 — Effects of General Wage Fluctuations on Prices of Production
  createWageEffectAnalysis: (input: {
    base_constant: number;
    base_variable: number;
    s_rate: number;
    wage_factor: number;
    spheres: { name: string; c: number; v: number }[];
  }) =>
    http<import("./types").WageEffectAnalysisResponse>("/v1/avgprofit/wage-effect", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  listWageEffectAnalyses: () =>
    http<{ items: import("./types").WageEffectAnalysisResponse[] }>("/v1/avgprofit/wage-effect").then((r) => r.items),
  getWageEffectAnalysis: (id: string) =>
    http<import("./types").WageEffectAnalysisResponse>(`/v1/avgprofit/wage-effect/${id}`),

  // Vol. III Ch. 12 — Supplementary Remarks (on prices of production)
  createPriceOfProductionChange: (input: {
    sphere_name: string;
    cause: "general_rate_change" | "individual_value_change" | "both" | "";
    old_price: number;
    new_price: number;
  }) =>
    http<import("./types").PriceOfProductionChangeResponse>("/v1/avgprofit/price-change", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  getPriceOfProductionChange: (id: string) =>
    http<import("./types").PriceOfProductionChangeResponse>(`/v1/avgprofit/price-change/${id}`),
  createCompensationGround: (input: { reason: string; appears_to_be: string }) =>
    http<import("./types").CompensationGroundResponse>("/v1/avgprofit/compensation-ground", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  getPartIISummary: () =>
    http<import("./types").PartIISummaryResponse>("/v1/avgprofit/summary"),

  // Vol. III Ch. 13 — The Law as Such (Tendential Fall in the Rate of Profit)
  createCompositionTrajectory: (input: {
    label: string;
    surplus_value_rate: number;
    steps: [number, number][];
  }) =>
    http<import("./types").CompositionTrajectoryResponse>("/v1/tendency/trajectory", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  listCompositionTrajectories: () =>
    http<{ items: import("./types").CompositionTrajectoryResponse[] }>("/v1/tendency/trajectory").then(
      (r) => r.items,
    ),
  getCompositionTrajectory: (id: string) =>
    http<import("./types").CompositionTrajectoryResponse>(`/v1/tendency/trajectory/${id}`),
  computeRateMassContradiction: (
    input:
      | { old_c: number; old_rate: number; new_c: number; new_rate: number }
      // Both states read from a stored trajectory's first and last periods.
      | { trajectory_id: string },
  ) =>
    http<import("./types").RateMassContradictionResponse>("/v1/tendency/rate-mass", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  getRateMassContradiction: (id: string) =>
    http<import("./types").RateMassContradictionResponse>(`/v1/tendency/rate-mass/${id}`),

  // Vol. III Ch. 14 — Counteracting Influences
  createCounteractingForce: (input: { kind: string; note?: string }) =>
    http<import("./types").CounteractingForceResponse>("/v1/tendency/counteracting-force", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  getCounteractingForce: (id: string) =>
    http<import("./types").CounteractingForceResponse>(`/v1/tendency/counteracting-force/${id}`),
  createCounteractingScenario: (input: {
    label: string;
    force_kinds: string[];
    steps: [number, number][];
    surplus_value_rate: number;
  }) =>
    http<import("./types").CounteractingScenarioResponse>("/v1/tendency/scenario", {
      method: "POST",
      body: JSON.stringify(input),
    }),
  listCounteractingScenarios: () =>
    http<{ items: import("./types").CounteractingScenarioResponse[] }>("/v1/tendency/scenario").then(
      (r) => r.items,
    ),
  getCounteractingScenario: (id: string) =>
    http<import("./types").CounteractingScenarioResponse>(`/v1/tendency/scenario/${id}`),

  // Vol. III Ch. 15 — Internal Contradictions of the Law
  createCrisis: (body: import("./types").CreateCrisisInput) =>
    http<import("./types").CrisisResponse>("/v1/tendency/crisis", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listCrises: () =>
    http<{ items: import("./types").CrisisResponse[] }>("/v1/tendency/crisis").then(
      (r) => r.items ?? [],
    ),
  getCrisis: (id: string) =>
    http<import("./types").CrisisResponse>(`/v1/tendency/crisis/${id}`),
  createContradiction: (body: { kind: string; note?: string; rate_mass_id?: string }) =>
    http<import("./types").InternalContradictionResponse>("/v1/tendency/contradiction", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  getContradiction: (id: string) =>
    http<import("./types").InternalContradictionResponse>(`/v1/tendency/contradiction/${id}`),
  getPartIIISummary: () =>
    http<import("./types").PartIIISummaryResponse>("/v1/tendency/summary"),

  // Vol. III Ch. 16 — Commercial Capital
  createCommercialCapital: (body: {
    money_advanced: number;
    commodity_description: string;
    function: number;
  }) =>
    http<import("./types").CommercialCapitalResponse>("/v1/merchant/commercial-capital", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listCommercialCapitals: () =>
    http<{ items: import("./types").CommercialCapitalResponse[] }>("/v1/merchant/commercial-capital").then(
      (r) => r.items ?? [],
    ),
  getCommercialCapital: (id: string) =>
    http<import("./types").CommercialCapitalResponse>(`/v1/merchant/commercial-capital/${id}`),

  // Vol. III Ch. 17 — Commercial Profit
  createCommercialProfit: (body: {
    productive_capital?: number; // with money_circuit_id, omitted = its c + v
    commercial_capital: number;
    surplus_value?: number; // with money_circuit_id, omitted = its s
    money_circuit_id?: string;
  }) =>
    http<import("./types").CommercialProfitResponse>("/v1/merchant/commercial-profit", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listCommercialProfits: () =>
    http<{ items: import("./types").CommercialProfitResponse[] }>("/v1/merchant/commercial-profit").then(
      (r) => r.items ?? [],
    ),
  getCommercialProfit: (id: string) =>
    http<import("./types").CommercialProfitResponse>(`/v1/merchant/commercial-profit/${id}`),
  computeCommercialPriceFormation: (body: {
    constant_capital?: number; // c, v and s: state all three, or money_circuit_id
    variable_capital?: number;
    surplus_value?: number;
    merchant_capital: number;
    circulation_costs?: number; // decimal pence; omitted = 0
    money_circuit_id?: string;
  }) =>
    http<import("./types").CommercialPriceFormationResponse>("/v1/merchant/price-formation", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  // Vol. III Ch. 18 — Merchant Turnover
  createMerchantTurnover: (body: {
    money_advanced: number;
    general_rate_bp?: number;
    general_rate_id?: string; // takes the rate from a stored general rate
    turnover_count: number;
    units_per_turnover: number;
  }) =>
    http<import("./types").MerchantTurnoverResponse>("/v1/merchant/turnover", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listMerchantTurnovers: () =>
    http<{ items: import("./types").MerchantTurnoverResponse[] }>("/v1/merchant/turnover").then(
      (r) => r.items ?? [],
    ),
  getMerchantTurnover: (id: string) =>
    http<import("./types").MerchantTurnoverResponse>(`/v1/merchant/turnover/${id}`),
  computeTurnoverEffect: (body: {
    money_advanced: number;
    general_rate_bp?: number;
    general_rate_id?: string; // takes the rate from a stored general rate
    units_per_turnover: number;
    turnover_counts: number[];
  }) =>
    http<import("./types").TurnoverEffectAnalysisResponse>("/v1/merchant/turnover-effect", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  // Vol. III Ch. 19 — Money-Dealing Capital
  createMoneyDealingCapital: (body: {
    money_advanced: number;
    general_rate_bp: number;
    operation_kinds: number[];
    general_rate_id?: string; // optional; sources general_rate_bp (send 0 for the number)
    money_circuit_id?: string; // optional; bounds profit by the P-node surplus
  }) =>
    http<import("./types").MoneyDealingCapitalResponse>("/v1/merchant/money-dealing", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listMoneyDealingCapitals: () =>
    http<{ items: import("./types").MoneyDealingCapitalResponse[] }>("/v1/merchant/money-dealing").then(
      (r) => r.items ?? [],
    ),
  getMoneyDealingCapital: (id: string) =>
    http<import("./types").MoneyDealingCapitalResponse>(`/v1/merchant/money-dealing/${id}`),

  // Vol. III Ch. 20 — Historical Facts about Merchant's Capital
  createHistoricalMerchantCapital: (body: {
    name: string;
    stage: import("./types").DevelopmentStage;
    profit_source: string;
    wage_labour: boolean;
    subordination_index: number;
  }) =>
    http<import("./types").HistoricalMerchantCapitalResponse>("/v1/merchant/historical-forms", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listHistoricalMerchantCapitals: () =>
    http<{ items: import("./types").HistoricalMerchantCapitalResponse[] }>("/v1/merchant/historical-forms").then(
      (r) => r.items ?? [],
    ),
  getHistoricalMerchantCapital: (id: string) =>
    http<import("./types").HistoricalMerchantCapitalResponse>(`/v1/merchant/historical-forms/${id}`),

  // Vol. III Ch. 21 — Interest-Bearing Capital
  createInterestBearingCapital: (body: {
    money_advanced: number;
    interest_rate_bp: number;
    loan_term_days: number;
    average_profit_rate_bp: number; // required: the average rate of profit that bounds interest
    general_rate_id?: string;     // optional; sources average_profit_rate_bp (send 0 for the number)
    rate_of_interest_id?: string; // optional; sources interest_rate_bp (send 0 for the number)
    money_circuit_id?: string;    // optional; bounds interest by the P-node surplus
  }) =>
    http<import("./types").InterestBearingCapital>("/v1/credit/interest-bearing-capital", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listInterestBearingCapitals: () =>
    http<{ items: import("./types").InterestBearingCapital[] }>("/v1/credit/interest-bearing-capital").then(
      (r) => r.items ?? [],
    ),
  getInterestBearingCapital: (id: string) =>
    http<import("./types").InterestBearingCapital>(`/v1/credit/interest-bearing-capital/${id}`),

  // Vol. III Ch. 22 — Rate of Interest
  createRateOfInterest: (body: {
    rate_bp: number;
    average_profit_rate_bp: number;
    cycle_phase: number;
    period: string;
  }) =>
    http<import("./types").RateOfInterest>("/v1/credit/rate-of-interest", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listRatesOfInterest: () =>
    http<{ items: import("./types").RateOfInterest[] }>("/v1/credit/rate-of-interest").then(
      (r) => r.items ?? [],
    ),
  getRateOfInterest: (id: string) =>
    http<import("./types").RateOfInterest>(`/v1/credit/rate-of-interest/${id}`),
  computeInterestRateAnalysis: (body: {
    average_profit_rate_bp: number;
    interest_rate_bp: number;
  }) =>
    http<import("./types").InterestRateAnalysis>("/v1/credit/interest-rate-analysis", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  // Vol. III Ch. 23 — Interest and Profit of Enterprise
  createProfitDivision: (body: {
    total_profit_bp: number;
    interest_bp: number;
    rate_of_interest_id?: string; // read interest_bp from a stored rate
    ownership_form: number;
    wages_labour_minutes: number;
    mystification_index: number;
  }) =>
    http<import("./types").ProfitDivision>("/v1/credit/profit-division", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listProfitDivisions: () =>
    http<{ items: import("./types").ProfitDivision[] }>("/v1/credit/profit-division").then(
      (r) => r.items ?? [],
    ),
  getProfitDivision: (id: string) =>
    http<import("./types").ProfitDivision>(`/v1/credit/profit-division/${id}`),

  // Vol. III Ch. 24 — Compound Interest (Fetish Capital)
  createCompoundInterestSchedule: (body: {
    principal: number;
    rate_bp: number;
    period_years: number;
    fetish_form: number;
    profit_rate_bp?: number;  // optional: the rate of profit that presupposes rate_bp (Ch. 24 note 1)
    workday_minutes?: number; // optional: the working day whose surplus part caps the last period's claim
    necessary_minutes?: number; // part of the day that replaces labour-power
    labourers?: number; // simultaneously exploited; 0 reads as 1
    working_days?: number; // days in the period; 0 reads as 1
  }) =>
    http<import("./types").CompoundInterestSchedule>("/v1/credit/compound-interest", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listCompoundInterestSchedules: () =>
    http<{ items: import("./types").CompoundInterestSchedule[] }>("/v1/credit/compound-interest").then(
      (r) => r.items ?? [],
    ),
  getCompoundInterestSchedule: (id: string) =>
    http<import("./types").CompoundInterestSchedule>(`/v1/credit/compound-interest/${id}`),

  // Vol. III Ch. 25 — Credit and Fictitious Capital
  createBillOfExchange: (body: {
    drawer: string;
    drawee: string;
    face_value: number;
    maturity_days: number;
    description: string;
  }) =>
    http<import("./types").BillOfExchange>("/v1/credit/bills-of-exchange", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listBillsOfExchange: () =>
    http<{ items: import("./types").BillOfExchange[] }>("/v1/credit/bills-of-exchange").then(
      (r) => r.items ?? [],
    ),
  getBillOfExchange: (id: string) =>
    http<import("./types").BillOfExchange>(`/v1/credit/bills-of-exchange/${id}`),
  createFictitiousCapital: (body: {
    kind: number;
    name: string;
    annual_income: number;
    rate_bp: number;
    description: string;
    rate_of_interest_id?: string; // optional; sources rate_bp (send 0 for the number)
  }) =>
    http<import("./types").FictitiousCapital>("/v1/credit/fictitious-capital", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listFictitiousCapitals: () =>
    http<{ items: import("./types").FictitiousCapital[] }>("/v1/credit/fictitious-capital").then(
      (r) => r.items ?? [],
    ),
  getFictitiousCapital: (id: string) =>
    http<import("./types").FictitiousCapital>(`/v1/credit/fictitious-capital/${id}`),
  createMoneyCapitalAccumulation: (body: import("./types").CreateMoneyCapitalAccumulationInput) =>
    http<import("./types").MoneyCapitalAccumulation>("/v1/credit/money-capital-accumulation", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listMoneyCapitalAccumulations: () =>
    http<{ items: import("./types").MoneyCapitalAccumulation[] }>("/v1/credit/money-capital-accumulation").then(
      (r) => r.items ?? [],
    ),
  getMoneyCapitalAccumulation: (id: string) =>
    http<import("./types").MoneyCapitalAccumulation>(`/v1/credit/money-capital-accumulation/${id}`),
  // Vol. III Ch. 27 — The Role of Credit in Capitalist Production
  createStockCompany: (body: import("./types").CreateStockCompanyInput) =>
    http<import("./types").StockCompany>("/v1/credit/stock-companies", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listStockCompanies: () =>
    http<{ items: import("./types").StockCompany[] }>("/v1/credit/stock-companies").then(
      (r) => r.items ?? [],
    ),
  getStockCompany: (id: string) =>
    http<import("./types").StockCompany>(`/v1/credit/stock-companies/${id}`),
  createCooperativeFactory: (body: import("./types").CreateCooperativeFactoryInput) =>
    http<import("./types").CooperativeFactory>("/v1/credit/cooperative-factories", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listCooperativeFactories: () =>
    http<{ items: import("./types").CooperativeFactory[] }>("/v1/credit/cooperative-factories").then(
      (r) => r.items ?? [],
    ),
  // Vol. III Ch. 28 — Medium of Circulation and Capital (Tooke and Fullarton)
  createCurrencyObservation: (body: import("./types").CreateCurrencyObservationInput) =>
    http<import("./types").CurrencyObservation>("/v1/credit/currency-observations", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listCurrencyObservations: () =>
    http<{ items: import("./types").CurrencyObservation[] }>("/v1/credit/currency-observations").then(
      (r) => r.items ?? [],
    ),
  getCurrencyObservation: (id: string) =>
    http<import("./types").CurrencyObservation>(`/v1/credit/currency-observations/${id}`),
  // Vol. III Ch. 30 — Money-Capital and Real Capital, I
  createRealCapitalAccumulation: (
    body: import("./types").CreateRealCapitalAccumulationInput,
  ) =>
    http<import("./types").RealCapitalAccumulation>("/v1/credit/real-capital-accumulation", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listRealCapitalAccumulations: () =>
    http<{ items: import("./types").RealCapitalAccumulation[] }>(
      "/v1/credit/real-capital-accumulation",
    ).then((r) => r.items ?? []),
  getRealCapitalAccumulation: (id: string) =>
    http<import("./types").RealCapitalAccumulation>(
      `/v1/credit/real-capital-accumulation/${id}`,
    ),
  // Vol. III Ch. 31 — Money-Capital and Real Capital, II
  createFloatingCapital: (body: import("./types").CreateFloatingCapitalInput) =>
    http<import("./types").FloatingCapital>("/v1/credit/floating-capital", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listFloatingCapitals: () =>
    http<{ items: import("./types").FloatingCapital[] }>(
      "/v1/credit/floating-capital",
    ).then((r) => r.items ?? []),
  getFloatingCapital: (id: string) =>
    http<import("./types").FloatingCapital>(`/v1/credit/floating-capital/${id}`),
  // Vol. III Ch. 32 — Money-Capital and Real Capital, III (Conclusion)
  createCapitalRelease: (body: import("./types").CreateCapitalReleaseInput) =>
    http<import("./types").CapitalRelease>("/v1/credit/capital-release", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listCapitalReleases: () =>
    http<{ items: import("./types").CapitalRelease[] }>(
      "/v1/credit/capital-release",
    ).then((r) => r.items ?? []),
  getCapitalRelease: (id: string) =>
    http<import("./types").CapitalRelease>(`/v1/credit/capital-release/${id}`),
  // Vol. III Ch. 29 — Component Parts of Bank Capital
  createBankCapital: (body: import("./types").CreateBankCapitalInput) =>
    http<import("./types").BankCapital>("/v1/credit/bank-capital", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listBankCapitals: () =>
    http<{ items: import("./types").BankCapital[] }>("/v1/credit/bank-capital").then(
      (r) => r.items ?? [],
    ),
  getBankCapital: (id: string) =>
    http<import("./types").BankCapital>(`/v1/credit/bank-capital/${id}`),
  createFictitiousCapitalValuation: (
    body: import("./types").CreateFictitiousCapitalValuationInput,
  ) =>
    http<import("./types").FictitiousCapitalValuation>(
      "/v1/credit/fictitious-capital-valuation",
      {
        method: "POST",
        body: JSON.stringify(body),
      },
    ),
  listFictitiousCapitalValuations: () =>
    http<{ items: import("./types").FictitiousCapitalValuation[] }>(
      "/v1/credit/fictitious-capital-valuation",
    ).then((r) => r.items ?? []),
  getFictitiousCapitalValuation: (id: string) =>
    http<import("./types").FictitiousCapitalValuation>(
      `/v1/credit/fictitious-capital-valuation/${id}`,
    ),
  // Vol. III Ch. 33 — The Medium of Circulation in the Credit System
  createClearingHouseSettlement: (
    body: import("./types").CreateClearingHouseSettlementInput,
  ) =>
    http<import("./types").ClearingHouseSettlement>(
      "/v1/credit/clearing-house-settlements",
      {
        method: "POST",
        body: JSON.stringify(body),
      },
    ),
  listClearingHouseSettlements: () =>
    http<{ items: import("./types").ClearingHouseSettlement[] }>(
      "/v1/credit/clearing-house-settlements",
    ).then((r) => r.items ?? []),
  getClearingHouseSettlement: (id: string) =>
    http<import("./types").ClearingHouseSettlement>(
      `/v1/credit/clearing-house-settlements/${id}`,
    ),
  // Vol. III Ch. 34 — The Currency Principle and the English Bank Legislation
  createNoteIssueConstraint: (
    body: import("./types").CreateNoteIssueConstraintInput,
  ) =>
    http<import("./types").NoteIssueConstraint>(
      "/v1/credit/note-issue-constraints",
      {
        method: "POST",
        body: JSON.stringify(body),
      },
    ),
  listNoteIssueConstraints: () =>
    http<{ items: import("./types").NoteIssueConstraint[] }>(
      "/v1/credit/note-issue-constraints",
    ).then((r) => r.items ?? []),
  getNoteIssueConstraint: (id: string) =>
    http<import("./types").NoteIssueConstraint>(
      `/v1/credit/note-issue-constraints/${id}`,
    ),
  // Vol. III Ch. 35 — Precious Metal and Rate of Exchange
  createGoldReserve: (
    body: import("./types").CreateGoldReserveInput,
  ) =>
    http<import("./types").GoldReserve>(
      "/v1/credit/gold-reserves",
      {
        method: "POST",
        body: JSON.stringify(body),
      },
    ),
  listGoldReserves: () =>
    http<{ items: import("./types").GoldReserve[] }>(
      "/v1/credit/gold-reserves",
    ).then((r) => r.items ?? []),
  getGoldReserve: (id: string) =>
    http<import("./types").GoldReserve>(
      `/v1/credit/gold-reserves/${id}`,
    ),
  createRateOfExchange: (
    body: import("./types").CreateRateOfExchangeInput,
  ) =>
    http<import("./types").RateOfExchange>(
      "/v1/credit/rates-of-exchange",
      {
        method: "POST",
        body: JSON.stringify(body),
      },
    ),
  listRatesOfExchange: () =>
    http<{ items: import("./types").RateOfExchange[] }>(
      "/v1/credit/rates-of-exchange",
    ).then((r) => r.items ?? []),
  getRateOfExchange: (id: string) =>
    http<import("./types").RateOfExchange>(
      `/v1/credit/rates-of-exchange/${id}`,
    ),
  // Vol. III Ch. 36 — Pre-Capitalist Relationships (Usurer's Capital)
  createUsurersCapital: (
    body: import("./types").CreateUsurersCapitalInput,
  ) =>
    http<import("./types").UsurersCapital>(
      "/v1/credit/usurers-capital",
      {
        method: "POST",
        body: JSON.stringify(body),
      },
    ),
  listUsurersCapitals: () =>
    http<{ items: import("./types").UsurersCapital[] }>(
      "/v1/credit/usurers-capital",
    ).then((r) => r.items ?? []),
  getUsurersCapital: (id: string) =>
    http<import("./types").UsurersCapital>(
      `/v1/credit/usurers-capital/${id}`,
    ),

  // Vol. III Ch. 37 — Introduction (to Ground-Rent, opens Part VI)
  createLandParcel: (body: import("./types").CreateLandParcelInput) =>
    http<import("./types").LandParcel>("/v1/rent/parcels", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listLandParcels: () =>
    http<{ items: import("./types").LandParcel[] }>("/v1/rent/parcels").then(
      (r) => r.items ?? [],
    ),
  getLandParcel: (id: string) =>
    http<import("./types").LandParcel>(`/v1/rent/parcels/${id}`),
  createGroundRent: (body: import("./types").CreateGroundRentInput) =>
    http<import("./types").GroundRent>("/v1/rent/rents", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listGroundRents: () =>
    http<{ items: import("./types").GroundRent[] }>("/v1/rent/rents").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 38 — Differential Rent: General Remarks
  createPoPSurplusProfit: (body: import("./types").CreatePoPSurplusProfitInput) =>
    http<import("./types").PriceOfProductionSurplusProfit>("/v1/rent/surplus-profits", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listPoPSurplusProfits: () =>
    http<{ items: import("./types").PriceOfProductionSurplusProfit[] }>("/v1/rent/surplus-profits").then(
      (r) => r.items ?? [],
    ),
  createMonopolisedNaturalForce: (body: import("./types").CreateMonopolisedNaturalForceInput) =>
    http<import("./types").MonopolisedNaturalForce>("/v1/rent/monopolised-forces", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listMonopolisedNaturalForces: () =>
    http<{ items: import("./types").MonopolisedNaturalForce[] }>("/v1/rent/monopolised-forces").then(
      (r) => r.items ?? [],
    ),
  createDifferentialRent: (body: import("./types").CreateDifferentialRentInput) =>
    http<import("./types").DifferentialRentRecord>("/v1/rent/differential-rents", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listDifferentialRents: () =>
    http<{ items: import("./types").DifferentialRentRecord[] }>("/v1/rent/differential-rents").then(
      (r) => r.items ?? [],
    ),
  createCapitalisedRentPrice: (body: import("./types").CreateCapitalisedRentPriceInput) =>
    http<import("./types").CapitalisedRentPrice>("/v1/rent/capitalised-prices", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listCapitalisedRentPrices: () =>
    http<{ items: import("./types").CapitalisedRentPrice[] }>("/v1/rent/capitalised-prices").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 39 — Differential Rent I
  createDR1Table: (body: import("./types").CreateDifferentialRentITableInput) =>
    http<import("./types").DifferentialRentITableWithEntries>("/v1/rent/dr1-tables", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listDR1Tables: () =>
    http<{ items: import("./types").DifferentialRentITable[] }>("/v1/rent/dr1-tables").then(
      (r) => r.items ?? [],
    ),
  getDR1Table: (id: string) =>
    http<import("./types").DifferentialRentITableWithEntries>(`/v1/rent/dr1-tables/${id}`),
  listDR1Entries: (id: string) =>
    http<{ items: import("./types").DifferentialRentIEntry[] }>(`/v1/rent/dr1-tables/${id}/entries`).then(
      (r) => r.items ?? [],
    ),
  createLocationRentFactor: (body: import("./types").CreateLocationRentFactorInput) =>
    http<import("./types").LocationRentFactor>("/v1/rent/location-rent-factors", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listLocationRentFactors: () =>
    http<{ items: import("./types").LocationRentFactor[] }>("/v1/rent/location-rent-factors").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 40 — Differential Rent II
  createSuccessiveInvestment: (body: import("./types").CreateSuccessiveInvestmentInput) =>
    http<import("./types").SuccessiveInvestment>("/v1/rent/successive-investments", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listSuccessiveInvestments: () =>
    http<{ items: import("./types").SuccessiveInvestment[] }>("/v1/rent/successive-investments").then(
      (r) => r.items ?? [],
    ),
  getDR2Table: (parcelId: string, year?: number) =>
    http<import("./types").DifferentialRentIITableWithInvestments>(
      `/v1/rent/dr2-tables/${parcelId}${year ? `?year=${year}` : ""}`,
    ),
  createLeaseTerm: (body: import("./types").CreateLeaseTermInput) =>
    http<import("./types").LeaseTerm>("/v1/rent/lease-terms", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listLeaseTerms: () =>
    http<{ items: import("./types").LeaseTerm[] }>("/v1/rent/lease-terms").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 41 — DR II Constant Price of Production
  createDR2Outcome: (body: import("./types").CreateDifferentialRentIIOutcomeInput) =>
    http<import("./types").DifferentialRentIIOutcome>("/v1/rent/dr2-outcomes", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listDR2Outcomes: () =>
    http<{ items: import("./types").DifferentialRentIIOutcome[] }>("/v1/rent/dr2-outcomes").then(
      (r) => r.items ?? [],
    ),
  createIntensiveExtensive: (body: import("./types").CreateIntensiveExtensiveComparisonInput) =>
    http<import("./types").IntensiveExtensiveComparison>("/v1/rent/intensive-extensive", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listIntensiveExtensive: () =>
    http<{ items: import("./types").IntensiveExtensiveComparison[] }>("/v1/rent/intensive-extensive").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 42 — DR II Falling Price of Production
  createSoilExclusionEvent: (body: import("./types").CreateSoilExclusionEventInput) =>
    http<import("./types").SoilExclusionEvent>("/v1/rent/exclusion-events", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listSoilExclusionEvents: () =>
    http<{ items: import("./types").SoilExclusionEvent[] }>("/v1/rent/exclusion-events").then(
      (r) => r.items ?? [],
    ),
  createFallingPriceDR2Outcome: (body: import("./types").CreateFallingPriceDR2OutcomeInput) =>
    http<import("./types").FallingPriceDR2Outcome>("/v1/rent/dr2-falling-outcomes", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listFallingPriceDR2Outcomes: () =>
    http<{ items: import("./types").FallingPriceDR2Outcome[] }>("/v1/rent/dr2-falling-outcomes").then(
      (r) => r.items ?? [],
    ),
  createNormalCapitalPerAcre: (body: import("./types").CreateNormalCapitalPerAcreInput) =>
    http<import("./types").NormalCapitalPerAcre>("/v1/rent/normal-capital", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listNormalCapitalPerAcre: () =>
    http<{ items: import("./types").NormalCapitalPerAcre[] }>("/v1/rent/normal-capital").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 43 — DR II Rising Price of Production
  createRisingPriceDR2Outcome: (body: import("./types").CreateRisingPriceDR2OutcomeInput) =>
    http<import("./types").RisingPriceDR2Outcome>("/v1/rent/rising-price-outcomes", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listRisingPriceDR2Outcomes: () =>
    http<{ items: import("./types").RisingPriceDR2Outcome[] }>("/v1/rent/rising-price-outcomes").then(
      (r) => r.items ?? [],
    ),
  createRentSequence: (body: import("./types").CreateRentSequenceInput) =>
    http<import("./types").CreateRentSequenceResponse>("/v1/rent/rent-sequences", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listRentSequences: () =>
    http<{ items: import("./types").RentSequence[] }>("/v1/rent/rent-sequences").then(
      (r) => r.items ?? [],
    ),
  createEngelsTableEntry: (body: import("./types").CreateEngelsTableEntryInput) =>
    http<import("./types").EngelsTableEntry>("/v1/rent/engels-tables", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listEngelsTableEntries: () =>
    http<{ items: import("./types").EngelsTableEntry[] }>("/v1/rent/engels-tables").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 44 — Differential Rent on the Worst Cultivated Soil
  createRentOnWorstSoil: (body: import("./types").CreateRentOnWorstSoilInput) =>
    http<import("./types").RentOnWorstSoil>("/v1/rent/worst-soil-rents", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listRentOnWorstSoils: () =>
    http<{ items: import("./types").RentOnWorstSoil[] }>("/v1/rent/worst-soil-rents").then(
      (r) => r.items ?? [],
    ),
  createSoilImprovementCapital: (body: import("./types").CreateSoilImprovementCapitalInput) =>
    http<import("./types").SoilImprovementCapital>("/v1/rent/soil-improvements", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listSoilImprovementCapitals: () =>
    http<{ items: import("./types").SoilImprovementCapital[] }>("/v1/rent/soil-improvements").then(
      (r) => r.items ?? [],
    ),
  createRegulatingPriceShift: (body: import("./types").CreateRegulatingPriceShiftInput) =>
    http<import("./types").RegulatingPriceShift>("/v1/rent/regulating-price-shifts", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listRegulatingPriceShifts: () =>
    http<{ items: import("./types").RegulatingPriceShift[] }>("/v1/rent/regulating-price-shifts").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 45 — Absolute Ground-Rent
  createAgriculturalComposition: (body: import("./types").CreateAgriculturalCompositionInput) =>
    http<import("./types").AgriculturalComposition>("/v1/rent/compositions", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listAgriculturalCompositions: () =>
    http<{ items: import("./types").AgriculturalComposition[] }>("/v1/rent/compositions").then(
      (r) => r.items ?? [],
    ),
  createValuePriceGap: (body: import("./types").CreateValuePriceGapInput) =>
    http<import("./types").ValuePriceGap>("/v1/rent/value-gaps", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listValuePriceGaps: () =>
    http<{ items: import("./types").ValuePriceGap[] }>("/v1/rent/value-gaps").then(
      (r) => r.items ?? [],
    ),
  createAbsoluteRent: (body: import("./types").CreateAbsoluteRentInput) =>
    http<import("./types").AbsoluteRent>("/v1/rent/absolute-rents", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listAbsoluteRents: () =>
    http<{ items: import("./types").AbsoluteRent[] }>("/v1/rent/absolute-rents").then(
      (r) => r.items ?? [],
    ),
  getAbsoluteRent: (id: string) =>
    http<import("./types").AbsoluteRent>(`/v1/rent/absolute-rents/${id}`),
  createAbsoluteRentLimit: (body: import("./types").CreateAbsoluteRentLimitInput) =>
    http<import("./types").AbsoluteRentLimit>("/v1/rent/rent-limits", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  computeGeneralRateExclusion: (body: import("./types").GeneralRateExclusionInput) =>
    http<import("./types").GeneralRateExclusion>("/v1/rent/general-rate-exclusions", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listAbsoluteRentLimits: () =>
    http<{ items: import("./types").AbsoluteRentLimit[] }>("/v1/rent/rent-limits").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 46 — Building Site Rent, Rent in Mining, Price of Land
  createBuildingSiteRent: (body: import("./types").CreateBuildingSiteRentInput) =>
    http<import("./types").BuildingSiteRent>("/v1/rent/building-rents", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listBuildingSiteRents: () =>
    http<{ items: import("./types").BuildingSiteRent[] }>("/v1/rent/building-rents").then(
      (r) => r.items ?? [],
    ),
  createMiningRent: (body: import("./types").CreateMiningRentInput) =>
    http<import("./types").MiningRent>("/v1/rent/mining-rents", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listMiningRents: () =>
    http<{ items: import("./types").MiningRent[] }>("/v1/rent/mining-rents").then(
      (r) => r.items ?? [],
    ),
  createMonopolyPriceRent: (body: import("./types").CreateMonopolyPriceRentInput) =>
    http<import("./types").MonopolyPriceRent>("/v1/rent/monopoly-rents", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listMonopolyPriceRents: () =>
    http<{ items: import("./types").MonopolyPriceRent[] }>("/v1/rent/monopoly-rents").then(
      (r) => r.items ?? [],
    ),
  createLandPriceScenario: (body: import("./types").CreateLandPriceScenarioInput) =>
    http<import("./types").LandPriceScenario>("/v1/rent/land-price-scenarios", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listLandPriceScenarios: () =>
    http<{ items: import("./types").LandPriceScenario[] }>("/v1/rent/land-price-scenarios").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 47 — Genesis of Capitalist Ground-Rent
  createRentHistoricalForm: (body: import("./types").CreateRentHistoricalFormInput) =>
    http<import("./types").RentHistoricalForm>("/v1/rent/historical-forms", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listRentHistoricalForms: () =>
    http<{ items: import("./types").RentHistoricalForm[] }>("/v1/rent/historical-forms").then(
      (r) => r.items ?? [],
    ),
  createHistoricalRentTransition: (body: import("./types").CreateHistoricalRentTransitionInput) =>
    http<import("./types").HistoricalRentTransition>("/v1/rent/historical-transitions", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listHistoricalRentTransitions: () =>
    http<{ items: import("./types").HistoricalRentTransition[] }>("/v1/rent/historical-transitions").then(
      (r) => r.items ?? [],
    ),
  createSmallPeasantProduction: (body: import("./types").CreateSmallPeasantProductionInput) =>
    http<import("./types").SmallPeasantProduction>("/v1/rent/small-peasant-productions", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listSmallPeasantProductions: () =>
    http<{ items: import("./types").SmallPeasantProduction[] }>("/v1/rent/small-peasant-productions").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 48 — The Trinity Formula
  createTrinityFormula: (body: import("./types").CreateTrinityFormulaInput) =>
    http<import("./types").TrinityFormulaResponse>("/v1/revenue/trinity-formulas", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  getTrinityFormula: (id: string) =>
    http<import("./types").TrinityFormula>(`/v1/revenue/trinity-formulas/${id}`),
  listRevenueFetishForms: () =>
    http<{ items: import("./types").RevenueFetishForm[] }>("/v1/revenue/fetish-forms").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 49 — Concerning the Analysis of the Process of Production
  createAnnualComposition: (body: import("./types").CreateAnnualCompositionInput) =>
    http<import("./types").AnnualCompositionResponse>("/v1/revenue/annual-compositions", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  getAnnualComposition: (id: string) =>
    http<import("./types").AnnualCompositionResponse>(`/v1/revenue/annual-compositions/${id}`),
  createSurplusPartition: (body: import("./types").CreateSurplusPartitionInput) =>
    http<import("./types").SurplusValuePartition>("/v1/revenue/surplus-partitions", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  // Vol. III Ch. 50 — Illusions Created by Competition
  listCompetitionIllusions: () =>
    http<{ items: import("./types").CompetitionIllusion[] }>("/v1/revenue/competition-illusions").then(
      (r) => r.items ?? [],
    ),
  createCostPriceFetish: (body: import("./types").CreateCostPriceFetishInput) =>
    http<import("./types").CostPriceFetish>("/v1/revenue/cost-price-fetishes", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  createAnnualRevenueAccount: (body: import("./types").CreateAnnualRevenueAccountInput) =>
    http<import("./types").AnnualRevenueAccount>("/v1/revenue/annual-accounts", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listValueAppearanceContrasts: () =>
    http<{ items: import("./types").ValueAppearanceContrast[] }>("/v1/revenue/value-contrasts").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 51 — Distribution Relations and Production Relations
  listProductionRelationBases: () =>
    http<{ items: import("./types").ProductionRelationBasis[] }>("/v1/revenue/production-bases").then(
      (r) => r.items ?? [],
    ),
  listDistributionRelations: () =>
    http<{ items: import("./types").DistributionRelation[] }>("/v1/revenue/distribution-relations").then(
      (r) => r.items ?? [],
    ),
  listHistoricalTransiences: () =>
    http<{ items: import("./types").HistoricalTransience[] }>("/v1/revenue/historical-transiences").then(
      (r) => r.items ?? [],
    ),
  createProductiveForceContradiction: (body: import("./types").CreateProductiveForceContradictionInput) =>
    http<import("./types").ProductiveForceContradiction>("/v1/revenue/productive-force-contradictions", {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listProductiveForceContradictions: () =>
    http<{ items: import("./types").ProductiveForceContradiction[] }>("/v1/revenue/productive-force-contradictions").then(
      (r) => r.items ?? [],
    ),

  // Vol. III Ch. 52 — Classes
  listSocialClasses: () =>
    http<{ items: import("./types").SocialClass[] }>("/v1/revenue/classes").then((r) => r.items ?? []),
  getSocialClass: (id: string) =>
    http<import("./types").SocialClassDetail>(`/v1/revenue/classes/${id}`),
  listClassAmbiguities: () =>
    http<{ items: import("./types").ClassAmbiguity[] }>("/v1/revenue/class-ambiguities").then((r) => r.items ?? []),
};
