package repository

import (
	"fmt"
	"tech_task_em/internal/domain"
	"time"
)

func (r *subscriptionRepository) Create(sub *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (service_name, monthly_price, user_id, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	r.logger.Info("Creating subscription", "service", sub.ServiceName, "user", sub.UserID)

	var id int
	err := r.db.QueryRow(
		query,
		sub.ServiceName,
		sub.MonthlyPrice,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		time.Now(),
		time.Now(),
	).Scan(&id)

	if err != nil {
		r.logger.Error("Failed to create subscription", "error", err)
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	sub.ID = id
	return nil
}
