package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"tech_task_em/internal/domain"
	"tech_task_em/internal/utils"
)

// Create @Summary Создать подписку
// @Description Создаёт новую подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body domain.CreateSubscriptionRequest true "Данные подписки"
// @Success 201 {object} domain.SubscriptionResponse
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("Handling create subscription request")

	var req domain.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Invalid request body"})
		return
	}

	if req.ServiceName == "" || req.MonthlyPrice <= 0 || req.UserID == "" || req.StartDate == "" {
		h.logger.Error("Invalid request", "error", errors.New("Missing required fields"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "One or more required parameters are missed"})
		return
	}

	response, err := h.usecase.Create(&req)
	if err != nil {
		h.logger.Error("Failed to create subscription", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
