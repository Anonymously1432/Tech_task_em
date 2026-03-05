package repository

import (
	"fmt"
	"time"
)

func (r *subscriptionRepository) Update(id int, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	query := "UPDATE subscriptions SET updated_at = $2"
	args := []interface{}{id, time.Now()}
	paramIndex := 3

	for field, value := range updates {
		query += fmt.Sprintf(", %s = $%d", field, paramIndex)
		args = append(args, value)
		paramIndex++
	}

	query += " WHERE id = $1"

	r.logger.Info("Updating subscription", "id", id, "updates", updates)

	result, err := r.db.Exec(query, args...)
	if err != nil {
		r.logger.Error("Failed to update subscription", "error", err)
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("subscription not found")
	}

	return nil
}
