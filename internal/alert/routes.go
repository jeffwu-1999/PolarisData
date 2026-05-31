package alert

import (
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *AlertHandler) {
	r.Route("/api/v1/alerts", func(sub chi.Router) {
		sub.Post("/rules", h.HandleCreateAlertRule)
		sub.Get("/rules/{clusterID}", h.HandleGetAlertRules)
		sub.Put("/rules/{ruleID}", h.HandleUpdateAlertRule)
		sub.Delete("/rules/{ruleID}", h.HandleDeleteAlertRule)
		sub.Get("/history/{clusterID}", h.HandleGetAlertHistory)
		sub.Post("/history/{alertID}/ack", h.HandleAcknowledgeAlert)
		sub.Post("/history/{alertID}/silence", h.HandleSilenceAlert)
		sub.Post("/channels", h.HandleCreateAlertChannel)
		sub.Get("/channels/{clusterID}", h.HandleGetAlertChannels)
		sub.Post("/channels/{channelID}/test", h.HandleTestAlertChannel)
		sub.Post("/correlation/{clusterID}", h.HandleCorrelationAlert)
	})
}