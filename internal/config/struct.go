package config

type Config struct {
	Mode           string       `mapstructure:"mode"`
	Port           int          `mapstructure:"port"`
	TrustedProxies []string     `mapstructure:"trusted_proxies"`
	CorsOrigins    []string     `mapstructure:"cors_origins"`
	DB             DBConfig     `mapstructure:"db"`
	Valkey         ValkeyConfig `mapstructure:"valkey"`
}

type ValkeyConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
}

type DBConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
}
