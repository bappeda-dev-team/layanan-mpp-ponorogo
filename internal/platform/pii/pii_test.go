package pii

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"mpp-be-consent/internal/platform/security/hashing"
	"testing"
)

func TestProtection(t *testing.T) {
	p, err := New("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = New(""); err == nil {
		t.Fatal("missing key accepted")
	}
	if p.Hash("email", " Admin@Example.com ") != p.Hash("email", "admin@example.com") {
		t.Fatal("normalization")
	}
	other, _ := New("AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=")
	if p.Hash("email", "a@b.com") == other.Hash("email", "a@b.com") {
		t.Fatal("hash does not depend on key")
	}
	a, _ := p.Encrypt("one", "123456")
	b, _ := p.Encrypt("one", "123456")
	if a == b {
		t.Fatal("nonce reused")
	}
	if plain, err := p.Decrypt("one", a); err != nil || plain != "123456" {
		t.Fatal("round trip")
	}
	if _, err := p.Decrypt("two", a); err == nil {
		t.Fatal("ciphertext moved to other employee")
	}
	if _, err := other.Decrypt("one", a); err == nil {
		t.Fatal("wrong key accepted")
	}
	raw := []byte(a)
	raw[len(raw)-5] ^= 1
	if _, err := p.Decrypt("one", string(raw)); err == nil {
		t.Fatal("tamper accepted")
	}
}

// Reconstruct the pre-refactor storage format to prevent invalidating existing NIP ciphertexts.
func TestLegacyCiphertextCompatibility(t *testing.T) {
	key := make([]byte, 32)
	block, err := aes.NewCipher(hashing.MAC(key, "mpp/nip/encryption/v1"))
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	nonce := make([]byte, gcm.NonceSize())
	legacy := "enc1:" + base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte("1998040720050510001"), []byte("nip:old-employee")))
	p, err := New(base64.StdEncoding.EncodeToString(key))
	if err != nil {
		t.Fatal(err)
	}
	if value, err := p.Decrypt("old-employee", legacy); err != nil || value != "1998040720050510001" {
		t.Fatal("legacy ciphertext unreadable", err)
	}
}

func TestPhoneEncryptionBoundToUser(t *testing.T) {
	p, err := New("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	if err != nil {
		t.Fatal(err)
	}
	value, err := p.EncryptPhone("u1", "081234567890")
	if err != nil {
		t.Fatal(err)
	}
	if phone, err := p.DecryptPhone("u1", value); err != nil || phone != "081234567890" {
		t.Fatal("phone roundtrip")
	}
	if _, err := p.DecryptPhone("u2", value); err == nil {
		t.Fatal("phone transferable to other account")
	}
	if _, err := p.Decrypt("u1", value); err == nil {
		t.Fatal("phone transferable to NIP")
	}
}
