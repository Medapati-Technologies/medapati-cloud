package services

import (
	"crypto/rand"
	"fmt"
)

func randomSuffix() string {
	b := make([]byte, 4)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}