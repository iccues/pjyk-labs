package config

import (
	"github.com/spf13/viper"
)

type DatabaseConfig struct {
	DSN string `mapstructure:"dsn"`
}

type Config struct {
	Database DatabaseConfig `mapstructure:"database"`
}

var cfg *Config

func Load(searchPaths ...string) error {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")

	for _, p := range searchPaths {
		v.AddConfigPath(p)
	}

	if err := v.ReadInConfig(); err != nil {
		return err
	}

	cfg = &Config{}
	return v.Unmarshal(cfg)
}

func Get() *Config {
	return cfg
}
