package config

import (
	"errors"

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
	// 開発用: true なら LINE ID トークンの検証をモックにする（ENV=development のときだけ許可）。
	DevLineAuthMock bool `mapstructure:"DEV_LINE_AUTH_MOCK"`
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
		"DEV_LINE_AUTH_MOCK",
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

	if cfg.DevLineAuthMock && cfg.Env != "development" {
		return nil, errors.New("DEV_LINE_AUTH_MOCK は ENV=development のときだけ有効にできます")
	}

	return cfg, nil
}
