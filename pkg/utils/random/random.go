package random

import (
	"crypto/rand"
	"encoding/base64"
)

func GenerateID(size int) (string, error) {
	b := make([]byte, size)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return  base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(b), nil
}
