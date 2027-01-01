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

const (
	ServerAddress           string = "SERVER_ADDRESS"
	ServerReadHeaderTimeout string = "SERVER_READ_HEADER_TIMEOUT"
	ServerReadTimeout       string = "SERVER_READ_TIMEOUT"
	ServerWriteTimeout      string = "SERVER_WRITE_TIMEOUT"
	ServerIdleTimeout       string = "SERVER_IDLE_TIMEOUT"

	PostgresUser     string = "POSTGRES_USER"
	PostgresPassword string = "POSTGRES_PASSWORD"
	PostgresDB       string = "POSTGRES_DB"

	AdminTelegramID string = "ADMIN_TELEGRAM_ID"
	AdminUsername   string = "ADMIN_USERNAME"

	RemnawaveAdminUsername string = "REMNAWAVE_ADMIN_USERNAME"
	RemnawaveAdminPassword string = "REMNAWAVE_ADMIN_PASSWORD"
	RemnawaveURL           string = "REMNAWAVE_URL"
	RemnawaveAPIToken      string = "REMNAWAVE_API_TOKEN"
	RemnawaveAPITokenUUID  string = "REMNAWAVE_API_TOKEN_UUID"

	TelegramBotAddress      string = "TELEGRAM_BOT_ADDRESS"
	TelegramAPIToken        string = "TELEGRAM_API_TOKEN"
	TelegramWebhookAddress  string = "TELEGRAM_WEBHOOK_ADDRESS"
	TelegramNoticeTimes     string = "TELEGRAM_NOTICE_TIMES"
	TelegramBackendAPIToken string = "TELEGRAM_BACKEND_API_TOKEN"
	TelegramUsername        string = "TELEGRAM_USERNAME"
	TelegramAcceptMessages  string = "TELEGRAM_ACCEPT_MESSAGES"
	TelegramAcceptNewOrders string = "TELEGRAM_ACCEPT_NEW_ORDERS"
	TelegramAcceptRenewals  string = "TELEGRAM_ACCEPT_RENEWALS"

	TelegramAdminBotAddress     string = "TELEGRAM_ADMIN_BOT_ADDRESS"
	TelegramAdminAPIToken       string = "TELEGRAM_ADMIN_API_TOKEN"
	TelegramAdminWebhookAddress string = "TELEGRAM_ADMIN_WEBHOOK_ADDRESS"

	SubPageDomain   string = "SUB_PAGE_DOMAIN"
	SubPageAPIToken string = "SUB_PAGE_API_TOKEN"

	PlategaMerchantID string = "PLATEGA_MERCHANT_ID"
	PlategaSecret     string = "PLATEGA_SECRET"

	YookassaShopID    string = "YOOKASSA_SHOP_ID"
	YookassaSecretKey string = "YOOKASSA_SECRET_KEY"
)

type Config struct {
	Server           server
	Postgres         postgres
	DefaultAdmin     defaultAdmin
	Remnawave        remnawave
	TelegramBot      telegramBot
	TelegramAdminBot telegramBot
	Platega          platega
	Yookassa         yookassa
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
	Addr            string
	Token           string
	WebhookAddr     string
	Username        string
	NoticeTimes     []time.Duration
	AcceptMessages  bool
	AcceptNewOrders bool
	AcceptRenewals  bool
}

type platega struct {
	MerchantID string
	Secret     string
}

type yookassa struct {
	ShopID    string
	SecretKey string
}

