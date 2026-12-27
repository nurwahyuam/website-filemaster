// Package config membaca konfigurasi dari environment (dan .env bila ada).
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type Config struct {
	Env, Port, CORSOrigin    string
	DB                       DB
	RedisAddr, RedisPassword string
}

type DB struct {
	Host, Port, Name, User, Password string
	MaxOpen, MaxIdle                 int
	MaxLifetime                      time.Duration
}

// DSN menyusun DSN memakai formatter driver agar karakter khusus di password aman.
func (d DB) DSN(multiStatements bool) string {
	c := mysql.NewConfig()
	c.Net, c.Addr = "tcp", net.JoinHostPort(d.Host, d.Port)
	c.User, c.Passwd, c.DBName = d.User, d.Password, d.Name
	c.ParseTime, c.Loc = true, time.UTC
	c.MultiStatements = multiStatements // hanya untuk migrasi
	c.Timeout = 5 * time.Second
	c.Params = map[string]string{"time_zone": "'+00:00'"}
	return c.FormatDSN()
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("membaca .env: %w", err)
	}
	open, err1 := strconv.Atoi(get("DB_MAX_OPEN_CONNS", "25"))
	idle, err2 := strconv.Atoi(get("DB_MAX_IDLE_CONNS", "10"))
	life, err3 := time.ParseDuration(get("DB_CONN_MAX_LIFETIME", "30m"))
	if err := errors.Join(err1, err2, err3); err != nil {
		return Config{}, fmt.Errorf("konfigurasi pool database: %w", err)
	}
	c := Config{
		Env:        get("APP_ENV", "development"),
		Port:       get("APP_PORT", "8080"),
		CORSOrigin: get("CORS_ORIGIN", "http://localhost:5173"),
		DB: DB{
			Host: get("DB_HOST", "127.0.0.1"), Port: get("DB_PORT", "3306"),
			Name: get("DB_NAME", "filemaster_db"), User: get("DB_USER", "filemaster"),
			Password: os.Getenv("DB_PASSWORD"),
			MaxOpen:  open, MaxIdle: idle, MaxLifetime: life,
		},
		RedisAddr:     get("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
	}
	// Password kosong (bawaan XAMPP) hanya boleh untuk development di komputer sendiri.
	local := c.DB.Host == "127.0.0.1" || c.DB.Host == "localhost"
	if c.DB.Password == "" && !(c.Env == "development" && local) {
		return c, errors.New("DB_PASSWORD wajib diisi di luar development lokal")
	}
	return c, nil
}
