package entity

type OperatorInput struct {
	KodeIPP  *string `json:"kode_ipp"`
	Nama     string  `json:"nama"`
	Email    string  `json:"email"`
	NIP      *string `json:"nip"`
	Password string  `json:"password"`
}
