// Package hashing contains non-password SHA-256 and keyed HMAC operations.
package hashing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

func Digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
func MAC(key []byte, value string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(value))
	return h.Sum(nil)
}
