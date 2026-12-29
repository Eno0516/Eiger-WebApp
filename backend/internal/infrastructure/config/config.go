package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Env                  string `mapstructure:"ENV"`
	Port                 string `mapstructure:"PORT"`
	DatabaseURL          string `mapstructure:"DATABASE_URL"`
	RedisURL             string `mapstructure:"REDIS_URL"`
	LogLevel             string `mapstructure:"LOG_LEVEL"`
	LineChannelID        string `mapstructure:"LINE_CHANNEL_ID"`
	JWTSecretKey         string `mapstructure:"JWT_SECRET_KEY"`
	GoogleServiceAccount string `mapstructure:"GOOGLE_SERVICE_ACCOUNT"`
	SignupSpreadsheetID  string `mapstructure:"SIGNUP_SPREADSHEET_ID"`
	// LINE Messaging API（通知・Webhook）。未設定なら、通知は送らず Webhook も受け付けない。
	LineMessagingAccessToken   string `mapstructure:"LINE_MESSAGING_CHANNEL_ACCESS_TOKEN"`
	LineMessagingChannelSecret string `mapstructure:"LINE_MESSAGING_CHANNEL_SECRET"`
	// フロントエンドの公開 URL(例: https://app.example.com)。LINE グループへ送るイベントの告知の、リンクに使う。未設定なら、告知は送らない。
	AppBaseURL string `mapstructure:"APP_BASE_URL"`
}

func Load() (*Config, error) {
	viper.AutomaticEnv()

	// viper.Unmarshal は、デフォルト値や BindEnv で登録したキーしか環境変数から読まない。
	// AutomaticEnv だけでは構造体のフィールドに入らないため、キーを明示的に登録する。
	for _, key := range []string{
		"DATABASE_URL",
		"REDIS_URL",
		"LINE_CHANNEL_ID",
		"JWT_SECRET_KEY",
		"GOOGLE_SERVICE_ACCOUNT",
		"SIGNUP_SPREADSHEET_ID",
		"LINE_MESSAGING_CHANNEL_ACCESS_TOKEN",
		"LINE_MESSAGING_CHANNEL_SECRET",
		"APP_BASE_URL",
	} {
		if err := viper.BindEnv(key); err != nil {
			return nil, err
		}
	}

	viper.SetDefault("ENV", "development")
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("LOG_LEVEL", "info")

	cfg := &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
