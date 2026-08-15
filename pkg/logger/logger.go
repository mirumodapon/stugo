package logger

import (
	"go.uber.org/zap"
)

type Logger struct {
	*zap.Logger
}

func NewLogger(mode string) (*Logger, error) {
	var (
		l   *zap.Logger
		err error
	)

	switch mode {
	case "release", "production":
		l, err = zap.NewProduction()
	default:
		l, err = zap.NewDevelopment()
	}

	return &Logger{l}, err
}
