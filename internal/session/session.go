package session

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/valkey-io/valkey-go"
	"net/http"
	"stugo/internal/config"
	"stugo/pkg/utils/random"
	"time"
)

type Session struct {
	vk         valkey.Client
	cookieName string
	sameSite   http.SameSite
	secret     string
	maxAge     int
	secure     bool
	httpOnly   bool
}

func NewSession(vk valkey.Client, cfg config.SessionConfig) *Session {
	s := &Session{
		vk:         vk,
		secret:     cfg.Secret,
		maxAge:     cfg.MaxAge,
		secure:     cfg.Secure,
		httpOnly:   cfg.HttpOnly,
		cookieName: cfg.CookieName,
	}

	switch cfg.SameSite {
	case "strict":
		s.sameSite = http.SameSiteStrictMode
	case "none":
		s.sameSite = http.SameSiteNoneMode
	default:
		s.sameSite = http.SameSiteLaxMode
	}

	return s
}

func (s *Session) Create(c *gin.Context, data any) (string, error) {
	id, err := random.GenerateID(32)

	if err != nil {
		return "", err
	}

	dataStr, err := json.Marshal(data)

	if err != nil {
		return "", err
	}

	key := formatKey(id)
	ctx := c.Request.Context()
	ttl := time.Duration(s.maxAge) * time.Second

	if err := s.vk.Do(ctx, s.vk.B().Set().Key(key).Value(string(dataStr)).Ex(ttl).Build()).Error(); err != nil {
		return "", err
	}

	c.SetSameSite(s.sameSite)
	c.SetCookie(s.cookieName, id, s.maxAge, "/", "", s.secure, s.httpOnly)

	return id, nil
}

func (s *Session) Get(c *gin.Context, dest any) error {
	id, err := c.Cookie(s.cookieName)
	if err != nil {
		return err
	}

	key := formatKey(id)
	ctx := c.Request.Context()

	result, err := s.vk.Do(ctx, s.vk.B().Get().Key(key).Build()).ToString()
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(result), dest)
}

func (s *Session) Destroy(c *gin.Context) error {
	id, err := c.Cookie(s.cookieName)

	if err != nil {
		return err
	}

	key := formatKey(id)
	ctx := c.Request.Context()

	if err := s.vk.Do(ctx, s.vk.B().Del().Key(key).Build()).Error(); err != nil {
		return err
	}

	c.SetCookie(s.cookieName, "", -1, "/", "", s.secure, s.httpOnly)

	return nil
}

func formatKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}
