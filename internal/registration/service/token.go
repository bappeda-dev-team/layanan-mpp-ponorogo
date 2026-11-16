package service

import (
	"mpp-be-consent/internal/platform/security/hashing"
	opaque "mpp-be-consent/internal/platform/security/token"
)

// Barcode tokens retain their existing 24-byte / 48-hex-character format.
func Token() string {
	value, err := opaque.GenerateBytes(24)
	if err != nil {
		panic(err)
	}
	return value
}
func Hash(value string) string { return hashing.Digest(value) }
