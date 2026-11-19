package entity

import (
	"time"
)

type RegisterInput struct {
	NIK           *string `json:"nik"`
	Nama          string  `json:"nama"`
	Alamat        string  `json:"alamat"`
	Email         string  `json:"email"`
	JenisKelamin  string  `json:"jenis_kelamin"`
	TempatLahir   string  `json:"tempat_lahir"`
	TanggalLahir  string  `json:"tanggal_lahir"`
	NomorTelepon  string  `json:"nomor_telepon"`
	Password      string  `json:"password"`
	CaptchaID     string  `json:"captcha_id"`
	CaptchaAnswer string  `json:"captcha_answer"`
}
type User struct {
	NIK          *string `json:"nik"`
	ID           string  `json:"userId"`
	Nama         string  `json:"nama"`
	Alamat       string  `json:"alamat"`
	Email        *string `json:"email"`
	JenisKelamin string  `json:"jenisKelamin"`
	TempatLahir  string  `json:"tempatLahir"`
	TanggalLahir string  `json:"tanggalLahir"`
	NomorTelepon string  `json:"nomorTelepon"`
}
type Account struct {
	User
	PasswordHash string
	Aktif        bool
}
type Login struct {
	AccessToken string    `json:"accessToken"`
	TokenType   string    `json:"tokenType"`
	ExpiresAt   time.Time `json:"expiresAt"`
	User        User      `json:"user"`
}
