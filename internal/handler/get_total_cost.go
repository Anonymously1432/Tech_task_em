package handler

import (
	"encoding/json"
	"net/http"
	"tech_task_em/internal/domain"
	"tech_task_em/internal/utils"
)

// GetTotalCost @Summary Получить общую стоимость подписок
// @Description Вычисляет общую стоимость подписок за указанный период
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param period body domain.TotalCostRequest true "Период для расчета"
// @Success 200 {object} domain.TotalCostResponse
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/subscriptions/total-cost [post]
func (h *SubscriptionHandler) GetTotalCost(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("Handling get total cost request")

	var req domain.TotalCostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Invalid request body"})
		return
	}

	if req.StartDate == "" || req.EndDate == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: "Start date and end date are required"})
		return
	}

	response, err := h.usecase.GetTotalCost(&req)
	if err != nil {
		h.logger.Error("Failed to calculate total cost", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(utils.ErrorResponse{Message: err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
