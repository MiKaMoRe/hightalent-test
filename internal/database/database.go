package database

import (
	"fmt"
	"time"

	"github.com/MiKaMoRe/hightalent-test/internal/config"
	"github.com/MiKaMoRe/hightalent-test/internal/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type Database = gorm.DB

var DB *Database

func Connect(cfg *config.Config) error {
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

	gormLogLevel := gormlogger.Silent
	if cfg.LogLevel == config.LogLevelInfo {
		gormLogLevel = gormlogger.Info
	}

	db, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{
			Logger: gormlogger.Default.LogMode(gormLogLevel),
			NowFunc: func() time.Time {
				return time.Now().UTC()
			},
		},
	)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db
	logger.Info("Database connected successfully",
		"host", cfg.DB.Host,
		"database", cfg.DB.Db,
	)
	return nil
}

func Close() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}
