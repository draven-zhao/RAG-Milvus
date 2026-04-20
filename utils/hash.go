package utils

import (
	"crypto/sha256"
	"fmt"
)

func Hash(text string) string {
	h := sha256.Sum256([]byte(text))
	return fmt.Sprintf("%x", h)
}
