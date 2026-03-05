package usecase

import (
	"fmt"
	"tech_task_em/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (u *subscriptionUsecase) GetTotalCost(req *domain.TotalCostRequest) (*domain.TotalCostResponse, error) {
	u.logger.Info("Calculating total cost", "request", req)

	startDate, err := time.Parse("2006-01", req.StartDate)
	if err != nil {
		u.logger.Error("Invalid start date", "error", err)
		return nil, fmt.Errorf("invalid start date format, expected YYYY-MM")
	}

	endDate, err := time.Parse("2006-01", req.EndDate)
	if err != nil {
		u.logger.Error("Invalid end date", "error", err)
		return nil, fmt.Errorf("invalid end date format, expected YYYY-MM")
	}

	if endDate.Before(startDate) {
		return nil, fmt.Errorf("end date cannot be before start date")
	}

	var userID *uuid.UUID
	if req.UserID != nil && *req.UserID != "" {
		parsed, err := uuid.Parse(*req.UserID)
		if err != nil {
			u.logger.Error("Invalid user ID", "error", err)
			return nil, fmt.Errorf("invalid user ID format")
		}
		userID = &parsed
	}

	total, err := u.repo.GetTotalCost(startDate, endDate, userID, req.ServiceName)
	if err != nil {
		u.logger.Error("Failed to calculate total cost", "error", err)
		return nil, err
	}

	return &domain.TotalCostResponse{TotalCost: total}, nil
}
