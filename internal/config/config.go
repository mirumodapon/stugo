package config

import (
	"github.com/spf13/viper"
)

func Load[T any](path string) (T, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.AutomaticEnv()

	var zero T

	if err := v.ReadInConfig(); err != nil {
		return zero, err
	}

	var cfg T

	if err := v.Unmarshal(&cfg); err != nil {
		return zero, err
	}

	return cfg, nil
}
