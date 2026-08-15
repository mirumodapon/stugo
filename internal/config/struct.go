package config

type Config struct {
	Mode string `mapstructure:"mode"`
	Port int    `mapstructure:"port"`
}
