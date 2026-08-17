package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"stugo/internal/domain"
)

func OK(c *gin.Context, data any, meta *domain.Meta) {
	c.JSON(http.StatusOK, domain.Response{
		Data: data,
		Meta: meta,
	})
}

func Fail(c *gin.Context, status int, err *domain.ErrorInfo, meta *domain.Meta) {
	c.JSON(status, domain.Response{
		Error: err,
		Meta:  meta,
	})
}
