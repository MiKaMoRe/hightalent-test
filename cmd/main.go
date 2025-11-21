package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/MiKaMoRe/hightalent-test/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.NewConfig()
	log := setupLogger(cfg.Env)

	log.Info("Starting application...")

	dsn := fmt.Sprintf(`
		host=%s
		user=%s
		password=%s
		dbname=%s
		port=%s
		sslmode=disable`,
		cfg.DB.Host,
		cfg.DB.User,
		cfg.DB.Pass,
		cfg.DB.Db,
		cfg.DB.Port,
	)

	db, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{},
	)
	if err != nil {
		log.Error(
			"failed to connect database: ",
			slog.String("db", err.Error()),
		)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Error(
			"failed to get database instance: ",
			slog.String("db", err.Error()),
		)
	}

	fmt.Println(sqlDB)
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case config.EnvDev:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case config.EnvTest:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	case config.EnvProd:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}
