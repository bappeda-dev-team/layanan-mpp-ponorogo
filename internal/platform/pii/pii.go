// Package pii protects employee identifiers at rest. Keys never enter SQL.
package pii

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"mpp-be-consent/internal/platform/security/encryption"
	"mpp-be-consent/internal/platform/security/hashing"
	"os"
	"strings"
)

type Protector struct {
	phone   *encryption.Cipher
	email   *encryption.Cipher
	cipher  *encryption.Cipher
	hashKey []byte
}

func Load() (*Protector, error) { return New(os.Getenv("PII_MASTER_KEY")) }
func New(encoded string) (*Protector, error) {
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != 32 {
		return nil, errors.New("PII_MASTER_KEY must be a base64-encoded 32-byte key")
	}
	derive := func(label string) []byte { return hashing.MAC(key, label) }
	c, err := encryption.New(derive("mpp/nip/encryption/v1"))
	if err != nil {
		return nil, err
	}
	phone, err := encryption.New(derive("mpp/user-phone/encryption/v1"))
	if err != nil {
		return nil, err
	}
	email, err := encryption.New(derive("mpp/employee-email/encryption/v1"))
	if err != nil {
		return nil, err
	}
	return &Protector{cipher: c, phone: phone, email: email, hashKey: derive("mpp/identifier/hash/v1")}, nil
}

func (p *Protector) Hash(kind, value string) string {
	return "h1:" + hex.EncodeToString(hashing.MAC(p.hashKey, kind+"\x00"+strings.ToLower(strings.TrimSpace(value))))
}
func (p *Protector) Encrypt(id, value string) (string, error) {
	b, err := p.cipher.Seal([]byte(value), []byte("nip:"+id))
	if err != nil {
		return "", err
	}
	return "enc1:" + base64.StdEncoding.EncodeToString(b), nil
}

func (p *Protector) Decrypt(id, value string) (string, error) {
	if !strings.HasPrefix(value, "enc1:") {
		return "", errors.New("invalid encrypted NIP")
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, "enc1:"))
	if err != nil {
		return "", errors.New("invalid encrypted NIP")
	}
	out, err := p.cipher.Open(b, []byte("nip:"+id))
	return string(out), err
}

func (p *Protector) EncryptPhone(id, value string) (string, error) {
	b, err := p.phone.Seal([]byte(value), []byte("user-phone:"+id))
	if err != nil {
		return "", err
	}
	return "enc1:" + base64.StdEncoding.EncodeToString(b), nil
}
func (p *Protector) DecryptPhone(id, value string) (string, error) {
	if !strings.HasPrefix(value, "enc1:") {
		return "", errors.New("invalid encrypted phone")
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, "enc1:"))
	if err != nil {
		return "", errors.New("invalid encrypted phone")
	}
	out, err := p.phone.Open(b, []byte("user-phone:"+id))
	return string(out), err
}

func (p *Protector) EncryptEmployeeEmail(id, value string) (string, error) {
	b, err := p.email.Seal([]byte(value), []byte("employee-email:"+id))
	if err != nil {
		return "", err
	}
	return "enc1:" + base64.StdEncoding.EncodeToString(b), nil
}

func (p *Protector) DecryptEmployeeEmail(id, value string) (string, error) {
	encoded, ok := strings.CutPrefix(value, "enc1:")
	if !ok {
		return "", errors.New("invalid encrypted employee email")
	}
	b, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", errors.New("invalid encrypted employee email")
	}
	out, err := p.email.Open(b, []byte("employee-email:"+id))
	return string(out), err
}
