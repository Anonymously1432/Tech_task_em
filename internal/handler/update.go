package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"tech_task_em/internal/domain"
	"tech_task_em/internal/utils"
)

// Update @Summary Обновить подписку
// @Description Обновляет подписку по ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки"
// @Param subscription body domain.UpdateSubscriptionRequest true "Данные подписки"
// @Success 200 {object} domain.SubscriptionResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	idStr := pathParts[len(pathParts)-1]

	h.logger.Info("Handling update subscription request", "id", idStr)

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Error("Invalid ID format", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Invalid ID format"})
		return
	}

	var req domain.UpdateSubscriptionRequest
	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Invalid request body"})
		return
	}

	response, err := h.usecase.Update(id, &req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		if err.Error() == "subscription not found" {
			h.logger.Error("Subscription not found", "error", err)
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Subscription not found"})
			return
		}
		h.logger.Error("Failed to update subscription", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
