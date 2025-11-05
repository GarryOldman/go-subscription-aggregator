package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "go-subscription-aggregator/docs" // swagger

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/rs/zerolog" // Blank import: используется косвенно через logger
	"github.com/rs/zerolog/log"
	"github.com/swaggo/http-swagger"

	"go-subscription-aggregator/internal/config"
	"go-subscription-aggregator/internal/db"
	h "go-subscription-aggregator/internal/http"
	"go-subscription-aggregator/internal/logger"
	"go-subscription-aggregator/internal/repository"
	"go-subscription-aggregator/internal/service"
)

// @title Subscription Aggregator API (Go)
// @version 1.0
// @description API для управления подписками на сервисы.
// @host localhost:8080
// @BasePath /
func main() {
	// Тестовый принт: показывает, что Go дошёл до загрузки конфига
	fmt.Println("App starting...")

	// Загрузка конфига
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	// Настройка логов
	lgr := logger.New(cfg.LogLevel)
	log.Logger = lgr

	// Инициализация БД
	d, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect DB")
	}
	defer d.Close() // Закроем при shutdown

	if err := d.Migrate(context.Background()); err != nil {
		log.Fatal().Err(err).Msg("Failed to migrate DB")
	}

	// Wiring: repo -> service -> handler
	repo := repository.NewSubscriptionRepository(d.DB)
	svc := service.NewSubscriptionService(repo)
	handler := h.NewHandler(lgr, svc)

	// Роутер с middleware
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Монтируем роуты из router.go (возвращает http.Handler)
	r.Mount("/", h.Routes(handler))

	// Swagger UI
	r.Mount("/swagger", httpSwagger.WrapHandler)

	// Сервер
	port := fmt.Sprintf("%d", cfg.Port)
	addr := cfg.Host + ":" + port

	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запуск сервера в горутине
	go func() {
		log.Info().
			Str("addr", addr).
			Str("title", cfg.Title).
			Str("version", cfg.Version).
			Msg("Starting server")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info().Msg("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exiting")
}
