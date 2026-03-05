package repository

import (
	"database/sql"
	"time"

	"tech_task_em/internal/domain"

	"github.com/google/uuid"
)

type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

type SubscriptionRepository interface {
	Create(sub *domain.Subscription) error
	GetByID(id int) (*domain.Subscription, error)
	GetAll() ([]domain.Subscription, error)
	Update(id int, updates map[string]interface{}) error
	Delete(id int) error
	GetTotalCost(startDate, endDate time.Time, userID *uuid.UUID, serviceName *string) (float64, error)
}

type subscriptionRepository struct {
	db     *sql.DB
	logger Logger
}

func NewSubscriptionRepository(db *sql.DB, logger Logger) SubscriptionRepository {
	return &subscriptionRepository{
		db:     db,
		logger: logger,
	}
}
