package usecase

import (
	"fmt"
	"tech_task_em/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (u *subscriptionUsecase) Create(req *domain.CreateSubscriptionRequest) (*domain.SubscriptionResponse, error) {
	u.logger.Info("Creating subscription", "request", req)

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		u.logger.Error("Invalid user ID", "error", err)
		return nil, fmt.Errorf("invalid user ID format")
	}

	startDate, err := time.Parse("2006-01", req.StartDate)
	if err != nil {
		u.logger.Error("Invalid start date", "error", err)
		return nil, fmt.Errorf("invalid start date format, expected YYYY-MM")
	}

	subscription := &domain.Subscription{
		ServiceName:  req.ServiceName,
		MonthlyPrice: req.MonthlyPrice,
		UserID:       userID,
		StartDate:    startDate,
	}

	if req.EndDate != nil && *req.EndDate != "" {
		endDate, err := time.Parse("2006-01", *req.EndDate)
		if err != nil {
			u.logger.Error("Invalid end date", "error", err)
			return nil, fmt.Errorf("invalid end date format, expected YYYY-MM")
		}
		subscription.EndDate = &endDate
	}

	if err := u.repo.Create(subscription); err != nil {
		u.logger.Error("Failed to create subscription", "error", err)
		return nil, err
	}

	response := subscription.ToResponse()
	return &response, nil
}
