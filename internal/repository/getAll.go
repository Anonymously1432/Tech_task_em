package repository

import (
	"fmt"
	"tech_task_em/internal/domain"
)

func (r *subscriptionRepository) GetAll() ([]domain.Subscription, error) {
	query := `
		SELECT id, service_name, monthly_price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		ORDER BY id DESC
	`

	r.logger.Info("Getting all subscriptions")

	rows, err := r.db.Query(query)
	if err != nil {
		r.logger.Error("Failed to get subscriptions", "error", err)
		return nil, fmt.Errorf("failed to get subscriptions: %w", err)
	}
	defer rows.Close()

	var subscriptions []domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		err = rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.MonthlyPrice,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			r.logger.Error("Failed to scan subscription", "error", err)
			continue
		}
		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, nil
}
