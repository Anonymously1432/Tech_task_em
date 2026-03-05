package repository

import "fmt"

func (r *subscriptionRepository) Delete(id int) error {
	query := "DELETE FROM subscriptions WHERE id = $1"

	r.logger.Info("Deleting subscription", "id", id)

	result, err := r.db.Exec(query, id)
	if err != nil {
		r.logger.Error("Failed to delete subscription", "error", err)
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("subscription not found")
	}

	return nil
}
