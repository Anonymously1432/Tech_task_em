package repository

import (
	"database/sql"
	"fmt"
	"tech_task_em/internal/domain"
)

func (r *subscriptionRepository) GetByID(id int) (*domain.Subscription, error) {
	query := `
		SELECT id, service_name, monthly_price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	r.logger.Info("Getting subscription by ID", "id", id)

	var sub domain.Subscription
	err := r.db.QueryRow(query, id).Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.MonthlyPrice,
		&sub.UserID,
		&sub.StartDate,
		&sub.EndDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("subscription not found")
	}
	if err != nil {
		r.logger.Error("Failed to get subscription", "error", err)
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	return &sub, nil
}
