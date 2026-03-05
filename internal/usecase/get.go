package usecase

import "tech_task_em/internal/domain"

func (u *subscriptionUsecase) GetByID(id int) (*domain.SubscriptionResponse, error) {
	u.logger.Info("Getting subscription", "id", id)

	subscription, err := u.repo.GetByID(id)
	if err != nil {
		u.logger.Error("Failed to get subscription", "error", err)
		return nil, err
	}

	response := subscription.ToResponse()
	return &response, nil
}
