package domain

const (
	ErrNotFound       ErrorCode = "NOT_FOUND"
	ErrUnknown        ErrorCode = "UNKNOWN"
	ErrInvalidRequest ErrorCode = "INVALID_REQUEST"
	ErrUnauthorized   ErrorCode = "UNAUTHORIZED"
	ErrDuplicate      ErrorCode = "DUPLICATE"
)

type ErrorCode string

type Response struct {
	Data  any        `json:"data,omitempty"`
	Error *ErrorInfo `json:"error,omitempty"`
	Meta  *Meta      `json:"meta,omitempty"`
}

type ErrorInfo struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

type Meta struct {
	Total int    `json:"total,omitempty"`
	Page  int    `json:"page,omitempty"`
	Limit int    `json:"limit,omitempty"`
	Desc  string `json:"description,omitempty"`
}
