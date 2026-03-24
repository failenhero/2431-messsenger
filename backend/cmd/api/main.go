package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/2431-messenger/backend/internal/attachment"
	"github.com/2431-messenger/backend/internal/auth"
	"github.com/2431-messenger/backend/internal/conversation"
	"github.com/2431-messenger/backend/internal/device"
	"github.com/2431-messenger/backend/internal/keys"
	"github.com/2431-messenger/backend/internal/user"
	"github.com/2431-messenger/backend/pkg/config"
	"github.com/2431-messenger/backend/pkg/database"
	"github.com/2431-messenger/backend/pkg/middleware"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// MinIO
	minioClient, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: false,
	})
	if err != nil {
		slog.Error("failed to connect to MinIO", "error", err)
		os.Exit(1)
	}

	attachmentService := attachment.NewService(minioClient, pool)
	if err := attachmentService.EnsureBucket(context.Background()); err != nil {
		slog.Error("failed to ensure attachment bucket", "error", err)
		os.Exit(1)
	}
	attachmentHandler := attachment.NewHandler(attachmentService)

	// Conversations
	convRepo := conversation.NewPostgresRepository(pool)
	convHandler := conversation.NewHandler(convRepo)

	// Auth
	authRepo := auth.NewPostgresRepository(pool)
	authService := auth.NewService(authRepo, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService)

	// Users
	userRepo := user.NewPostgresRepository(pool)
	userHandler := user.NewHandler(userRepo)

	// Devices
	deviceRepo := device.NewPostgresRepository(pool)
	deviceHandler := device.NewHandler(deviceRepo)

	// Keys
	keysRepo := keys.NewPostgresRepository(pool)
	keysHandler := keys.NewHandler(keysRepo)

	r := chi.NewRouter()
	r.Use(middleware.Logging())

	// Auth routes (public)
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.Refresh)

		// Protected
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(cfg.JWTSecret))
			r.Post("/logout", authHandler.Logout)
		})
	})

	r.Route("/api/v1/users", func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		r.Get("/me", userHandler.GetMe)
		r.Patch("/me", userHandler.UpdateMe)
		r.Get("/search", userHandler.SearchByEmail)
		r.Get("/{id}", userHandler.GetByID)
	})

	r.Route("/api/v1/devices", func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		r.Post("/", deviceHandler.Register)
		r.Delete("/{id}", deviceHandler.Delete)
		r.Put("/{id}/push-token", deviceHandler.UpdatePushToken)
	})

	r.Route("/api/v1/keys", func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		r.Post("/bundle", keysHandler.UploadBundle)
		r.Get("/bundle/{userId}", keysHandler.FetchBundle)
		r.Post("/prekeys", keysHandler.ReplenishPrekeys)
	})

	r.Route("/api/v1/attachments", func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		r.Post("/upload-url", attachmentHandler.GetUploadURL)
		r.Get("/{id}/download-url", attachmentHandler.GetDownloadURL)
	})

	r.Route("/api/v1/conversations", func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))
		r.Post("/", convHandler.Create)
		r.Get("/", convHandler.List)
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		slog.Info("shutting down server...")
		srv.Shutdown(shutdownCtx)
	}()

	slog.Info("starting API server", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
