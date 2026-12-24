package httpapi

import "github.com/theding0x/capital-simulator/pkg/httpx"

// Register attaches the market-service routes to s. Patterns use Go 1.22
// ServeMux method+path syntax.
func Register(s *httpx.Server, h *Handler) {
	// Owners
	s.HandleFunc("POST /v1/owners", h.CreateOwner)
	s.HandleFunc("GET /v1/owners", h.ListOwners)
	s.HandleFunc("GET /v1/owners/{id}", h.GetOwner)

	// Offers
	s.HandleFunc("POST /v1/offers", h.CreateOffer)
	s.HandleFunc("GET /v1/offers", h.ListOffers)
	s.HandleFunc("DELETE /v1/offers/{id}", h.DeleteOffer)

	// Exchanges
	s.HandleFunc("POST /v1/exchanges", h.CreateExchange)
	s.HandleFunc("GET /v1/exchanges", h.ListExchanges)
	s.HandleFunc("GET /v1/exchanges/{id}", h.GetExchange)

	// Universal equivalent
	s.HandleFunc("POST /v1/universal-equivalent", h.SetUniversalEquivalent)
	s.HandleFunc("GET /v1/universal-equivalent", h.GetUniversalEquivalent)

	// Money commodity
	s.HandleFunc("POST /v1/money-commodity", h.SetMoneyCommodity)
	s.HandleFunc("GET /v1/money-commodity", h.GetMoneyCommodity)

	// Prices
	s.HandleFunc("POST /v1/prices", h.ComputePrice)
	s.HandleFunc("GET /v1/prices", h.ListPrices)
	s.HandleFunc("GET /v1/prices/{commodityID}", h.GetPrice)

	// Vol. II Ch. 6 — Costs of circulation
	s.HandleFunc("POST /v1/circulation-costs", h.CreateCirculationCost)
	s.HandleFunc("GET /v1/circulation-costs/aggregate", h.AggregateCirculationCosts)
	s.HandleFunc("GET /v1/circulation-costs/system-faux-frais", h.SystemFauxFrais)
	s.HandleFunc("GET /v1/circulation-costs/{id}", h.GetCirculationCost)
	s.HandleFunc("GET /v1/circulation-costs", h.ListCirculationCosts)
	s.HandleFunc("POST /v1/circulation-agents", h.CreateCirculationAgent)
	s.HandleFunc("POST /v1/money-as-faux-frais", h.CreateMoneyAsFauxFrais)
	s.HandleFunc("POST /v1/commodity-supplies", h.CreateCommoditySupply)
	s.HandleFunc("POST /v1/commodity-supplies/{id}/storage-cost", h.AddStorageCost)
	s.HandleFunc("POST /v1/transport-tariffs", h.SetTransportTariff)
	s.HandleFunc("POST /v1/transport-legs", h.CreateTransportLeg)
	s.HandleFunc("GET /v1/transport-legs", h.ListTransportLegs)

	// Vol. II Ch. 14 — Circulation-time refinements (sub-spans, distance-lag, speed improvements)
	s.HandleFunc("POST /v1/turnover-time/{id}/selling-phase/{phaseId}/detail", h.UpgradeSellingPhase)
	s.HandleFunc("POST /v1/turnover-time/{id}/buying-phase/{phaseId}/detail", h.UpgradeBuyingPhase)
	s.HandleFunc("POST /v1/distance-lag", h.CreateDistanceLagRelation)
	s.HandleFunc("GET /v1/distance-lag", h.ListDistanceLagRelations)
	s.HandleFunc("POST /v1/circulation-speed-improvements", h.CreateCirculationSpeedImprovement)
	s.HandleFunc("GET /v1/circulation-speed-improvements", h.ListCirculationSpeedImprovements)
	s.HandleFunc("GET /v1/circulation-speed-effect", h.GetCirculationSpeedEffect)
	s.HandleFunc("GET /v1/money-capital-advance", h.GetMoneyCapitalAdvance)
	s.HandleFunc("GET /v1/turnover-time/{id}/annual-surplus-penalty", h.GetAnnualSurplusPenalty)

	// Vol. II Ch. 5 — Turnover time and circulation phases
	s.HandleFunc("POST /v1/turnover-time", h.CreateTurnoverTime)
	s.HandleFunc("GET /v1/turnover-time", h.ListTurnoverTimes)
	s.HandleFunc("GET /v1/turnover-time/{id}", h.GetTurnoverTime)
	s.HandleFunc("POST /v1/turnover-time/{id}/labour-time", h.AddLabourTime)
	s.HandleFunc("POST /v1/turnover-time/{id}/labour-interruption", h.AddLabourInterruption)
	s.HandleFunc("POST /v1/turnover-time/{id}/latent-mp", h.RecordLatentMP)
	s.HandleFunc("POST /v1/turnover-time/{id}/latent-mp/{lpc_id}/enter-production", h.EnterLatentProduction)
	s.HandleFunc("POST /v1/turnover-time/{id}/natural-process", h.RecordNaturalProcess)
	s.HandleFunc("POST /v1/turnover-time/{id}/selling-phase", h.RecordSellingPhase)
	s.HandleFunc("GET /v1/value-losses", h.ListValueLossesByCircuit)
	s.HandleFunc("GET /v1/turnover-time/{id}/value-losses", h.ListValueLosses)
	s.HandleFunc("POST /v1/turnover-time/{id}/buying-phase", h.RecordBuyingPhase)
	s.HandleFunc("GET /v1/turnover-time/{id}/active-fraction", h.GetActiveFraction)
	s.HandleFunc("POST /v1/perishability", h.SetPerishability)
	s.HandleFunc("POST /v1/market-separation", h.SetMarketSeparation)

	// Vol. I Ch. 3 — Money: hoards, payment obligations, world-money, M = ΣP / V
	s.HandleFunc("POST /v1/hoards", h.CreateHoard)
	s.HandleFunc("GET /v1/hoards", h.ListHoards)
	s.HandleFunc("GET /v1/hoards/{id}", h.GetHoard)
	s.HandleFunc("POST /v1/payment-obligations", h.CreatePaymentObligation)
	s.HandleFunc("GET /v1/payment-obligations", h.ListPaymentObligations)
	s.HandleFunc("POST /v1/payment-obligations/{id}/settle", h.SettlePaymentObligation)
	s.HandleFunc("POST /v1/world-money-transfers", h.CreateWorldMoneyTransfer)
	s.HandleFunc("GET /v1/world-money-transfers", h.ListWorldMoneyTransfers)
	s.HandleFunc("GET /v1/circulation/money-required", h.MoneyRequired)

	// Vol. I Ch. 3 — the two-leg C—M—C circuit of simple circulation.
	s.HandleFunc("POST /v1/circuits", h.CreateCircuit)
	s.HandleFunc("GET /v1/circuits", h.ListCircuits)
}
