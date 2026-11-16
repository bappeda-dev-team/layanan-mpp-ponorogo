package handler

import (
	"encoding/json"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/pkg/apiresponse"
	"testing"
)

func TestTypeResponseExactFormat(t *testing.T) {
	v := entity.ServiceType{ID: "162407", Nama: "Identitas Penduduk", KodeIPP: "2.12.01", KodeGerai: "G01", NamaIPP: "Dinas Kependudukan dan Pencatatan Sipil", Kuota: 30, Status: "nonaktif", Jadwal: []entity.Schedule{{Hari: "Senin", JamBuka: "08:00", JamTutup: "15:00"}}}
	b, err := json.Marshal(apiresponse.GetAll(typeResponses([]entity.ServiceType{v}), "Jenis Layanan"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"statusCode":200,"success":true,"message":"Success get 1 Jenis Layanan","data":[{"id":"162407","jenisLayanan":"Identitas Penduduk","kodeGerai":"G01","namaIpp":"Dinas Kependudukan dan Pencatatan Sipil","kuota":30,"jadwal":[{"hari":"Senin","jamBuka":"08:00","jamTutup":"15:00"}],"status":"nonaktif"}]}`
	if string(b) != want {
		t.Fatalf("got %s\nwant %s", b, want)
	}
}
