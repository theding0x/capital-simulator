package httpapi

import (
	"errors"
	"net/http"

	"github.com/theding0x/capital-simulator/services/agent-service/internal/agent"
	"github.com/theding0x/capital-simulator/services/agent-service/internal/store"
)

type createWorkerRequest struct {
	OwnsLabourPower         bool                    `json:"owns_labour_power"`
	OwnsCommoditiesToSell   bool                    `json:"owns_commodities_to_sell"`
	CapacityMinutesPerDay   agent.LabourMinutes     `json:"capacity_minutes_per_day"`
	LabourPowerValueMinutes agent.LabourMinutes     `json:"labour_power_value_minutes"`
	SubsistenceBasket       agent.SubsistenceBasket `json:"subsistence_basket"`
}

// purchaseResponse adds how the wage stands to the seller's value of
// labour-power (#526, R-842658).
type purchaseResponse struct {
	agent.LabourPowerPurchase
	Exchange agent.LabourPowerExchange `json:"exchange"`
}

func newPurchaseResponse(p agent.LabourPowerPurchase) purchaseResponse {
	return purchaseResponse{LabourPowerPurchase: p, Exchange: p.Exchange()}
}

type createCapitalistRequest struct {
	MoneyCapital agent.LabourMinutes `json:"money_capital"`
}

type createOfferingRequest struct {
	OwnerID               agent.AgentID       `json:"owner_id"`
	CapacityMinutesPerDay agent.LabourMinutes `json:"capacity_minutes_per_day"`
	ContractDays          int64               `json:"contract_days"`
	AskingWage            agent.LabourMinutes `json:"asking_wage"`
}

type createPurchaseRequest struct {
	SellerID     agent.AgentID       `json:"seller_id"`
	BuyerID      agent.AgentID       `json:"buyer_id"`
	WageMinutes  agent.LabourMinutes `json:"wage_minutes"`
	ContractDays int64               `json:"contract_days"`
	WageFormID   agent.WageFormID    `json:"wage_form_id,omitempty"`
}

// maxCreateWorkerBody bounds POST /v1/workers now that it carries a basket.
const maxCreateWorkerBody = 64 << 10

func (h *Handler) CreateWorker(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCreateWorkerBody)
	var req createWorkerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	worker := agent.Worker{
		OwnsLabourPower:         req.OwnsLabourPower,
		OwnsCommoditiesToSell:   req.OwnsCommoditiesToSell,
		LabourPower:             agent.LabourPower{CapacityMinutesPerDay: req.CapacityMinutesPerDay},
		LabourPowerValueMinutes: req.LabourPowerValueMinutes,
		SubsistenceBasket:       req.SubsistenceBasket,
	}
	// The value of labour-power comes from the basket, which is required
	// (Ch. 6 §5; #526, R-486fd9); a stated value that contradicts it is refused.
	worker, err := agent.DeriveLabourPowerValue(worker)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := worker.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.LabourPowerStore.CreateWorker(r.Context(), worker)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetWorker(w http.ResponseWriter, r *http.Request) {
	id := agent.AgentID(r.PathValue("id"))
	worker, err := h.LabourPowerStore.GetWorker(r.Context(), id)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, worker)
}

