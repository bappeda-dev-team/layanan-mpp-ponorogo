package service

import (
	"crypto/rand"
	"mpp-be-consent/internal/platform/security/hashing"
	opaque "mpp-be-consent/internal/platform/security/token"
	"strings"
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

const (
	manualLetters  = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	manualDigits   = "23456789"
	manualAlphabet = manualLetters + manualDigits
)

func newManualCode() (string, error) {
	for {
		var code [8]byte
		if _, err := rand.Read(code[:]); err != nil {
			return "", err
		}
		for i, n := range code {
			code[i] = manualAlphabet[int(n)%len(manualAlphabet)]
		}
		if candidate := string(code[:]); validManualCode(candidate) {
			return candidate, nil
		}
	}
}

func validManualCode(code string) bool {
	return len(code) == 8 && strings.Trim(code, manualAlphabet) == "" &&
		strings.ContainsAny(code, manualLetters) && strings.ContainsAny(code, manualDigits)
}
