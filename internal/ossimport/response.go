package ossimport

import (
	"bytes"
	"encoding/json"
)

var responseColumns = [...]string{
	"Id Permohonan Izin",
	"Nama Perusahaan",
	"NIB",
	"Tanggal Terbit OSS",
	"Status Penanaman Modal",
	"Resiko Usaha",
	"KBLI",
	"Tanggal Izin",
	"Uraian Jenis Perizinan",
	"Nama Dokumen",
	"Status Perizinan",
	"Kewenangan",
	"KL Sektor Terkait",
	durationKey,
	requestedKey,
	issuedKey,
	slaKey,
}

type orderedValues map[string]string

func (values orderedValues) MarshalJSON() ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	for i, key := range responseColumns {
		if i > 0 {
			out.WriteByte(',')
		}
		name, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		value, err := json.Marshal(values[key])
		if err != nil {
			return nil, err
		}
		out.Write(name)
		out.WriteByte(':')
		out.Write(value)
	}
	out.WriteByte('}')
	return out.Bytes(), nil
}

type responseRow struct {
	row
	Values orderedValues `json:"values"`
}

func presentRow(item row) responseRow {
	return responseRow{row: item, Values: orderedValues(item.Values)}
}

func presentRows(items []row) []responseRow {
	result := make([]responseRow, 0, len(items))
	for _, item := range items {
		result = append(result, presentRow(item))
	}
	return result
}
