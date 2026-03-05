package usecase

import (
	"tech_task_em/internal/domain"
	"tech_task_em/internal/repository"
)

type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

type SubscriptionUsecase interface {
	Create(req *domain.CreateSubscriptionRequest) (*domain.SubscriptionResponse, error)
	GetByID(id int) (*domain.SubscriptionResponse, error)
	GetAll() ([]domain.SubscriptionResponse, error)
	Update(id int, req *domain.UpdateSubscriptionRequest) (*domain.SubscriptionResponse, error)
	Delete(id int) error
	GetTotalCost(req *domain.TotalCostRequest) (*domain.TotalCostResponse, error)
}

type subscriptionUsecase struct {
	repo   repository.SubscriptionRepository
	logger Logger
}

func NewSubscriptionUsecase(repo repository.SubscriptionRepository, logger Logger) SubscriptionUsecase {
	return &subscriptionUsecase{
		repo:   repo,
		logger: logger,
	}
}
