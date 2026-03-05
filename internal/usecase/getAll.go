package usecase

import "tech_task_em/internal/domain"

func (u *subscriptionUsecase) GetAll() ([]domain.SubscriptionResponse, error) {
	u.logger.Info("Getting all subscriptions")

	subscriptions, err := u.repo.GetAll()
	if err != nil {
		u.logger.Error("Failed to get subscriptions", "error", err)
		return nil, err
	}

	var responses []domain.SubscriptionResponse
	for _, sub := range subscriptions {
		responses = append(responses, sub.ToResponse())
	}

	return responses, nil
}
