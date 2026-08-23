package handler

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"net/http"
	"stugo/internal/config"
	"stugo/internal/domain"
	"stugo/internal/service"
	"stugo/internal/session"
	"stugo/pkg/logger"
)

type AuthHandler struct {
	auth    *service.AuthService
	session *session.Session
	log     *logger.Logger
	config  *config.Config
}

func NewAuthHandler(auth *service.AuthService, session *session.Session, log *logger.Logger, config *config.Config) *AuthHandler {
	return &AuthHandler{
		auth:    auth,
		session: session,
		log:     log,
		config:  config,
	}
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	state, url, err := h.auth.GoogleLogin()

	if err != nil {
		h.log.Error(
			"GoogleLogin failed",
			zap.Error(err),
		)

		InternalError(c, domain.ErrUnknown, "Unknown error.", nil)
		return
	}

	c.SetCookie("oauthstate", *state, 600, "/", "", h.config.Session.Secure, true)
	c.Redirect(http.StatusTemporaryRedirect, *url)
}

func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	ctx := c.Request.Context()
	stateCookie, err := c.Cookie("oauthstate")

	if err != nil || stateCookie == "" {
		BadRequest(c, domain.ErrInvalidRequest, "Missing state cookie.", nil)
		return
	}

	if c.Query("state") != stateCookie {
		BadRequest(c, domain.ErrInvalidRequest, "Invalid state cookie.", nil)
		return
	}

	c.SetCookie("oauthstate", "", -1, "/", "", h.config.Session.Secure, true)

	if oauthErr := c.Query("error"); oauthErr != "" {
		h.log.Warn(
			"GoogleCallback rejected by google",
			zap.String("error", oauthErr),
		)

		BadRequest(c, domain.ErrInvalidRequest, "Google authorization failed.", nil)
		return
	}

	code := c.Query("code")

	if code == "" {
		BadRequest(c, domain.ErrInvalidRequest, "Missing code.", nil)
		return
	}

	guser, err := h.auth.GoogleCallback(ctx, code)

	if err != nil {
		h.log.Error(
			"GoogleCallback failed",
			zap.Error(err),
		)

		InternalError(c, domain.ErrUnknown, "Get google user failed.", nil)
		return
	}

	if !guser.VerifiedEmail {
		h.log.Warn(
			"GoogleCallback rejected unverified email",
			zap.String("email", guser.Email),
		)

		Unauthorized(c, domain.ErrUnauthorized, "Google email is not verified.", nil)
		return
	}

	user, err := h.auth.ValidateUser(ctx, guser.Email)

	if err != nil {
		h.log.Error(
			"GoogleCallback failed",
			zap.Error(err),
		)

		InternalError(c, domain.ErrUnknown, "Get user failed.", nil)
		return
	}

	if user == nil {
		h.log.Warn(
			"GoogleCallback rejected unknown user",
			zap.String("email", guser.Email),
		)

		Unauthorized(c, domain.ErrUnauthorized, "Invalid user.", nil)
		return
	}

	_, err = h.session.Create(c, user)

	if err != nil {
		h.log.Error(
			"login failed",
			zap.Error(err),
		)

		InternalError(c, domain.ErrUnknown, "Unknown error.", nil)
		return
	}

	OK(c, user, nil)
}
