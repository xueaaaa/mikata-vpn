package config

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/joho/godotenv"
)

func setupEnv(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, key := range requiredEnv {
		t.Setenv(key, "test")
	}
	t.Setenv(AdminTelegramID, "1234567890")
	for _, key := range []string{
		ServerReadHeaderTimeout, ServerReadTimeout, ServerWriteTimeout, ServerIdleTimeout,
		RemnawaveAPITokenUUID, TelegramNoticeTimes,
	} {
		t.Setenv(key, "")
	}
}

func TestLoad(t *testing.T) {
	setupEnv(t)
	t.Setenv(ServerReadTimeout, "3s")
	t.Setenv(TelegramNoticeTimes, "[24h, 30m]")
	t.Setenv(TelegramAcceptMessages, "true")
	t.Setenv(TelegramAcceptNewOrders, "true")
	t.Setenv(TelegramAcceptRenewals, "false")
	t.Setenv(AdminUsername, "admin")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.ReadTimeout != 3*time.Second || cfg.Server.IdleTimeout != time.Minute {
		t.Fatalf("unexpected timeouts: %+v", cfg.Server)
	}
	if cfg.DefaultAdmin.TelegramID != 1234567890 || cfg.DefaultAdmin.Username == nil || *cfg.DefaultAdmin.Username != "admin" {
		t.Fatalf("unexpected admin: %+v", cfg.DefaultAdmin)
	}
	if !slices.Equal(cfg.TelegramBot.NoticeTimes, []time.Duration{24 * time.Hour, 30 * time.Minute}) {
		t.Fatalf("unexpected notice times: %v", cfg.TelegramBot.NoticeTimes)
	}
}

func TestLoadInvalidEnv(t *testing.T) {
	setupEnv(t)
	for key, value := range map[string]string{
		PostgresDB:            "",
		AdminTelegramID:       "abc",
		ServerReadTimeout:     "10 seconds",
		RemnawaveAPITokenUUID: "invalid",
		TelegramNoticeTimes:   "[1h, 0s]",
	} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), key) {
				t.Fatalf("expected error for %s, got %v", key, err)
			}
		})
	}
}

func TestSaveRemnawaveToken(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".env", []byte("POSTGRES_DB=test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	id, err := uuid.Parse("0193a632-76c1-7fd0-88b6-6a065d759d53")
	if err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err = cfg.SaveRemnawaveToken("new-token", id); err != nil {
		t.Fatal(err)
	}
	env, err := godotenv.Read(".env")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Remnawave.APIToken != "new-token" || cfg.Remnawave.APITokenUUID != id {
		t.Fatal("token was not updated in config")
	}
	if env[PostgresDB] != "test" || env[RemnawaveAPIToken] != "new-token" || env[RemnawaveAPITokenUUID] != id.String() {
		t.Fatal("unexpected .env contents")
	}
}
