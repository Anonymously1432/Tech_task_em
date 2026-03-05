package handler

import (
	"encoding/json"
	"net/http"
	"tech_task_em/internal/utils"
)

// GetAll @Summary Получить все подписки
// @Description Возвращает список всех подписок
// @Tags subscriptions
// @Produce json
// @Success 200 {array} domain.SubscriptionResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /api/v1/subscriptions [get]
func (h *SubscriptionHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("Handling get all subscriptions request")

	responses, err := h.usecase.GetAll()
	if err != nil {
		h.logger.Error("Failed to get subscriptions", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Internal server error"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}
