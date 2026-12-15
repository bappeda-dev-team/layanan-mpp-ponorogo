package entity

import "encoding/json"

// UnmarshalJSON preserves names from barcode snapshots created before the schema revision.
func (s *Service) UnmarshalJSON(b []byte) error {
	type plain Service
	var v struct {
		plain
		Duration    json.RawMessage `json:"estimasi_durasi"`
		LegacyNama  string          `json:"nama"`
		LegacyJenis string          `json:"jenis"`
		LegacyIP    string          `json:"ipp_id"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*s = Service(v.plain)
	if len(v.Duration) > 0 && string(v.Duration) != "null" {
		var duration string
		if err := json.Unmarshal(v.Duration, &duration); err != nil {
			var legacy json.Number
			if err := json.Unmarshal(v.Duration, &legacy); err != nil {
				return err
			}
			duration = legacy.String()
		}
		s.EstimasiDurasi = &duration
	}
	if s.Nama == "" {
		s.Nama = v.LegacyNama
	}
	if s.Jenis == "" {
		s.Jenis = v.LegacyJenis
	}
	if s.IPPID == "" {
		s.IPPID = v.LegacyIP
	}
	if len(s.Persyaratan) > 0 && s.Persyaratan[0] == '"' {
		var text string
		if err := json.Unmarshal(s.Persyaratan, &text); err != nil {
			return err
		}
		s.Persyaratan, _ = json.Marshal(map[string]string{"uraian": text})
	}
	return nil
}
