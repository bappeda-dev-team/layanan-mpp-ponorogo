package integration

import "testing"

func TestCreateIPP(t *testing.T) {
	s := setup(t)
	const path = "/api/v1/ipp"
	const body = `{"kode_ipp":"9.99.01","ipp":"IPP Uji","kode_gerai":"G-UJI","singkatan":"  IU  "}`
	s.call("POST", path, "", body, 401)
	s.call("POST", path, s.login(s.admin), body, 403)
	super := s.login(s.super)
	created := record(s.call("POST", path, super, body, 201))
	if created["singkatan"] != "IU" || created["kodeIpp"] != "9.99.01" || created["kodeGerai"] != "G-UJI" || created["id"] == "" {
		t.Fatal("unexpected IPP response", created)
	}
	s.call("POST", path, super, body, 409)
	for _, item := range s.call("GET", path, "", "", 200)["data"].([]any) {
		if ipp := item.(map[string]any); ipp["id"] == created["id"] && ipp["singkatan"] == "IU" {
			return
		}
	}
	t.Fatal("new IPP missing from public list")
}
