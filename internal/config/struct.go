package config

type Config struct {
	Mode           string        `mapstructure:"mode"`
	Port           int           `mapstructure:"port"`
	TrustedProxies []string      `mapstructure:"trusted_proxies"`
	CorsOrigins    []string      `mapstructure:"cors_origins"`
	Session        SessionConfig `mapstructure:"session"`
	DB             DBConfig      `mapstructure:"db"`
	Valkey         ValkeyConfig  `mapstructure:"valkey"`
	GoogleOauth    GoogleOauth   `mapstructure:"google_oauth"`
}

type SessionConfig struct {
	Secret     string `mapstructure:"secret"`
	MaxAge     int    `mapstructure:"max_age"`
	Secure     bool   `mapstructure:"secure"`
	HttpOnly   bool   `mapstructure:"http_only"`
	SameSite   string `mapstructure:"same_site"`
	CookieName string `mapstructure:"cookie_name"`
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

type GoogleOauth struct {
	ClientID     string   `mapstructure:"client_id"`
	ClientSecret string   `mapstructure:"client_secret"`
	RedirectURI  string   `mapstructure:"redirect_uri"`
	Scope        []string `mapstructure:"scope"`
}
