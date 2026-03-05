package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	_ "tech_task_em/docs"
	"time"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"

	"tech_task_em/db"
	"tech_task_em/internal/config"
	"tech_task_em/internal/handler"
	"tech_task_em/internal/logger"
	"tech_task_em/internal/repository"
	"tech_task_em/internal/usecase"
)

// @title Tech Task API
// @version 1.0
// @description API для управления подписками
// @host localhost:8080
// @BasePath /
func main() {
	cfg, log, subscriptionHandler := initApp()
	server := initServer(cfg, log, subscriptionHandler)
	runServer(server, log)
}

func initApp() (*config.Config, logger.Logger, *handler.SubscriptionHandler) {
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.NewDefault()

	dbConn, err := db.NewPostgresConnection(cfg.GetDSN())
	if err != nil {
		log.Error("Не удалось подключиться к бд", "error", err)
		os.Exit(1)
	}

	log.Info("Успешный коннект к бд")

	subscriptionRepo := repository.NewSubscriptionRepository(dbConn, log)
	subscriptionUsecase := usecase.NewSubscriptionUsecase(subscriptionRepo, log)
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionUsecase, log)

	return cfg, log, subscriptionHandler
}

func initServer(cfg *config.Config, log logger.Logger, subscriptionHandler *handler.SubscriptionHandler) *http.Server {
	r := setupRoutes(subscriptionHandler)

	handlerWithLogging := loggingMiddleware(r, log)

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      handlerWithLogging,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server
}

func setupRoutes(subscriptionHandler *handler.SubscriptionHandler) chi.Router {
	r := chi.NewRouter()

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	r.Route("/api/v1/subscriptions", func(r chi.Router) {
		r.Post("/", subscriptionHandler.Create)
		r.Get("/", subscriptionHandler.GetAll)
		r.Post("/total-cost", subscriptionHandler.GetTotalCost)

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", subscriptionHandler.GetByID)
			r.Put("/", subscriptionHandler.Update)
			r.Delete("/", subscriptionHandler.Delete)
		})
	})

	return r
}

func loggingMiddleware(next http.Handler, log logger.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.WithFields(logger.Fields{
			"method": r.Method,
			"path":   r.URL.Path,
			"ip":     r.RemoteAddr,
		}).Info("Incoming request")

		next.ServeHTTP(w, r)
	})
}

func runServer(server *http.Server, log logger.Logger) {
	go func() {
		log.Info("Server starting", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	log.Info("Server exited")
}
