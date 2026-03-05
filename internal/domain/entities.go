package domain

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID           int        `json:"id"`
	ServiceName  string     `json:"service_name"`
	MonthlyPrice float64    `json:"monthly_price"`
	UserID       uuid.UUID  `json:"user_id"`
	StartDate    time.Time  `json:"start_date"`
	EndDate      *time.Time `json:"end_date,omitempty"`
	CreatedAt    time.Time  `json:"-"`
	UpdatedAt    time.Time  `json:"-"`
}

type CreateSubscriptionRequest struct {
	ServiceName  string  `json:"service_name"`
	MonthlyPrice float64 `json:"monthly_price"`
	UserID       string  `json:"user_id"`
	StartDate    string  `json:"start_date"`
	EndDate      *string `json:"end_date"`
}

type UpdateSubscriptionRequest struct {
	ServiceName  *string  `json:"service_name,omitempty"`
	MonthlyPrice *float64 `json:"monthly_price,omitempty"`
	EndDate      *string  `json:"end_date,omitempty"`
}

type SubscriptionResponse struct {
	ID           int     `json:"id"`
	ServiceName  string  `json:"service_name"`
	MonthlyPrice float64 `json:"monthly_price"`
	UserID       string  `json:"user_id"`
	StartDate    string  `json:"start_date"`
	EndDate      *string `json:"end_date,omitempty"`
}

type TotalCostRequest struct {
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	UserID      *string `json:"user_id,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
}

type TotalCostResponse struct {
	TotalCost float64 `json:"total_cost"`
}

func (s *Subscription) ToResponse() SubscriptionResponse {
	resp := SubscriptionResponse{
		ID:           s.ID,
		ServiceName:  s.ServiceName,
		MonthlyPrice: s.MonthlyPrice,
		UserID:       s.UserID.String(),
		StartDate:    s.StartDate.Format("2006-01"),
	}

	if s.EndDate != nil {
		endDateStr := s.EndDate.Format("2006-01")
		resp.EndDate = &endDateStr
	}

	return resp
}
