package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"tech_task_em/internal/utils"
)

// Delete @Summary Удалить подписку
// @Description Удаляет подписку по ID
// @Tags subscriptions
// @Param id path int true "ID подписки"
// @Success 204
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	idStr := pathParts[len(pathParts)-1]

	h.logger.Info("Handling delete subscription request", "id", idStr)

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Error("Invalid ID format", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Invalid ID format"})
		return
	}

	if err = h.usecase.Delete(id); err != nil {
		w.Header().Set("Content-Type", "application/json")
		if err.Error() == "subscription not found" {
			h.logger.Error("Subscription not found", "error", err)
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Subscription not found"})
			return
		}
		h.logger.Error("Failed to delete subscription", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Internal server error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
