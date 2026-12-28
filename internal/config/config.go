package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
	"uuid"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server       server
	Postgres     postgres
	DefaultAdmin defaultAdmin
	Remnawave    remnawave
	TelegramBot  telegramBot
	Platega      platega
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

type defaultAdmin struct {
	TelegramID int64
	Username   *string
}

type remnawave struct {
	AdminUsername string
	AdminPassword string
	URL           string
	APIToken      string
	APITokenUUID  uuid.UUID
}

type telegramBot struct {
	Addr        string
	Token       string
	WebhookAddr string
	Username    string
	NoticeTimes []time.Duration
}

type platega struct {
	MerchantID string
	Secret     string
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
		"ADMIN_TELEGRAM_ID",
		"ADMIN_USERNAME",
		"REMNAWAVE_ADMIN_USERNAME",
		"REMNAWAVE_ADMIN_PASSWORD",
		"REMNAWAVE_URL",
		"REMNAWAVE_API_TOKEN",
		"REMNAWAVE_API_TOKEN_UUID",
		"TELEGRAM_BOT_ADDRESS",
		"TELEGRAM_API_TOKEN",
		"TELEGRAM_WEBHOOK_ADDRESS",
		"TELEGRAM_NOTICE_TIMES",
		"TELEGRAM_BACKEND_API_TOKEN",
		"TELEGRAM_USERNAME",
		"SUB_PAGE_DOMAIN",
		"SUB_PAGE_API_TOKEN",
		"PLATEGA_MERCHANT_ID",
		"PLATEGA_SECRET",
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
	if _, ok := env["ADMIN_TELEGRAM_ID"]; !ok {
		return Config{}, errors.New("ADMIN_TELEGRAM_ID is required")
	}
	if _, ok := env["REMNAWAVE_ADMIN_USERNAME"]; !ok {
		return Config{}, errors.New("REMNAWAVE_ADMIN_USERNAME is required")
	}
	if _, ok := env["REMNAWAVE_ADMIN_PASSWORD"]; !ok {
		return Config{}, errors.New("REMNAWAVE_ADMIN_PASSWORD is required")
	}
	if _, ok := env["REMNAWAVE_URL"]; !ok {
		return Config{}, errors.New("REMNAWAVE_URL is required")
	}
	if _, ok := env["TELEGRAM_BOT_ADDRESS"]; !ok {
		return Config{}, errors.New("TELEGRAM_BOT_ADDRESS is required")
	}
	if _, ok := env["TELEGRAM_API_TOKEN"]; !ok {
		return Config{}, errors.New("TELEGRAM_API_TOKEN is required")
	}
	if _, ok := env["TELEGRAM_WEBHOOK_ADDRESS"]; !ok {
		return Config{}, errors.New("TELEGRAM_WEBHOOK_ADDRESS is required")
	}
	if _, ok := env["TELEGRAM_USERNAME"]; !ok {
		return Config{}, errors.New("TELEGRAM_USERNAME is required")
	}
	if _, ok := env["SUB_PAGE_DOMAIN"]; !ok {
		return Config{}, errors.New("SUB_PAGE_DOMAIN is required")
	}
	if _, ok := env["SUB_PAGE_API_TOKEN"]; !ok {
		return Config{}, errors.New("SUB_PAGE_API_TOKEN is required")
	}
	if _, ok := env["PLATEGA_MERCHANT_ID"]; !ok {
		return Config{}, errors.New("PLATEGA_MERCHANT_ID is required")
	}
	if _, ok := env["PLATEGA_SECRET"]; !ok {
		return Config{}, errors.New("PLATEGA_SECRET is required")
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

	aTID, err := strconv.ParseInt(env["ADMIN_TELEGRAM_ID"], 10, 64)
	if err != nil {
		return Config{}, err
	}

	var tokenID uuid.UUID
	if tokenIDString, ok := env["REMNAWAVE_API_TOKEN_UUID"]; ok {
		tokenID, err = uuid.Parse(tokenIDString)

		if err != nil {
			return Config{}, err
		}
	} else {
		tokenID = uuid.Nil()
	}

	var noticeTimes []time.Duration
	if raw, ok := env["TELEGRAM_NOTICE_TIMES"]; ok {
		if err := yaml.Unmarshal([]byte(raw), &noticeTimes); err != nil {
			return Config{}, fmt.Errorf("TELEGRAM_NOTICE_TIMES: %w", err)
		}
		for i, duration := range noticeTimes {
			if duration <= 0 {
				return Config{}, fmt.Errorf("TELEGRAM_NOTICE_TIMES[%d] must be positive", i)
			}
		}
	}

	aUsername, _ := env["ADMIN_USERNAME"]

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
		defaultAdmin{
			TelegramID: aTID,
			Username:   &aUsername,
		},
		remnawave{
			AdminUsername: env["REMNAWAVE_ADMIN_USERNAME"],
			AdminPassword: env["REMNAWAVE_ADMIN_PASSWORD"],
			URL:           env["REMNAWAVE_URL"],
			APIToken:      env["REMNAWAVE_API_TOKEN"],
			APITokenUUID:  tokenID,
		},
		telegramBot{
			Addr:        env["TELEGRAM_BOT_ADDRESS"],
			Token:       env["TELEGRAM_API_TOKEN"],
			WebhookAddr: env["TELEGRAM_WEBHOOK_ADDRESS"],
			Username:    env["TELEGRAM_USERNAME"],
			NoticeTimes: noticeTimes,
		},
		platega{
			MerchantID: env["PLATEGA_MERCHANT_ID"],
			Secret:     env["PLATEGA_SECRET"],
		},
	}, nil
}

func (c *Config) SaveRemnawaveToken(token string, id uuid.UUID) error {
	env, err := godotenv.Read(".env")
	if err != nil {
		return err
	}

	env["REMNAWAVE_API_TOKEN"] = token
	env["REMNAWAVE_API_TOKEN_UUID"] = id.String()

	if err := godotenv.Write(env, ".env"); err != nil {
		return err
	}

	c.Remnawave.APIToken = token
	c.Remnawave.APITokenUUID = id
	return nil
}
