package integration

import (
	"encoding/json"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/platform/security/password"
	"strings"
	"testing"
	"time"
)

func TestPublicUserRegistrationLoginAndHistory(t *testing.T) {
	s := setup(t)
	s.now = s.now.Add(time.Second)
	input := map[string]any{"nama": "Ilham", "alamat": "Madiun", "email": "Ilham@mail.com", "jenis_kelamin": "L", "tempat_lahir": "Madiun", "tanggal_lahir": "1998-04-07", "nomor_telepon": "081234567890", "password": "123"}
	raw := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	user := record(s.call("POST", "/api/v1/user/auth/register", "", raw(input), 201))
	uid := user["userId"].(string)
	if user["email"] != "ilham@mail.com" || user["nomorTelepon"] != "081234567890" {
		t.Fatal("register response", user)
	}
	var email, phone, hash string
	if err := s.db.QueryRow(`SELECT email,nomor_telepon,password FROM "user" WHERE user_id=$1`, uid).Scan(&email, &phone, &hash); err != nil {
		t.Fatal(err)
	}
	p, _ := pii.Load()
	if email != p.Hash("user-email", "ilham@mail.com") || phone == "081234567890" || !strings.HasPrefix(phone, "enc1:") || !(password.Hasher{}).Verify(hash, "123") {
		t.Fatal("plaintext account data stored")
	}
	s.call("POST", "/api/v1/user/auth/register", "", raw(input), 409)
	input["role"] = "super_admin"
	s.call("POST", "/api/v1/user/auth/register", "", raw(input), 400)
	delete(input, "role")
	input["email"] = "other@mail.com"
	record(s.call("POST", "/api/v1/user/auth/register", "", raw(input), 201))
	login := record(s.call("POST", "/api/v1/user/auth/login", "", `{"email":"ILHAM@mail.com","password":"123"}`, 200))
	token := login["accessToken"].(string)
	other := record(s.call("POST", "/api/v1/user/auth/login", "", `{"email":"other@mail.com","password":"123"}`, 200))["accessToken"].(string)
	me := record(s.call("GET", "/api/v1/user/me", token, "", 200))
	if me["email"] != nil || me["userId"] != uid {
		t.Fatal("profile leaks hashed email or wrong account")
	}
	s.call("GET", "/api/v1/auth/me", token, "", 403)
	s.call("POST", "/api/v1/auth/logout", token, `{}`, 403)
	s.call("GET", "/api/v1/admin/pegawai", token, "", 403)
	s.call("POST", "/api/v1/jenis-layanan", token, `{}`, 403)
	s.call("GET", "/api/v1/user/me", s.login(s.admin), "", 403)
	s.call("GET", "/api/v1/user/riwayat", "", "", 401)
	// User and guest may book the same service; ownership is derived only from the bearer token.
	if _, err := s.db.Exec("UPDATE jenis_layanan SET status_verifikasi='approved',kuota=3 WHERE id='162407'"); err != nil {
		t.Fatal(err)
	}
	booking := map[string]any{"pemohon": map[string]string{"nama": "Pemohon", "nik": "0000000000000001"}, "tanggal_kunjungan": "2026-11-16", "layanan_ids": []string{"184526"}}
	mine := record(s.call("POST", "/api/v1/pendaftaran", token, raw(booking), 201))
	guest := record(s.call("POST", "/api/v1/pendaftaran", "", raw(booking), 201))
	var owner string
	if err := s.db.Get(&owner, "SELECT user_id FROM pendaftaran WHERE id=$1", mine["id"]); err != nil || owner != uid {
		t.Fatal("owner not bound to session")
	}
	var isGuest bool
	if err := s.db.Get(&isGuest, "SELECT user_id IS NULL FROM pendaftaran WHERE id=$1", guest["id"]); err != nil || !isGuest {
		t.Fatal("guest booking incorrectly linked")
	}
	booking["user_id"] = uid
	s.call("POST", "/api/v1/pendaftaran", "", raw(booking), 400)
	history := s.call("GET", "/api/v1/user/riwayat", token, "", 200)["data"].([]any)
	if len(history) != 1 || history[0].(map[string]any)["id"] != mine["id"] {
		t.Fatal("history leaked guest or other user")
	}
	if len(s.call("GET", "/api/v1/user/riwayat", other, "", 200)["data"].([]any)) != 0 {
		t.Fatal("cross-user history leak")
	}
	kinds := s.call("GET", "/api/v1/ipp/2.12.01/jenis-layanan?tanggal=2026-11-16", "", "", 200)["data"].([]any)
	kind := kinds[0].(map[string]any)
	if kind["kuotaTerpakai"] != float64(2) {
		t.Fatal("user/guest quota not shared")
	}
	cancelBody := raw(map[string]any{"manual_code": mine["manualCode"]})
	s.call("POST", "/api/v1/pendaftaran/batal", "", cancelBody, 401)
	s.call("POST", "/api/v1/pendaftaran/batal", other, cancelBody, 404)
	s.call("POST", "/api/v1/pendaftaran/batal", token, cancelBody, 200)
	history = s.call("GET", "/api/v1/user/riwayat", token, "", 200)["data"].([]any)
	if history[0].(map[string]any)["status"] != "canceled" {
		t.Fatal("history status stale")
	}
	s.call("POST", "/api/v1/user/auth/logout", token, `{}`, 200)
	s.call("GET", "/api/v1/user/me", token, "", 401)
	s.call("GET", "/api/v1/user/me", other, "", 200)
	// Public and staff accounts are separate even though both log in with email.
	s.call("POST", "/api/v1/auth/login", "", `{"email":"ilham@mail.com","password":"123"}`, 401)
	for i := 0; i < 3; i++ {
		status := 401
		if i == 2 {
			status = 429
		}
		s.call("POST", "/api/v1/user/auth/login", "", `{"email":"ilham@mail.com","password":"wrong"}`, status)
	}
	s.call("POST", "/api/v1/auth/login", "", `{"email":"ilham@mail.com","password":"123"}`, 401)
	s.now = s.now.Add(13 * time.Hour)
	s.call("GET", "/api/v1/user/me", other, "", 401)

}
