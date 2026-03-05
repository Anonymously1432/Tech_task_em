package usecase

import (
	"fmt"
	"tech_task_em/internal/domain"
	"time"
)

func (u *subscriptionUsecase) Update(id int, req *domain.UpdateSubscriptionRequest) (*domain.SubscriptionResponse, error) {
	u.logger.Info("Updating subscription", "id", id, "request", req)

	updates := make(map[string]interface{})

	if req.ServiceName != nil {
		updates["service_name"] = *req.ServiceName
	}

	if req.MonthlyPrice != nil {
		updates["monthly_price"] = *req.MonthlyPrice
	}

	if req.EndDate != nil {
		if *req.EndDate == "" {
			updates["end_date"] = nil
		} else {
			endDate, err := time.Parse("2006-01", *req.EndDate)
			if err != nil {
				u.logger.Error("Invalid end date", "error", err)
				return nil, fmt.Errorf("invalid end date format, expected YYYY-MM")
			}
			updates["end_date"] = endDate
		}
	}

	if err := u.repo.Update(id, updates); err != nil {
		u.logger.Error("Failed to update subscription", "error", err)
		return nil, err
	}

	return u.GetByID(id)
}
