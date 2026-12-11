package config_test

import (
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/infrastructure/config"
)

func TestLoad_環境変数から設定を読む(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@db:5432/app")
	t.Setenv("PORT", "9000")
	t.Setenv("REDIS_URL", "redis://cache:6379")
	t.Setenv("JWT_SECRET_KEY", "secret")
	t.Setenv("LINE_CHANNEL_ID", "line-1")
	t.Setenv("GOOGLE_SERVICE_ACCOUNT", "sa")
	t.Setenv("SIGNUP_SPREADSHEET_ID", "sheet-1")

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseURL != "postgres://u:p@db:5432/app" {
		t.Errorf("DATABASE_URL を読めるはず: %q", cfg.DatabaseURL)
	}
	if cfg.Port != "9000" {
		t.Errorf("PORT を読めるはず: %q", cfg.Port)
	}
	if cfg.RedisURL != "redis://cache:6379" || cfg.JWTSecretKey != "secret" || cfg.LineChannelID != "line-1" ||
		cfg.GoogleServiceAccount != "sa" || cfg.SignupSpreadsheetID != "sheet-1" {
		t.Errorf("全てのキーを環境変数から読めるはず: %+v", cfg)
	}
}

func TestLoad_未指定ならデフォルト(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.Env != "development" || cfg.LogLevel != "info" {
		t.Errorf("デフォルト値のはず: %+v", cfg)
	}
}
