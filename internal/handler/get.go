package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"tech_task_em/internal/utils"
)

// GetByID @Summary Получить подписку по ID
// @Description Возвращает подписку по ID
// @Tags subscriptions
// @Produce json
// @Param id path int true "ID подписки"
// @Success 200 {object} domain.SubscriptionResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	idStr := pathParts[len(pathParts)-1]

	h.logger.Info("Handling get subscription request", "id", idStr)

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Error("Invalid ID format", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Invalid ID format"})
		return
	}

	response, err := h.usecase.GetByID(id)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		if err.Error() == "subscription not found" {
			h.logger.Error("Subscription not found", "error", err)
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Subscription not found"})
			return
		}
		h.logger.Error("Failed to get subscription", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Internal server error"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
