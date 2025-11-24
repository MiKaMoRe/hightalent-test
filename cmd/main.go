package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MiKaMoRe/hightalent-test/internal/app"
	"github.com/MiKaMoRe/hightalent-test/internal/config"
	"github.com/MiKaMoRe/hightalent-test/internal/database"
	"github.com/MiKaMoRe/hightalent-test/internal/logger"
	"github.com/MiKaMoRe/hightalent-test/internal/router"
	"github.com/MiKaMoRe/hightalent-test/pkg/response"
)

func main() {
	cfg := config.NewConfig()

	logger.MustInit(cfg.Env)
	logger.Info("Starting application...")

	if err := database.Connect(cfg); err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := database.Close(); err != nil {
			logger.Error("Error closing database connection", "error", err)
		}
	}()

	mux := http.NewServeMux()
	r := router.NewRouter(mux)
	c := app.NewContainer(database.DB)

	setupRouting(r, c)

	handler := router.TrailingSlashMiddleware(mux)
	handler = response.NotFoundMiddleware(handler)
	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: handler,
	}

	go func() {
		logger.Info("Server starting on " + cfg.AppPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server error", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}

	logger.Info("Server exited gracefully")
}

func setupRouting(r *router.Router, c *app.Container) {
	route := router.NewRoute()
	route.AddRoute("/questions", func(pattern string, route *router.Route) {
		r.GET(pattern, c.QuestionHandler.GetAll)
		r.POST(pattern, c.QuestionHandler.CreateQuestion)

		route.AddRoute("/{id}", func(pattern string, route *router.Route) {
			r.GET(pattern, c.QuestionHandler.Get)
			r.DELETE(pattern, c.QuestionHandler.DeleteQuestion)

			route.AddRoute("/answers", func(pattern string, route *router.Route) {
				r.POST(pattern, c.AnswerHandler.CreateAnswer)
			})
		})
	})

	route.AddRoute("/answers/{id}", func(pattern string, route *router.Route) {
		r.GET(pattern, c.AnswerHandler.Get)
		r.DELETE(pattern, c.AnswerHandler.DeleteAnswer)
	})

	route.AddRoute("/users", func(pattern string, route *router.Route) {
		r.POST(pattern, c.UserHandler.CreateUser)
	})
}
