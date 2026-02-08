package redis

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

const (
	defaultPort    = 6379
	defaultDB      = 0
	defaultTimeout = 5 * time.Second
)

// Config captures Redis connection settings.
type Config struct {
	Host         string
	Port         int
	Password     string
	DB           int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// Addr returns the host:port address for the Redis server.
func (c Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// LoadConfig reads Redis settings from the environment.
func LoadConfig() (Config, error) {
	host := strings.TrimSpace(os.Getenv("REDIS_HOST"))
	if host == "" {
		return Config{}, errors.New("REDIS_HOST environment variable is not set")
	}

	port := defaultPort
	portStr := strings.TrimSpace(os.Getenv("REDIS_PORT"))
	if portStr != "" {
		parsed, err := strconv.Atoi(portStr)
		if err != nil || parsed <= 0 {
			return Config{}, fmt.Errorf("invalid REDIS_PORT: %s", portStr)
		}
		port = parsed
	}

	password := os.Getenv("REDIS_PASSWORD")

	return Config{
		Host:         host,
		Port:         port,
		Password:     password,
		DB:           defaultDB,
		DialTimeout:  defaultTimeout,
		ReadTimeout:  defaultTimeout,
		WriteTimeout: defaultTimeout,
	}, nil
}

var client *goredis.Client

// Init connects to Redis and stores the global client.
func Init() {
	cfg, err := LoadConfig()
	if err != nil {
		log4v.WithError(err).Fatal("Redis initialization failed")
	}
	InitWithConfig(cfg)
}

// InitWithConfig connects to Redis using an explicit config.
func InitWithConfig(cfg Config) {
	client = goredis.NewClient(&goredis.Options{
		Addr:         cfg.Addr(),
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	ctx, cancel := context.WithTimeout(context.Background(), cfg.DialTimeout)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		log4v.WithError(err).Fatal("Failed to connect to Redis")
	}

	log4v.Info("Redis connected successfully")
}

// GetClient returns the initialized Redis client.
func GetClient() *goredis.Client {
	return client
}

// Close closes the Redis client connection.
func Close() error {
	if client != nil {
		return client.Close()
	}
	return nil
}

// IsConnected checks whether Redis responds to a ping.
func IsConnected(ctx context.Context) bool {
	if client == nil {
		return false
	}
	if err := client.Ping(ctx).Err(); err != nil {
		return false
	}
	return true
}
