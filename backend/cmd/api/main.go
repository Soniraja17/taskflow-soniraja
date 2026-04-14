package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/Soniraja17/taskflow-soniraja/backend/internal/config"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/handler"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/middleware"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/repository"
	"github.com/Soniraja17/taskflow-soniraja/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config load failed", "error", err)
		os.Exit(1)
	}

	db, err := sqlx.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		logger.Error("db open failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	for i := 0; i < 10; i++ {
		if err := db.Ping(); err == nil {
			break
		}
		logger.Info("waiting for db", "attempt", i+1)
		time.Sleep(2 * time.Second)
	}
	if err := db.Ping(); err != nil {
		logger.Error("db unreachable", "error", err)
		os.Exit(1)
	}

	userRepo    := repository.NewUserRepository(db)
	projectRepo := repository.NewProjectRepository(db)
	taskRepo    := repository.NewTaskRepository(db)

	authSvc    := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.BCryptCost)
	projectSvc := service.NewProjectService(projectRepo)
	taskSvc    := service.NewTaskService(taskRepo, projectRepo)

	authH    := handler.NewAuthHandler(authSvc)
	projectH := handler.NewProjectHandler(projectSvc, taskRepo)
	taskH    := handler.NewTaskHandler(taskSvc)

	r := chi.NewRouter()
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))
	r.Use(middleware.Logger())

	r.Post("/auth/register", authH.Register)
	r.Post("/auth/login",    authH.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(cfg.JWTSecret))

		r.Get("/projects",         projectH.List)
		r.Post("/projects",        projectH.Create)
		r.Get("/projects/{id}",    projectH.GetByID)
		r.Patch("/projects/{id}",  projectH.Update)
		r.Delete("/projects/{id}", projectH.Delete)

		r.Get("/projects/{id}/tasks",  taskH.List)
		r.Post("/projects/{id}/tasks", taskH.Create)
		r.Patch("/tasks/{id}",         taskH.Update)
		r.Delete("/tasks/{id}",        taskH.Delete)
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	done := make(chan struct{})
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
		<-quit
		logger.Info("shutdown signal received")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
		close(done)
	}()

	logger.Info("server starting", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
	<-done
	logger.Info("server stopped cleanly")
}
