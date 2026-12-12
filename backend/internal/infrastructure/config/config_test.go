package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/internal/infrastructure/config"
)

func TestLoad(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("環境変数から接続先やシークレットを読み込める", func(t *testing.T) {
			// Arrange
			t.Setenv("DATABASE_URL", "postgres://user:pass@example.com/db?sslmode=require")
			t.Setenv("REDIS_URL", "redis://redis:6379")
			t.Setenv("LINE_CHANNEL_ID", "1234567890")
			t.Setenv("JWT_SECRET_KEY", "secret")
			t.Setenv("GOOGLE_SERVICE_ACCOUNT", "credentials")
			t.Setenv("SIGNUP_SPREADSHEET_ID", "sheet-id")
			t.Setenv("LINE_MESSAGING_CHANNEL_ACCESS_TOKEN", "msg-token")
			t.Setenv("LINE_MESSAGING_CHANNEL_SECRET", "msg-secret")

			// Act
			cfg, err := config.Load()

			// Assert
			require.NoError(t, err)
			assert.Equal(t, "postgres://user:pass@example.com/db?sslmode=require", cfg.DatabaseURL)
			assert.Equal(t, "redis://redis:6379", cfg.RedisURL)
			assert.Equal(t, "1234567890", cfg.LineChannelID)
			assert.Equal(t, "secret", cfg.JWTSecretKey)
			assert.Equal(t, "credentials", cfg.GoogleServiceAccount)
			assert.Equal(t, "sheet-id", cfg.SignupSpreadsheetID)
			assert.Equal(t, "msg-token", cfg.LineMessagingAccessToken)
			assert.Equal(t, "msg-secret", cfg.LineMessagingChannelSecret)
		})

		t.Run("ENV と PORT と LOG_LEVEL は未設定ならデフォルト値になる", func(t *testing.T) {
			// Arrange
			t.Setenv("ENV", "")
			t.Setenv("PORT", "")
			t.Setenv("LOG_LEVEL", "")

			// Act
			cfg, err := config.Load()

			// Assert
			require.NoError(t, err)
			assert.Equal(t, "development", cfg.Env)
			assert.Equal(t, "8080", cfg.Port)
			assert.Equal(t, "info", cfg.LogLevel)
		})
	})
}
