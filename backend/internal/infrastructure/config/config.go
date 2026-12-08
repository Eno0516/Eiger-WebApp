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
}

func Load() (*Config, error) {
	viper.AutomaticEnv()

	viper.SetDefault("ENV", "development")
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("LOG_LEVEL", "info")
	// 既定値のないキーは、SetDefault か BindEnv をしないと、環境変数があっても Unmarshal に反映されない。
	// Config にキーを足したら、ここにも足すこと(config_test が全キーを確認する)。
	for _, key := range []string{
		"DATABASE_URL", "REDIS_URL", "LINE_CHANNEL_ID", "JWT_SECRET_KEY",
		"GOOGLE_SERVICE_ACCOUNT", "SIGNUP_SPREADSHEET_ID",
	} {
		if err := viper.BindEnv(key); err != nil {
			return nil, err
		}
	}

	cfg := &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
