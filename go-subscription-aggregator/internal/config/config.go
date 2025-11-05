package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
)

type AppConfig struct {
	Host        string `mapstructure:"host"`
	Port        int    `mapstructure:"port"`
	LogLevel    string `mapstructure:"log_level"`
	Title       string `mapstructure:"title"`
	Version     string `mapstructure:"version"`
	DatabaseURL string `mapstructure:"-"`
}

func Load() (*AppConfig, error) {
	// Загрузка .env (если файл существует)
	if err := gotenv.Load(); err != nil {
		// Игнорируем, если .env не найден (не ошибка)
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("failed to load .env: %w", err)
		}
	}

	v := viper.New()
	v.SetConfigType("yaml")
	v.SetDefault("app.host", "0.0.0.0")
	v.SetDefault("app.port", 8080)
	v.SetDefault("app.log_level", "info")
	v.SetDefault("app.title", "Subscription Aggregator API (Go)")
	v.SetDefault("app.version", "1.0.0")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if p := v.GetString("CONFIG_YAML_PATH"); p != "" {
		v.SetConfigFile(p)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
	}

	cfg := &AppConfig{}
	if err := v.Sub("app").Unmarshal(&cfg); err != nil {
		return nil, err
	}
	cfg.DatabaseURL = v.GetString("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}
