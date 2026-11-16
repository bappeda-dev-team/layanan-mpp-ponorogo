// Package token generates opaque credentials. Authentication sessions are stored in PostgreSQL.
package token

import (
	"crypto/rand"
	"encoding/hex"
)

func Generate() (string, error) {
	return GenerateBytes(32)
}

func GenerateBytes(size int) (string, error) {
	b := make([]byte, size)
	_, err := rand.Read(b)
	return hex.EncodeToString(b), err
}
