package alert

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"polarisdata/pkg/api"
)

type AlertHandler struct {
	svc *AlertService
}

func NewAlertHandler(svc *AlertService) *AlertHandler {
	return &AlertHandler{svc: svc}
}

func (h *AlertHandler) HandleCreateAlertRule(w http.ResponseWriter, r *http.Request) {
	var req CreateAlertRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}
	rule, err := h.svc.CreateAlertRule(r.Context(), req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusCreated, api.OK(rule))
}

func (h *AlertHandler) HandleGetAlertRules(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	pag := api.ParsePagination(r)
	result, err := h.svc.GetAlertRules(r.Context(), clusterID, pag.Page, pag.PageSize)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(result))
}

func (h *AlertHandler) HandleUpdateAlertRule(w http.ResponseWriter, r *http.Request) {
	ruleID := chi.URLParam(r, "ruleID")
	var req UpdateAlertRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}
	rule, err := h.svc.UpdateAlertRule(r.Context(), ruleID, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(rule))
}

func (h *AlertHandler) HandleDeleteAlertRule(w http.ResponseWriter, r *http.Request) {
	ruleID := chi.URLParam(r, "ruleID")
	if err := h.svc.DeleteAlertRule(r.Context(), ruleID); err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"message": "rule deleted"}))
}

func (h *AlertHandler) HandleGetAlertHistory(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	pag := api.ParsePagination(r)
	result, err := h.svc.GetAlertHistory(r.Context(), clusterID, pag.Page, pag.PageSize)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(result))
}

func (h *AlertHandler) HandleAcknowledgeAlert(w http.ResponseWriter, r *http.Request) {
	alertID := chi.URLParam(r, "alertID")
	var req struct {
		AckedBy string `json:"acked_by"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}
	if err := h.svc.AcknowledgeAlert(r.Context(), alertID, req.AckedBy); err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"message": "alert acknowledged"}))
}

func (h *AlertHandler) HandleSilenceAlert(w http.ResponseWriter, r *http.Request) {
	alertID := chi.URLParam(r, "alertID")
	var req struct {
		Duration string `json:"duration"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}
	if err := h.svc.SilenceAlert(r.Context(), alertID, req.Duration); err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"message": "alert silenced"}))
}

func (h *AlertHandler) HandleCreateAlertChannel(w http.ResponseWriter, r *http.Request) {
	var req CreateAlertChannelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}
	channel, err := h.svc.CreateAlertChannel(r.Context(), req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusCreated, api.OK(channel))
}

func (h *AlertHandler) HandleGetAlertChannels(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	channels, err := h.svc.GetAlertChannels(r.Context(), clusterID)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(channels))
}

func (h *AlertHandler) HandleTestAlertChannel(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channelID")
	if err := h.svc.TestAlertChannel(r.Context(), channelID); err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"message": "channel test passed"}))
}

func (h *AlertHandler) HandleCorrelationAlert(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	triggered, err := h.svc.CorrelationAlertEngine(r.Context(), clusterID)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(triggered))
}