// Package httpapi exposes market-service over HTTP. Routes implement the
// surface for owners, offers, exchanges, the universal equivalent, the
// money-commodity, and prices — the domain of Capital Vol. I, Ch. 2.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/theding0x/capital-simulator/pkg/money"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circulation"
	"github.com/theding0x/capital-simulator/services/market-service/internal/costs"
	"github.com/theding0x/capital-simulator/services/market-service/internal/market"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/valuation"
)

// ExchangeNotifier is told of completed exchanges so the counterparty's circuit
// leg can be closed in agent-service (#216). A nil Notifier disables it.
type ExchangeNotifier interface {
	NotifyExchange(ctx context.Context, e market.Exchange) error
}

// CommodityValuer computes the value, in labour-minutes, of qty units of a
// commodity from its SNLT in commodity-service. It returns an error wrapping
// valuation.ErrUnknownCommodity when the commodity does not exist.
type CommodityValuer interface {
	ValueOf(ctx context.Context, id market.CommodityID, qty float64) (market.RealisedValue, error)
}

// CircuitResolver looks up, in simulation-engine, the commodity-capital C′ a
// selling phase throws on the market (#564). Errors wrap
// circuits.ErrUnknownCommodityCircuit or circuits.ErrUnknownIndustrialCapital
// when simulation-engine has no such record.
type CircuitResolver interface {
	// CommodityCapitalValue returns W(C′) of the circuit in canonical pence.
	CommodityCapitalValue(ctx context.Context, id circulation.CommodityCircuitID) (circulation.Pence, error)
	// CommodityCircuitOf returns the commodity circuit the capital names.
	CommodityCircuitOf(ctx context.Context, id circulation.IndustrialCapitalID) (circulation.CommodityCircuitID, error)
}

// Handler bundles the dependencies for the HTTP layer.
type Handler struct {
	Store    store.Store
	Notifier ExchangeNotifier
	// Valuer derives each side's value for POST /v1/exchanges. Without it
	// exchanges are refused (503): the equivalence would rest on the caller's
	// word (R-9ae730).
	Valuer CommodityValuer
	// Circuits resolves the C′ of a selling phase in simulation-engine.
	// Without it selling phases cannot be opened (503): C′ would be only a
	// label and a value the caller asserts (#564).
	Circuits CircuitResolver
	Logger   *slog.Logger
}

// New constructs a Handler. The notifier is optional and set by the caller.
func New(s store.Store, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{Store: s, Logger: logger}
}

// --- request / response types -----------------------------------------------

type createOwnerRequest struct {
	Name string `json:"name"`
}

type createOfferRequest struct {
	OwnerID          market.OwnerID     `json:"owner_id"`
	CommodityID      market.CommodityID `json:"commodity_id"`
	Quantity         float64            `json:"quantity"`
	SeeksKind        string             `json:"seeks_kind"`
	SeeksCommodityID market.CommodityID `json:"seeks_commodity_id,omitempty"`
}

type createExchangeRequest struct {
	GiverID             market.OwnerID     `json:"giver_id"`
	ReceiverID          market.OwnerID     `json:"receiver_id"`
	GiverCommodityID    market.CommodityID `json:"giver_commodity_id"`
	GiverQty            float64            `json:"giver_qty"`
	ReceiverCommodityID market.CommodityID `json:"receiver_commodity_id"`
	ReceiverQty         float64            `json:"receiver_qty"`
	// GiverValue and ReceiverValue are optional. The service derives the
	// labour-time value of each side from commodity-service (R-9ae730); if a
	// caller supplies a value it must agree with the derived one.
	GiverValue    market.RealisedValue `json:"giver_value"`
	ReceiverValue market.RealisedValue `json:"receiver_value"`
	// RealisedValue is optional; when omitted it is the common value of both
	// sides. When supplied it must equal that common value.
	RealisedValue market.RealisedValue `json:"realised_value"`
	// GiverTransportLegID sells the consignment a transport leg carried: the
	// whole of it, once.
	GiverTransportLegID string `json:"giver_transport_leg_id"`
}

