package repository

import (
	"fmt"
	"tech_task_em/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (r *subscriptionRepository) GetTotalCost(startDate, endDate time.Time, userID *uuid.UUID, serviceName *string) (float64, error) {
	query := `
		SELECT id, service_name, monthly_price, user_id, start_date, end_date
		FROM subscriptions
		WHERE start_date <= $1 AND (end_date IS NULL OR end_date >= $2)
	`

	args := []interface{}{endDate, startDate}
	paramIndex := 3

	if userID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", paramIndex)
		args = append(args, *userID)
		paramIndex++
	}

	if serviceName != nil && *serviceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", paramIndex)
		args = append(args, *serviceName)
	}

	r.logger.Info("Calculating total cost",
		"start_date", startDate,
		"end_date", endDate,
		"user_id", userID,
		"service_name", serviceName)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		r.logger.Error("Failed to get subscriptions for cost calculation", "error", err)
		return 0, fmt.Errorf("failed to get subscriptions: %w", err)
	}
	defer rows.Close()

	var totalCost float64
	for rows.Next() {
		var sub domain.Subscription
		err = rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.MonthlyPrice,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
		)
		if err != nil {
			r.logger.Error("Failed to scan subscription", "error", err)
			continue
		}

		subStart := sub.StartDate
		subEnd := endDate
		if sub.EndDate != nil && sub.EndDate.Before(endDate) {
			subEnd = *sub.EndDate
		}

		months := monthsBetween(subStart, subEnd, startDate)
		totalCost += sub.MonthlyPrice * float64(months)
	}

	return totalCost, nil
}

func monthsBetween(start, end, periodStart time.Time) int {
	if end.Before(periodStart) {
		return 0
	}

	actualStart := start
	if periodStart.After(start) {
		actualStart = periodStart
	}

	years := end.Year() - actualStart.Year()
	months := int(end.Month()) - int(actualStart.Month())
	totalMonths := years*12 + months + 1

	if totalMonths < 0 {
		return 0
	}
	return totalMonths
}
