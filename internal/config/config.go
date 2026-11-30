package config

import (
	"errors"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   server
	Postgres postgres
}

type server struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

type postgres struct {
	User     string
	Password string
	DB       string
}

func Load() (Config, error) {
	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}

	env := make(map[string]string)
	for _, key := range []string{
		"SERVER_ADDRESS",
		"SERVER_READ_HEADER_TIMEOUT",
		"SERVER_READ_TIMEOUT",
		"SERVER_WRITE_TIMEOUT",
		"SERVER_IDLE_TIMEOUT",
		"POSTGRES_USER",
		"POSTGRES_PASSWORD",
		"POSTGRES_DB",
	} {
		if value, ok := os.LookupEnv(key); ok && value != "" {
			env[key] = value
		}
	}

	if _, ok := env["SERVER_ADDRESS"]; !ok {
		return Config{}, errors.New("SERVER_ADDRESS is required")
	}
	if _, ok := env["SERVER_READ_HEADER_TIMEOUT"]; !ok {
		env["SERVER_READ_HEADER_TIMEOUT"] = "5s"
	}
	if _, ok := env["SERVER_READ_TIMEOUT"]; !ok {
		env["SERVER_READ_TIMEOUT"] = "10s"
	}
	if _, ok := env["SERVER_WRITE_TIMEOUT"]; !ok {
		env["SERVER_WRITE_TIMEOUT"] = "10s"
	}
	if _, ok := env["SERVER_IDLE_TIMEOUT"]; !ok {
		env["SERVER_IDLE_TIMEOUT"] = "60s"
	}
	if _, ok := env["POSTGRES_USER"]; !ok {
		return Config{}, errors.New("POSTGRES_USER is required")
	}
	if _, ok := env["POSTGRES_PASSWORD"]; !ok {
		return Config{}, errors.New("POSTGRES_PASSWORD is required")
	}
	if _, ok := env["POSTGRES_DB"]; !ok {
		return Config{}, errors.New("POSTGRES_DB is required")
	}

	rhTimeout, err := time.ParseDuration(env["SERVER_READ_HEADER_TIMEOUT"])
	if err != nil {
		return Config{}, err
	}

	rTimeout, err := time.ParseDuration(env["SERVER_READ_TIMEOUT"])
	if err != nil {
		return Config{}, err
	}

	wTimeout, err := time.ParseDuration(env["SERVER_WRITE_TIMEOUT"])
	if err != nil {
		return Config{}, err
	}

	iTimeout, err := time.ParseDuration(env["SERVER_IDLE_TIMEOUT"])
	if err != nil {
		return Config{}, err
	}

	return Config{
		server{
			Addr:              env["SERVER_ADDRESS"],
			ReadHeaderTimeout: rhTimeout,
			ReadTimeout:       rTimeout,
			WriteTimeout:      wTimeout,
			IdleTimeout:       iTimeout,
		},
		postgres{
			User:     env["POSTGRES_USER"],
			Password: env["POSTGRES_PASSWORD"],
			DB:       env["POSTGRES_DB"],
		},
	}, nil
}
