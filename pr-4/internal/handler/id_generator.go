package handler

import (
	"crypto/rand"
	"fmt"
)

func generateID() string {
	buf := make([]byte, 4)
	rand.Read(buf)
	return fmt.Sprintf("dev-%x", buf)
}
