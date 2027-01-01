package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Host        string
	Port        string
	DatabaseURL string
	GinMode     string
}

func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, c.Port)
}

func Load() (Config, error) {
	loadDotEnv()

	cfg := Config{
		Host:        envOrDefault("API_HOST", "0.0.0.0"),
		Port:        envOrDefault("API_PORT", "8080"),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		GinMode:     envOrDefault("GIN_MODE", "release"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid API_PORT %q", cfg.Port)
	}

	switch cfg.GinMode {
	case "debug", "release", "test":
	default:
		return Config{}, fmt.Errorf("invalid GIN_MODE %q (expected debug, release, or test)", cfg.GinMode)
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

// loadDotEnv 在本地开发时尝试加载仓库根目录 .env；容器/生产环境直接使用进程环境变量。
func loadDotEnv() {
	candidates := []string{
		".env",
		filepath.Join("..", "..", ".env"),
		filepath.Join("..", "..", "..", ".env"),
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			_ = godotenv.Load(candidate)
			return
		}
	}
}
