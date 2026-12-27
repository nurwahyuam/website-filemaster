// Package database membuka koneksi MySQL (GORM) dan Redis.
package database

import (
	"context"
	"fmt"

	"github.com/filemaster/backend/internal/config"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(ctx context.Context, c config.DB) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(c.DSN(false)), &gorm.Config{
		Logger:      logger.Default.LogMode(logger.Silent),
		PrepareStmt: true,
	})
	if err != nil {
		return nil, fmt.Errorf("koneksi MySQL: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(c.MaxOpen)
	sqlDB.SetMaxIdleConns(c.MaxIdle)
	sqlDB.SetConnMaxLifetime(c.MaxLifetime)
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping MySQL: %w", err)
	}
	return db, nil
}

func OpenRedis(ctx context.Context, addr, password string) (*redis.Client, error) {
	r := redis.NewClient(&redis.Options{Addr: addr, Password: password})
	if err := r.Ping(ctx).Err(); err != nil {
		r.Close()
		return nil, fmt.Errorf("ping Redis: %w", err)
	}
	return r, nil
}
