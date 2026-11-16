package service

import (
	"context"
	"encoding/json"
	"mpp-be-consent/internal/catalog/entity"
	"mpp-be-consent/internal/testsupport"
	"testing"
)

type memory struct{ writes int }

func (m *memory) ReplaceSchedules(context.Context, string, []entity.Schedule) error {
	m.writes++
	return nil
}
func (m *memory) Standard(context.Context, string) (json.RawMessage, error) {
	return json.RawMessage(`{}`), nil
}
func (m *memory) SaveStandard(context.Context, string, entity.Standard) error { m.writes++; return nil }
func TestScheduleValidation(t *testing.T) {
	m := &memory{}
	s := Service{Repo: m}
	for _, items := range [][]entity.Schedule{{{Hari: "Invalid", JamBuka: "08:00", JamTutup: "15:00"}}, {{Hari: "Senin", JamBuka: "15:00", JamTutup: "08:00"}}, {{Hari: "Senin", JamBuka: "8pm", JamTutup: "15:00"}}, {{Hari: "Senin", JamBuka: "08:00", JamTutup: "15:00"}, {Hari: "Senin", JamBuka: "09:00", JamTutup: "16:00"}}} {
		if s.PutSchedules(testsupport.AsAdmin(context.Background(), "dummy"), "x", items) == nil {
			t.Fatal("invalid schedule accepted")
		}
	}
	if m.writes != 0 {
		t.Fatal("invalid schedule persisted")
	}
	if err := s.PutSchedules(testsupport.AsAdmin(context.Background(), "dummy"), "x", []entity.Schedule{{Hari: "Senin", JamBuka: "08:00", JamTutup: "15:00"}}); err != nil {
		t.Fatal(err)
	}
}
func TestStandardRequiresAllComponents(t *testing.T) {
	m := &memory{}
	if (Service{Repo: m}).PutStandard(testsupport.AsAdmin(context.Background(), "dummy"), "x", entity.Standard{Persyaratan: "KTP"}) == nil || m.writes != 0 {
		t.Fatal("incomplete standard persisted")
	}
}
