package handler

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"stugo/internal/domain"
)

func OK(c *gin.Context, data any, meta *domain.Meta) {
	c.JSON(http.StatusOK, domain.Response{
		Data: data,
		Meta: meta,
	})
}

func Created(c *gin.Context, data any, meta *domain.Meta) {
	c.JSON(http.StatusCreated, domain.Response{
		Data: data,
		Meta: meta,
	})
}

func Fail(c *gin.Context, status int, errInfo *domain.ErrorInfo, meta *domain.Meta) {
	c.JSON(status, domain.Response{
		Error: errInfo,
		Meta:  meta,
	})
}

func BadRequest(c *gin.Context, code domain.ErrorCode, msg string, meta *domain.Meta) {
	Fail(c, http.StatusBadRequest, &domain.ErrorInfo{Code: code, Message: msg}, meta)
}

func Unauthorized(c *gin.Context, code domain.ErrorCode, msg string, meta *domain.Meta) {
	Fail(c, http.StatusUnauthorized, &domain.ErrorInfo{Code: code, Message: msg}, meta)
}

func NotFound(c *gin.Context, code domain.ErrorCode, msg string, meta *domain.Meta) {
	Fail(c, http.StatusNotFound, &domain.ErrorInfo{Code: code, Message: msg}, meta)
}

func Conflict(c *gin.Context, code domain.ErrorCode, msg string, meta *domain.Meta) {
	Fail(c, http.StatusConflict, &domain.ErrorInfo{Code: code, Message: msg}, meta)
}

func InternalError(c *gin.Context, code domain.ErrorCode, msg string, meta *domain.Meta) {
	Fail(c, http.StatusInternalServerError, &domain.ErrorInfo{Code: code, Message: msg}, meta)
}