type setUniversalEquivalentRequest struct {
	CommodityID market.CommodityID `json:"commodity_id"`
}

type setMoneyCommodityRequest struct {
	CommodityID market.CommodityID `json:"commodity_id"`
}

type computePriceRequest struct {
	CommodityID      market.CommodityID `json:"commodity_id"`
	MoneyCommodityID market.CommodityID `json:"money_commodity_id"`
	CommoditySNLT    int64              `json:"commodity_snlt"`
	MoneySNLT        int64              `json:"money_snlt"`
	UnitQty          int64              `json:"unit_qty"`
}

// --- Owner handlers ---------------------------------------------------------

// CreateOwner handles POST /v1/owners.
func (h *Handler) CreateOwner(w http.ResponseWriter, r *http.Request) {
	var req createOwnerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	o := market.Owner{Name: req.Name}
	created, err := h.Store.CreateOwner(r.Context(), o)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// ListOwners handles GET /v1/owners.
func (h *Handler) ListOwners(w http.ResponseWriter, r *http.Request) {
	out, err := h.Store.ListOwners(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if out == nil {
		out = []market.Owner{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// GetOwner handles GET /v1/owners/{id}.
func (h *Handler) GetOwner(w http.ResponseWriter, r *http.Request) {
	id := market.OwnerID(r.PathValue("id"))
	o, err := h.Store.GetOwner(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// --- Offer handlers ---------------------------------------------------------

// CreateOffer handles POST /v1/offers.
func (h *Handler) CreateOffer(w http.ResponseWriter, r *http.Request) {
	var req createOfferRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	o := market.Offer{
		OwnerID:          req.OwnerID,
		CommodityID:      req.CommodityID,
		Quantity:         req.Quantity,
		SeeksKind:        req.SeeksKind,
		SeeksCommodityID: req.SeeksCommodityID,
	}
	created, err := h.Store.CreateOffer(r.Context(), o)
	if err != nil {
		if errors.Is(err, market.ErrOfferInvalid) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// ListOffers handles GET /v1/offers.
func (h *Handler) ListOffers(w http.ResponseWriter, r *http.Request) {
	out, err := h.Store.ListOffers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if out == nil {
		out = []market.Offer{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// DeleteOffer handles DELETE /v1/offers/{id}.
func (h *Handler) DeleteOffer(w http.ResponseWriter, r *http.Request) {
	id := market.OfferID(r.PathValue("id"))
	if err := h.Store.DeleteOffer(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Exchange handlers ------------------------------------------------------

// CreateExchange handles POST /v1/exchanges.
func (h *Handler) CreateExchange(w http.ResponseWriter, r *http.Request) {
	var req createExchangeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	e := market.Exchange{
		GiverID:             req.GiverID,
		ReceiverID:          req.ReceiverID,
		GiverCommodityID:    req.GiverCommodityID,
		GiverQty:            req.GiverQty,
		ReceiverCommodityID: req.ReceiverCommodityID,
		ReceiverQty:         req.ReceiverQty,
		RealisedValue:       req.RealisedValue,
		GiverTransportLegID: req.GiverTransportLegID,
	}
	if e.GiverCommodityID.IsZero() || e.ReceiverCommodityID.IsZero() {
		writeError(w, http.StatusBadRequest, "giver_commodity_id and receiver_commodity_id are required")
		return
	}
	if !(e.GiverQty > 0) || !(e.ReceiverQty > 0) {
		writeError(w, http.StatusBadRequest, "giver_qty and receiver_qty must be positive")
		return
	}
	if h.Valuer == nil {
		writeError(w, http.StatusServiceUnavailable, "commodity valuation is unavailable; an exchange of equivalents cannot be checked")
		return
	}
	// The value of each side is the value its commodity already has (its
	// SNLT × quantity, Ch. 1), computed by commodity-service, not attested by
	// the caller: Exchange.RealisedValue == commodity.Value(qty) on both sides.
	giverValue, ok := h.valueOf(w, r, e.GiverCommodityID, e.GiverQty)
	if !ok {
		return
	}
	receiverValue, ok := h.valueOf(w, r, e.ReceiverCommodityID, e.ReceiverQty)
	if !ok {
		return
	}
	if e.GiverTransportLegID != "" {
		added, legID, ok := h.carriageValue(w, r, e)
		if !ok {
			return
		}
		if added > math.MaxInt64-giverValue {
			writeError(w, http.StatusUnprocessableEntity, "the delivered value is too large")
			return
		}
		giverValue += added
		e.GiverTransportLegID = legID
	}
	if (req.GiverValue != 0 && req.GiverValue != giverValue) ||
		(req.ReceiverValue != 0 && req.ReceiverValue != receiverValue) {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf(
			"%v: supplied giver_value %d / receiver_value %d, but the commodities' SNLT gives %d / %d min",
			market.ErrValueMismatch, req.GiverValue, req.ReceiverValue, giverValue, receiverValue))
		return
	}
	if e.RealisedValue == 0 && giverValue == receiverValue {
		e.RealisedValue = giverValue
	}
	if err := e.CheckEquivalence(giverValue, receiverValue); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	created, err := h.Store.CreateExchange(r.Context(), e)
	if err != nil {
		if errors.Is(err, market.ErrSelfExchange) {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeStoreError(w, err)
		return
	}
	// Best-effort cross-service settlement: close the counterparty's circuit leg
	// in agent-service (#216). A failure here must not fail the recorded exchange.
	if h.Notifier != nil {
		h.Settle(r.Context(), created)
	}
	writeJSON(w, http.StatusCreated, created)
}

// carriageValue is the value the named transport leg added to the goods the
// giver sells (Vol. II Ch. 6 §III), in labour-time. The leg must have carried
// this commodity in this quantity; otherwise it writes the error itself.
func (h *Handler) carriageValue(w http.ResponseWriter, r *http.Request, e market.Exchange) (market.RealisedValue, string, bool) {
	leg, err := h.Store.GetTransportLeg(r.Context(), costs.TransportLegID(e.GiverTransportLegID))
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusUnprocessableEntity, "no transport leg "+e.GiverTransportLegID)
	case err != nil:
		writeStoreError(w, err)
	case string(leg.CommodityID) != string(e.GiverCommodityID) || float64(leg.Quantity) != e.GiverQty:
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf(
			"transport leg %s carried %d of %s, not %g of %s",
			leg.ID, leg.Quantity, leg.CommodityID, e.GiverQty, e.GiverCommodityID))
	case leg.AddedValue() < 0 || int64(leg.AddedValue()) > math.MaxInt64/money.LabourMinutesPerPence:
		writeError(w, http.StatusUnprocessableEntity, "the carriage value is too large")
	default:
		return market.RealisedValue(money.Pence(leg.AddedValue()).ToLabourMinutes()), string(leg.ID), true
	}
	return 0, "", false
}

// Settle sends an exchange to agent-service to close both owners' circuit legs
// and records the outcome. A failure leaves the exchange unsettled for the
// next SettlePending; it never fails the exchange itself.
func (h *Handler) Settle(ctx context.Context, e market.Exchange) {
	if err := h.Notifier.NotifyExchange(ctx, e); err != nil {
		h.Logger.Warn("failed to notify agent-service of exchange; will retry", "exchange_id", e.ID, "err", err)
		if err := h.Store.RecordSettlementFailure(ctx, e.ID); err != nil {
			h.Logger.Warn("record settlement failure", "exchange_id", e.ID, "err", err)
		}
		return
	}
	if err := h.Store.MarkExchangeSettled(ctx, e.ID); err != nil {
		h.Logger.Warn("mark exchange settled", "exchange_id", e.ID, "err", err)
	}
}

// settlementBatch bounds one retry pass.
const settlementBatch = 50

// SettlePending sends again every exchange whose circuit legs are not closed
// (#597, R-b4b7cf). agent-service names each leg by the exchange, so sending
// one twice records it once.
func (h *Handler) SettlePending(ctx context.Context) {
	if h.Notifier == nil {
		return
	}
	pending, err := h.Store.ListUnsettledExchanges(ctx, settlementBatch)
	if err != nil {
		h.Logger.Warn("list unsettled exchanges", "err", err)
		return
	}
	for _, e := range pending {
		if ctx.Err() != nil {
			return
		}
		h.Settle(ctx, e)
	}
}

// valueOf derives the value of qty units of commodity id, writing the error
// response itself when it cannot: 422 for an unknown commodity (it has no
// value to realise), 502 for any other commodity-service failure.
func (h *Handler) valueOf(w http.ResponseWriter, r *http.Request, id market.CommodityID, qty float64) (market.RealisedValue, bool) {
	v, err := h.Valuer.ValueOf(r.Context(), id, qty)
	switch {
	case err == nil:
		return v, true
	case errors.Is(err, valuation.ErrUnknownCommodity):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		h.Logger.Warn("commodity valuation failed", "commodity_id", id, "err", err)
		writeError(w, http.StatusBadGateway, "commodity valuation failed")
	}
	return 0, false
}

// ListExchanges handles GET /v1/exchanges.
func (h *Handler) ListExchanges(w http.ResponseWriter, r *http.Request) {
	out, err := h.Store.ListExchanges(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if out == nil {
		out = []market.Exchange{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// GetExchange handles GET /v1/exchanges/{id}.
func (h *Handler) GetExchange(w http.ResponseWriter, r *http.Request) {
	id := market.ExchangeID(r.PathValue("id"))
	e, err := h.Store.GetExchange(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// --- Universal equivalent handler -------------------------------------------

// SetUniversalEquivalent handles POST /v1/universal-equivalent.
func (h *Handler) SetUniversalEquivalent(w http.ResponseWriter, r *http.Request) {
	var req setUniversalEquivalentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.CommodityID.IsZero() {
		writeError(w, http.StatusBadRequest, "commodity_id is required")
		return
	}
	// Once money has crystallised in the equivalent, the equivalent cannot
	// be moved out from under it (R-a12d0c, reviewer follow-up).
	var money *market.MoneyCommodity
	switch got, err := h.Store.GetMoneyCommodity(r.Context()); {
	case err == nil:
		money = &got
	case !errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := market.CheckReelection(money, req.CommodityID); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	ue, err := h.Store.SetUniversalEquivalent(r.Context(), market.UniversalEquivalent{CommodityID: req.CommodityID})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ue)
}

// GetUniversalEquivalent handles GET /v1/universal-equivalent.
func (h *Handler) GetUniversalEquivalent(w http.ResponseWriter, r *http.Request) {
	ue, err := h.Store.GetUniversalEquivalent(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ue)
}

// --- Money commodity handlers -----------------------------------------------

// SetMoneyCommodity handles POST /v1/money-commodity.
func (h *Handler) SetMoneyCommodity(w http.ResponseWriter, r *http.Request) {
	var req setMoneyCommodityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.CommodityID.IsZero() {
		writeError(w, http.StatusBadRequest, "commodity_id is required")
		return
	}
	// Money crystallises from the universal equivalent; it is not declared
	// in a vacuum (R-a12d0c).
	var ue *market.UniversalEquivalent
	switch got, err := h.Store.GetUniversalEquivalent(r.Context()); {
	case err == nil:
		ue = &got
	case !errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	crystal, err := market.CrystalliseMoney(ue, req.CommodityID, time.Now().UTC())
	if err != nil {
		if errors.Is(err, market.ErrNoUniversalEquivalent) || errors.Is(err, market.ErrNotUniversalEquivalent) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mc, err := h.Store.SetMoneyCommodity(r.Context(), crystal)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, mc)
}

// GetMoneyCommodity handles GET /v1/money-commodity.
func (h *Handler) GetMoneyCommodity(w http.ResponseWriter, r *http.Request) {
	mc, err := h.Store.GetMoneyCommodity(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mc)
}

// --- Price handlers ---------------------------------------------------------

// ComputePrice handles POST /v1/prices — compute and store a price. A price is
// the value of the commodity expressed in the money-commodity (Ch. 3 §1): the
// money-commodity must be the one that has crystallised (409), and both values
// are derived from commodity-service (503 without it, 422 for a commodity it
// does not know). commodity_snlt and money_snlt may be omitted; a stated one
// that disagrees with the derived value is refused (422).
func (h *Handler) ComputePrice(w http.ResponseWriter, r *http.Request) {
	var req computePriceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.CommodityID.IsZero() || req.MoneyCommodityID.IsZero() {
		writeError(w, http.StatusBadRequest, "commodity_id and money_commodity_id are required")
		return
	}
	if req.UnitQty == 0 {
		req.UnitQty = 1
	}
	if req.UnitQty < 0 {
		writeError(w, http.StatusBadRequest, "unit_qty must be positive")
		return
	}
	if req.UnitQty > maxPriceUnitQty {
		writeError(w, http.StatusUnprocessableEntity, "unit_qty may be at most 1000000000")
		return
	}
	value, moneyValue, ok := h.priceValues(w, r, req)
	if !ok {
		return
	}
	amount, err := market.ComputePrice(value, moneyValue, 1)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	p, err := h.Store.SetPrice(r.Context(), market.Price{
		CommodityID:      req.CommodityID,
		MoneyCommodityID: req.MoneyCommodityID,
		Amount:           amount,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// GetPrice handles GET /v1/prices/{commodityID}.
func (h *Handler) GetPrice(w http.ResponseWriter, r *http.Request) {
	id := market.CommodityID(r.PathValue("commodityID"))
	p, err := h.Store.GetPrice(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// ListPrices handles GET /v1/prices.
func (h *Handler) ListPrices(w http.ResponseWriter, r *http.Request) {
	out, err := h.Store.ListPrices(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if out == nil {
		out = []market.Price{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// --- helpers ----------------------------------------------------------------

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid json: " + err.Error())
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrAlreadyExists):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

// maxPriceUnitQty keeps a quantity's value inside what commodity-service can state.
const maxPriceUnitQty = 1_000_000_000

// priceValues returns the value of unit_qty of the commodity and of one unit of
// the money-commodity, writing the error response itself when it cannot.
func (h *Handler) priceValues(w http.ResponseWriter, r *http.Request, req computePriceRequest) (value, moneyValue int64, ok bool) {
	mc, err := h.Store.GetMoneyCommodity(r.Context())
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusConflict, "no commodity has crystallised as money; there is nothing to express a price in")
		return 0, 0, false
	case err != nil:
		h.Logger.Error("read money commodity", "err", err)
		writeError(w, http.StatusInternalServerError, "could not read the money-commodity")
		return 0, 0, false
	case mc.CommodityID != req.MoneyCommodityID:
		writeError(w, http.StatusConflict, "money_commodity_id is not the money-commodity")
		return 0, 0, false
	}
	if h.Valuer == nil {
		writeError(w, http.StatusServiceUnavailable, "commodity valuation is unavailable; a price cannot be checked against value")
		return 0, 0, false
	}
	derive := func(id market.CommodityID, qty int64) (int64, bool) {
		v, err := h.Valuer.ValueOf(r.Context(), id, float64(qty))
		switch {
		case errors.Is(err, valuation.ErrUnknownCommodity):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return 0, false
		case err != nil:
			h.Logger.Warn("commodity valuation failed", "commodity_id", id, "err", err)
			writeError(w, http.StatusBadGateway, "commodity valuation failed")
			return 0, false
		}
		return int64(v), true
	}
	if value, ok = derive(req.CommodityID, req.UnitQty); !ok {
		return 0, 0, false
	}
	if moneyValue, ok = derive(req.MoneyCommodityID, 1); !ok {
		return 0, 0, false
	}
	// Division, not multiplication: a caller's figure cannot overflow it.
	if s := req.CommoditySNLT; s != 0 && (value/req.UnitQty != s || value%req.UnitQty != 0) {
		writeError(w, http.StatusUnprocessableEntity, "commodity_snlt disagrees with the commodity's value")
		return 0, 0, false
	}
	if req.MoneySNLT != 0 && req.MoneySNLT != moneyValue {
		writeError(w, http.StatusUnprocessableEntity, "money_snlt disagrees with the money-commodity's value")
		return 0, 0, false
	}
	return value, moneyValue, true
}
