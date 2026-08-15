package config

import (
	flag "github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func Load() (*Config, error) {
	parseFlags()

	configPath, _ := flag.CommandLine.GetString("config")

	v := viper.New()
	v.SetConfigFile(configPath)
	v.AutomaticEnv()

	if err := v.BindPFlags(flag.CommandLine); err != nil {
		return nil, err
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	cfg := new(Config)

	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
