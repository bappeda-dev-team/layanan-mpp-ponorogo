package handler

import (
	"mpp-be-consent/internal/auth/entity"
	"time"
)

type operatorUser struct {
	ID      string      `json:"id"`
	Email   string      `json:"email"`
	NIP     *string     `json:"nip"`
	Nama    string      `json:"nama"`
	Role    entity.Role `json:"role"`
	KodeIPP *string     `json:"kodeIpp"`
	IPP     string      `json:"ipp"`
	Shift   string      `json:"shift"`
	Tanggal string      `json:"tanggal"`
	Mulai   time.Time   `json:"mulai"`
	Selesai time.Time   `json:"selesai"`
}
type operatorResponse struct {
	AccessToken string       `json:"accessToken"`
	TokenType   string       `json:"tokenType"`
	ExpiresAt   time.Time    `json:"expiresAt"`
	User        operatorUser `json:"user"`
	LoketID     *string      `json:"loketId"`
	NomorLoket  *string      `json:"nomorLoket"`
	JamMasuk    *time.Time   `json:"jamMasuk"`
}

func operatorLoginResponse(result entity.LoginResult) operatorResponse {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	details := result.Operator
	user := operatorUser{ID: result.User.ID, Email: result.User.Email, Nama: result.User.Nama, Role: result.User.Role, KodeIPP: result.User.KodeIPP}
	if details != nil {
		user.NIP = details.NIP
		user.IPP = details.IPP
		user.Shift = details.Shift
		user.Tanggal = details.Tanggal
		user.Mulai = details.Mulai.In(loc)
		user.Selesai = details.Selesai.In(loc)
	}
	var entered *time.Time
	if result.JamMasuk != nil {
		value := result.JamMasuk.In(loc)
		entered = &value
	}
	return operatorResponse{result.AccessToken, result.TokenType, result.ExpiresAt.In(loc), user, result.LoketID, result.NomorLoket, entered}
}
