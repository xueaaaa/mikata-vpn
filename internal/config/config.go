package config

import (
	"errors"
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
	if err != nil {
		return Config{}, err
	}

	var env map[string]string
	env, err = godotenv.Read()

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