var requiredEnv = []string{
	ServerAddress,
	PostgresUser,
	PostgresPassword,
	PostgresDB,
	AdminTelegramID,
	RemnawaveAdminUsername,
	RemnawaveAdminPassword,
	RemnawaveURL,
	TelegramBotAddress,
	TelegramAPIToken,
	TelegramWebhookAddress,
	TelegramUsername,
	TelegramAcceptMessages,
	TelegramAcceptNewOrders,
	TelegramAcceptRenewals,
	SubPageDomain,
	SubPageAPIToken,
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}

	for _, key := range requiredEnv {
		if os.Getenv(key) == "" {
			return Config{}, fmt.Errorf("%s is required", key)
		}
	}

	readHeaderTimeout, err := getDuration(ServerReadHeaderTimeout, 5*time.Second)
	if err != nil {
		return Config{}, err
	}
	readTimeout, err := getDuration(ServerReadTimeout, 10*time.Second)
	if err != nil {
		return Config{}, err
	}
	writeTimeout, err := getDuration(ServerWriteTimeout, 10*time.Second)
	if err != nil {
		return Config{}, err
	}
	idleTimeout, err := getDuration(ServerIdleTimeout, time.Minute)
	if err != nil {
		return Config{}, err
	}

	adminID, err := getInt64(AdminTelegramID)
	if err != nil {
		return Config{}, err
	}
	tokenID, err := getUUID(RemnawaveAPITokenUUID)
	if err != nil {
		return Config{}, err
	}
	noticeTimes, err := getNoticeTimes()
	if err != nil {
		return Config{}, err
	}
	acceptMessages, err := getBool(TelegramAcceptMessages)
	if err != nil {
		return Config{}, err
	}
	acceptNewSubs, err := getBool(TelegramAcceptNewOrders)
	if err != nil {
		return Config{}, err
	}
	acceptRenewals, err := getBool(TelegramAcceptRenewals)
	if err != nil {
		return Config{}, err
	}

	adminUsername := os.Getenv(AdminUsername)

	return Config{
		Server: server{
			Addr:              os.Getenv(ServerAddress),
			ReadHeaderTimeout: readHeaderTimeout,
			ReadTimeout:       readTimeout,
			WriteTimeout:      writeTimeout,
			IdleTimeout:       idleTimeout,
		},
		Postgres: postgres{
			User:     os.Getenv(PostgresUser),
			Password: os.Getenv(PostgresPassword),
			DB:       os.Getenv(PostgresDB),
		},
		DefaultAdmin: defaultAdmin{
			TelegramID: adminID,
			Username:   &adminUsername,
		},
		Remnawave: remnawave{
			AdminUsername: os.Getenv(RemnawaveAdminUsername),
			AdminPassword: os.Getenv(RemnawaveAdminPassword),
			URL:           os.Getenv(RemnawaveURL),
			APIToken:      os.Getenv(RemnawaveAPIToken),
			APITokenUUID:  tokenID,
		},
		TelegramBot: telegramBot{
			Addr:            os.Getenv(TelegramBotAddress),
			Token:           os.Getenv(TelegramAPIToken),
			WebhookAddr:     os.Getenv(TelegramWebhookAddress),
			Username:        os.Getenv(TelegramUsername),
			NoticeTimes:     noticeTimes,
			AcceptMessages:  acceptMessages,
			AcceptNewOrders: acceptNewSubs,
			AcceptRenewals:  acceptRenewals,
		},
		TelegramAdminBot: telegramBot{
			Addr:        os.Getenv(TelegramAdminBotAddress),
			Token:       os.Getenv(TelegramAdminAPIToken),
			WebhookAddr: os.Getenv(TelegramAdminWebhookAddress),
		},
		Platega: platega{
			MerchantID: os.Getenv(PlategaMerchantID),
			Secret:     os.Getenv(PlategaSecret),
		},
		Yookassa: yookassa{
			ShopID:    os.Getenv(YookassaShopID),
			SecretKey: os.Getenv(YookassaSecretKey),
		},
	}, nil
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return d, nil
}

func getInt64(key string) (int64, error) {
	value, err := strconv.ParseInt(os.Getenv(key), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return value, nil
}

func getBool(key string) (bool, error) {
	value, err := strconv.ParseBool(os.Getenv(key))
	if err != nil {
		return false, fmt.Errorf("%s: %w", key, err)
	}
	return value, nil
}

func getUUID(key string) (uuid.UUID, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return uuid.Nil(), nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("%s: %w", key, err)
	}
	return id, nil
}

func getNoticeTimes() ([]time.Duration, error) {
	raw := os.Getenv(TelegramNoticeTimes)
	if raw == "" {
		return nil, nil
	}
	var times []time.Duration
	if err := yaml.Unmarshal([]byte(raw), &times); err != nil {
		return nil, fmt.Errorf("%s: %w", TelegramNoticeTimes, err)
	}
	for i, d := range times {
		if d <= 0 {
			return nil, fmt.Errorf("%s[%d] must be positive", TelegramNoticeTimes, i)
		}
	}
	return times, nil
}

func (c *Config) SaveRemnawaveToken(token string, id uuid.UUID) error {
	env, err := godotenv.Read(".env")
	if err != nil {
		return err
	}

	env[RemnawaveAPIToken] = token
	env[RemnawaveAPITokenUUID] = id.String()

	if err := godotenv.Write(env, ".env"); err != nil {
		return err
	}

	c.Remnawave.APIToken = token
	c.Remnawave.APITokenUUID = id
	return nil
}
