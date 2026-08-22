package handler

import (
	"database/sql"
	"errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"stugo/internal/domain"
	"stugo/internal/service"
	"stugo/pkg/db/mysql"
	"stugo/pkg/logger"
)

type UserHandler struct {
	users *service.UserService
	log   *logger.Logger
}

func NewUserHandler(users *service.UserService, log *logger.Logger) *UserHandler {
	return &UserHandler{
		users: users,
		log:   log,
	}
}

func (h *UserHandler) GetUserById(c *gin.Context) {
	userId := domain.UserId(c.Param("id"))

	user, err := h.users.GetUserById(c.Request.Context(), userId)

	if errors.Is(err, sql.ErrNoRows) {
		NotFound(c, domain.ErrNotFound, "User not found.", nil)
		return
	}

	if err != nil {
		h.log.Error(
			"GetUserById failed",
			zap.String("user_id", string(userId)),
			zap.Error(err),
		)

		InternalError(c, domain.ErrUnknown, "Unknown error.", nil)
		return
	}

	OK(c, user, nil)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var request domain.CreateUserRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		BadRequest(c, domain.ErrInvalidRequest, err.Error(), nil)
		return
	}

	err := h.users.CreateUser(c.Request.Context(), &request)

	if mysql.IsDuplicationError(err) {
		Conflict(c, domain.ErrDuplicate, "User already exists.", nil)
		return
	}

	if err != nil {
		h.log.Error(
			"CreateUser failed",
			zap.String("user_id", string(request.UserId)),
			zap.String("email", string(request.Email)),
			zap.Error(err),
		)

		InternalError(c, domain.ErrUnknown, "Unknown error.", nil)
		return
	}

	Created(c, nil, nil)
}
