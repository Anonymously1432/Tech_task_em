package handler

import (
	"tech_task_em/internal/usecase"
)

type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

type SubscriptionHandler struct {
	usecase usecase.SubscriptionUsecase
	logger  Logger
}

func NewSubscriptionHandler(usecase usecase.SubscriptionUsecase, logger Logger) *SubscriptionHandler {
	return &SubscriptionHandler{
		usecase: usecase,
		logger:  logger,
	}
}