func (h *Handler) ListWorkers(w http.ResponseWriter, r *http.Request) {
	workers, err := h.LabourPowerStore.ListWorkers(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}
	if workers == nil {
		workers = []agent.Worker{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": workers})
}

func (h *Handler) CreateCapitalist(w http.ResponseWriter, r *http.Request) {
	var req createCapitalistRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cap := agent.Capitalist{
		MoneyCapital: req.MoneyCapital,
	}
	if err := cap.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.LabourPowerStore.CreateCapitalist(r.Context(), cap)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetCapitalist(w http.ResponseWriter, r *http.Request) {
	id := agent.AgentID(r.PathValue("id"))
	cap, err := h.LabourPowerStore.GetCapitalist(r.Context(), id)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cap)
}

func (h *Handler) ListCapitalists(w http.ResponseWriter, r *http.Request) {
	caps, err := h.LabourPowerStore.ListCapitalists(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}
	if caps == nil {
		caps = []agent.Capitalist{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": caps})
}

func (h *Handler) CreateOffering(w http.ResponseWriter, r *http.Request) {
	var req createOfferingRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	offering := agent.LabourPowerOffering{
		OwnerID:               req.OwnerID,
		CapacityMinutesPerDay: req.CapacityMinutesPerDay,
		ContractDays:          req.ContractDays,
		AskingWage:            req.AskingWage,
	}
	if err := offering.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := h.requireFreeLabourer(r, req.OwnerID); err != nil {
		writePartyError(w, err)
		return
	}
	created, err := h.LabourPowerStore.CreateOffering(r.Context(), offering)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) ListOfferings(w http.ResponseWriter, r *http.Request) {
	offerings, err := h.LabourPowerStore.ListOfferings(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}
	if offerings == nil {
		offerings = []agent.LabourPowerOffering{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": offerings})
}

func (h *Handler) CreatePurchase(w http.ResponseWriter, r *http.Request) {
	var req createPurchaseRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	purchase := agent.LabourPowerPurchase{
		SellerID:     req.SellerID,
		BuyerID:      req.BuyerID,
		WageMinutes:  req.WageMinutes,
		ContractDays: req.ContractDays,
		WageFormID:   req.WageFormID,
	}
	if err := purchase.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	seller, err := h.validatePurchaseParties(r, req.SellerID, req.BuyerID)
	if err != nil {
		writePartyError(w, err)
		return
	}
	// Ch. 19: the daily wage the purchase pays is the wage-form's daily
	// pence at the MELT (#526, R-a9ca47).
	if !purchase.WageFormID.IsZero() {
		wf, err := h.WageFormStore.GetWageFormByID(r.Context(), purchase.WageFormID)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusBadRequest, "agent: wage_form_id names no wage-form")
			return
		}
		if err != nil {
			writeAppError(w, err)
			return
		}
		if err := purchase.CheckWageForm(wf); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	// Record the seller's value of labour-power at the moment of sale.
	purchase.SellerValueMinutes = seller.LabourPowerValueMinutes
	purchase.CapacityMinutesPerDay = seller.LabourPower.CapacityMinutesPerDay
	created, err := h.LabourPowerStore.CreatePurchase(r.Context(), purchase)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, newPurchaseResponse(created))
}

func (h *Handler) validatePurchaseParties(r *http.Request, sellerID, buyerID agent.AgentID) (agent.Worker, error) {
	seller, err := h.requireFreeLabourer(r, sellerID)
	if err != nil {
		return agent.Worker{}, err
	}
	if _, err := h.LabourPowerStore.GetCapitalist(r.Context(), buyerID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return agent.Worker{}, agent.ErrUnknownParty
		}
		return agent.Worker{}, err
	}
	return seller, nil
}

// writePartyError maps a contract-party failure to 400 and anything else
// (a store failure) to writeAppError, so a store failure is a 5xx rather
// than a validation error.
func writePartyError(w http.ResponseWriter, err error) {
	if errors.Is(err, agent.ErrNotFreeLabourer) || errors.Is(err, agent.ErrUnknownParty) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeAppError(w, err)
}

// requireFreeLabourer fetches the worker who sells labour-power and checks the
// double freedom of Ch. 6 §3–§4. An unknown worker is ErrUnknownParty.
func (h *Handler) requireFreeLabourer(r *http.Request, workerID agent.AgentID) (agent.Worker, error) {
	w, err := h.LabourPowerStore.GetWorker(r.Context(), workerID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return agent.Worker{}, agent.ErrUnknownParty
		}
		return agent.Worker{}, err
	}
	return w, agent.CheckFreeLabourer(w)
}

func (h *Handler) GetPurchase(w http.ResponseWriter, r *http.Request) {
	id := agent.PurchaseID(r.PathValue("id"))
	purchase, err := h.LabourPowerStore.GetPurchase(r.Context(), id)
	if err != nil {
		writeAppError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, newPurchaseResponse(purchase))
}

func (h *Handler) ListPurchases(w http.ResponseWriter, r *http.Request) {
	purchases, err := h.LabourPowerStore.ListPurchases(r.Context())
	if err != nil {
		writeAppError(w, err)
		return
	}
	items := make([]purchaseResponse, 0, len(purchases))
	for _, p := range purchases {
		items = append(items, newPurchaseResponse(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
