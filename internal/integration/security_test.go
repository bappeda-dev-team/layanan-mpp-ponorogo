package integration

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"image/png"
	absensiHandler "mpp-be-consent/internal/absensi/handler"
	absensiRepo "mpp-be-consent/internal/absensi/repository"
	absensiService "mpp-be-consent/internal/absensi/service"
	id "mpp-be-consent/internal/auth/entity"
	ih "mpp-be-consent/internal/auth/handler"
	ii "mpp-be-consent/internal/auth/repository"
	"mpp-be-consent/internal/auth/repository/redissecurity"
	ia "mpp-be-consent/internal/auth/service"
	cd "mpp-be-consent/internal/catalog/entity"
	ch "mpp-be-consent/internal/catalog/handler"
	ci "mpp-be-consent/internal/catalog/repository"
	ca "mpp-be-consent/internal/catalog/service"
	hariliburHandler "mpp-be-consent/internal/harilibur/handler"
	hariliburRepo "mpp-be-consent/internal/harilibur/repository"
	hariliburService "mpp-be-consent/internal/harilibur/service"
	jadwalHandler "mpp-be-consent/internal/jadwal/handler"
	jadwalRepo "mpp-be-consent/internal/jadwal/repository"
	jadwalService "mpp-be-consent/internal/jadwal/service"
	loketEntity "mpp-be-consent/internal/loket/entity"
	loketHandler "mpp-be-consent/internal/loket/handler"
	loketRepo "mpp-be-consent/internal/loket/repository"
	loketService "mpp-be-consent/internal/loket/service"
	pegawaiEntity "mpp-be-consent/internal/pegawai/entity"
	pegawaiHandler "mpp-be-consent/internal/pegawai/handler"
	pegawaiRepo "mpp-be-consent/internal/pegawai/repository"
	pegawaiService "mpp-be-consent/internal/pegawai/service"
	"mpp-be-consent/internal/platform/httpserver"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/platform/security/hashing"
	"mpp-be-consent/internal/platform/security/password"
	opaque "mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/internal/platform/swagger"
	rd "mpp-be-consent/internal/registration/entity"
	rh "mpp-be-consent/internal/registration/handler"
	ri "mpp-be-consent/internal/registration/repository"
	ra "mpp-be-consent/internal/registration/service"
	"mpp-be-consent/internal/role"
	shiftEntity "mpp-be-consent/internal/shiftpenugasan/entity"
	shiftpenugasanHandler "mpp-be-consent/internal/shiftpenugasan/handler"
	shiftpenugasanRepo "mpp-be-consent/internal/shiftpenugasan/repository"
	shiftpenugasanService "mpp-be-consent/internal/shiftpenugasan/service"
	"mpp-be-consent/internal/testsupport"
	userHandler "mpp-be-consent/internal/user/handler"
	userRepo "mpp-be-consent/internal/user/repository"
	userService "mpp-be-consent/internal/user/service"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type suite struct {
	security            *redissecurity.Store
	t                   *testing.T
	db                  *sqlx.DB
	r                   *gin.Engine
	now                 time.Time
	admin, other, super id.Principal
	auth                ia.Service
	basic               httpserver.BasicCredentials
	catalog             ci.Repository
}

func setup(t *testing.T) *suite {
	t.Helper()
	db := testsupport.Database(t)
	testsupport.Apply(t, db)
	// SQL seeds contain only IPP; workforce tests need explicit gerai fixtures.
	if _, err := db.Exec("UPDATE instansi_perangkat_daerah SET kode_gerai=CASE kode_ipp WHEN '2.12.01' THEN 'G01' WHEN '5.02.01' THEN 'G03' END WHERE kode_ipp IN ('2.12.01','5.02.01')"); err != nil {
		t.Fatal(err)
	}
	s := &suite{t: t, db: db}
	s.now, _ = time.Parse(time.RFC3339, "2026-11-16T00:59:59Z")
	s.admin = testsupport.Actor(t, db, id.AdminIPP, "2.12.01")
	s.other = testsupport.Actor(t, db, id.AdminIPP, "5.02.01")
	s.super = testsupport.Actor(t, db, id.SuperAdmin, "")
	s.catalog = ci.Repository{DB: db}
	s.security = testsupport.Redis(t)
	clock := func() time.Time { return s.now }
	s.auth = ia.Service{Repo: ii.Repository{DB: db}, Security: s.security, Passwords: password.Hasher{Cost: 4}, Now: clock, TTL: 12 * time.Hour}
	s.basic, _ = httpserver.NewBasicCredentials("mallpelayananpublikpng", "BasicTestPassword123!")
	auth := ih.Handler{Service: s.auth, Basic: s.basic}
	gin.SetMode(gin.TestMode)
	s.r = gin.New()
	s.r.Use(httpserver.ErrorLogger(), apiresponse.Recovery(), httpserver.Common())
	swagger.Register(s.r, s.basic)
	userAuth := userService.Service{Repo: userRepo.Repository{DB: db}, Passwords: password.Hasher{Cost: 4}, Auth: auth.Service, Now: clock}
	auth.UserAuthenticate = userAuth.Authenticate
	s.r.Use(auth.Optional())
	userHandler.Handler{Service: userAuth, Basic: s.basic}.Register(s.r)
	rh.Handler{Service: ra.Service{Repo: ri.Repository{DB: db}, Now: clock}}.Register(s.r)
	auth.Register(s.r)
	jadwalHandler.Handler{Service: jadwalService.Service{Repo: jadwalRepo.Repository{DB: db}, Now: clock}}.Register(s.r)
	hariliburHandler.Handler{Service: hariliburService.Service{Repo: hariliburRepo.Repository{DB: db}}}.Register(s.r)

	ch.Handler{Service: ca.Service{Repo: s.catalog}}.Register(s.r)
	ch.TypeHandler{Service: ca.TypeService{Repo: s.catalog, Now: clock}}.Register(s.r)
	ch.WorkflowHandler{Service: ca.WorkflowService{Repo: s.catalog, Now: clock}}.Register(s.r)
	pegawaiHandler.Handler{Service: pegawaiService.Service{Repo: pegawaiRepo.Repository{DB: db}, Passwords: password.Hasher{Cost: 4}}}.Register(s.r)
	role.Handler{Repo: role.Repository{DB: db}}.Register(s.r)
	loketHandler.Handler{Service: loketService.Service{Repo: loketRepo.Repository{DB: db}}}.Register(s.r)
	shiftpenugasanHandler.Handler{Service: shiftpenugasanService.Service{Repo: shiftpenugasanRepo.Repository{DB: db, Now: clock}}}.Register(s.r)
	absensiHandler.Handler{Service: absensiService.Service{Repo: absensiRepo.Repository{DB: db}}}.Register(s.r)
	return s
}
func (s *suite) call(method, path, token, body string, status int) map[string]any {
	s.t.Helper()
	w := httptest.NewRecorder()
	if path == "/api/v1/auth/login" || path == "/api/v1/user/auth/login" || path == "/api/v1/user/auth/register" {
		var payload map[string]any
		if json.Unmarshal([]byte(body), &payload) == nil {
			if _, exists := payload["captcha_id"]; !exists {
				key, answer := s.captcha("192.0.2.1")
				payload["captcha_id"] = key
				payload["captcha_answer"] = answer
				raw, e := json.Marshal(payload)
				if e != nil {
					s.t.Fatal(e)
				}
				body = string(raw)
			}
		}
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if (path == "/api/v1/auth/login" || path == "/api/v1/user/auth/login" || path == "/api/v1/user/auth/register" || path == "/api/v1/auth/captcha") && token == "" {
		req.SetBasicAuth(s.basic.Username, s.basic.Password)
	}
	s.r.ServeHTTP(w, req)
	if w.Code != status {
		s.t.Fatalf("%s %s expected %d got %d: %s", method, path, status, w.Code, w.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		s.t.Fatal(err)
	}
	if len(out) != 4 || out["success"] != (status < 400) {
		s.t.Fatalf("bad envelope: %s", w.Body.String())
	}
	return out
}
func (s *suite) login(p id.Principal) string {
	s.t.Helper()
	b, _ := json.Marshal(map[string]string{"email": p.Email, "password": testsupport.Password})
	out := s.call("POST", "/api/v1/auth/login", "", string(b), 200)
	return out["data"].(map[string]any)["accessToken"].(string)
}
func record(out map[string]any) map[string]any { return out["data"].(map[string]any) }
func actorCtx(p id.Principal) context.Context  { return id.WithPrincipal(context.Background(), p) }
func TestAuthorizationAttendanceAndShift(t *testing.T) {
	s := setup(t)
	admin := s.login(s.admin)
	other := s.login(s.other)
	super := s.login(s.super)
	s.call("POST", "/api/v1/admin/pegawai", "", `{}`, 401)
	s.call("POST", "/api/v1/admin/pegawai", super, `{}`, 400)
	s.call("GET", "/api/v1/operator/context", admin, "", 403)
	s.call("GET", "/api/v1/operator/context", super, "", 403)
	s.call("POST", "/api/v1/admin/pegawai", admin, `{"nama":"Bad","email":"bad@mpp.local","password":"TestPassword123!","role":"super_admin"}`, 400)
	op := record(s.call("POST", "/api/v1/admin/pegawai", admin, `{"nama":"Operator Dummy","email":"operator@mpp.local","nip":"001","password":"TestPassword123!"}`, 201))
	if op["role"] != "operator" || op["namaIpp"] == nil {
		t.Fatal("operator response")
	}
	if _, ok := op["id"]; ok {
		t.Fatal("internal ID exposed")
	}
	if _, ok := op["kodeIpp"]; ok {
		t.Fatal("IPP code exposed")
	}
	protectorForID, _ := pii.Load()
	var operatorID string
	if err := s.db.Get(&operatorID, "SELECT id FROM pegawai WHERE email=$1 AND kode_ipp='2.12.01'", protectorForID.Hash("email", "operator@mpp.local")); err != nil {
		t.Fatal(err)
	}
	op["id"] = operatorID
	var storedEmail, storedNIP string
	if err := s.db.QueryRow("SELECT email,nip FROM pegawai WHERE id=$1", op["id"]).Scan(&storedEmail, &storedNIP); err != nil {
		t.Fatal(err)
	}
	protector, err := pii.Load()
	if err != nil {
		t.Fatal(err)
	}
	if storedEmail != protector.Hash("email", "operator@mpp.local") {
		t.Fatal("email not hashed")
	}
	if plain, err := protector.Decrypt(op["id"].(string), storedNIP); err != nil || plain != "001" {
		t.Fatal("NIP not encrypted")
	}
	s.call("POST", "/api/v1/admin/pegawai", admin, `{"nama":"Duplicate NIP","email":"different@mpp.local","nip":"001","password":"TestPassword123!"}`, 409)
	s.call("POST", "/api/v1/admin/pegawai", admin, `{"nama":"Duplicate email","email":"operator@mpp.local","password":"TestPassword123!"}`, 409)
	operator := id.Principal{ID: op["id"].(string), Email: op["email"].(string), Role: id.Operator}
	b, _ := json.Marshal(map[string]string{"email": operator.Email, "password": testsupport.Password})
	s.call("POST", "/api/v1/auth/login", "", string(b), 403)
	loket := record(s.call("POST", "/api/v1/admin/loket", admin, `{"nomor_loket":"1"}`, 201))
	if len(loket) != 3 || loket["namaIpp"] == nil || loket["kodeGerai"] != "G01" || loket["nomorLoket"] != "1" {
		t.Fatal("unexpected loket response")
	}
	var loketID string
	if err := s.db.Get(&loketID, "SELECT id FROM loket WHERE kode_ipp='2.12.01' AND nomor_loket='1'"); err != nil {
		t.Fatal(err)
	}
	list := s.call("GET", "/api/v1/admin/loket", admin, "", 200)["data"].([]any)
	if len(list) != 1 || len(list[0].(map[string]any)) != 4 || list[0].(map[string]any)["loketId"] != loketID {
		t.Fatal("unexpected list loket response")
	}
	loket["id"] = loketID

	s.call("POST", "/api/v1/admin/loket", admin, `{"nomor_loket":"1"}`, 409)
	s.call("POST", "/api/v1/admin/loket", admin, `{"kode_gerai":"G03","nomor_loket":"2"}`, 400)
	shift := record(s.call("POST", "/api/v1/admin/shift", admin, `{"nama":"Pagi","jam_mulai":"08:00","jam_selesai":"15:00"}`, 201))
	if len(shift) != 4 || shift["namaIpp"] == nil || shift["namaShift"] != "Pagi" || shift["jamMulai"] != "08:00" || shift["jamSelesai"] != "15:00" {
		t.Fatal("unexpected shift response")
	}
	var shiftID string
	if err := s.db.Get(&shiftID, "SELECT id FROM shift WHERE kode_ipp='2.12.01' AND nama='Pagi'"); err != nil {
		t.Fatal(err)
	}
	shift["id"] = shiftID

	payload := fmt.Sprintf(`{"pegawai_id":%q,"loket_id":%q,"shift_id":%q,"hari":["Senin"]}`, operator.ID, loket["id"], shift["id"])
	s.call("POST", "/api/v1/admin/penugasan", other, payload, 404)
	assignment := record(s.call("POST", "/api/v1/admin/penugasan", admin, payload, 201))
	if len(assignment) != 6 || assignment["nama"] != "Operator Dummy" || fmt.Sprint(assignment["hari"]) != "[Senin]" || assignment["shift"] != "Pagi" {
		t.Fatal("unexpected assignment response", assignment)
	}
	weeklyAssignmentID := assignment["id"]
	assertAssignmentActive := func(want bool) {
		t.Helper()
		list := s.call("GET", "/api/v1/admin/penugasan", admin, "", 200)["data"].([]any)
		if len(list) != 1 {
			t.Fatal("expected one assignment")
		}
		row := list[0].(map[string]any)
		if _, exists := row["aktif"]; exists || row["isActive"] != want || row["hari"] != "Senin" {
			t.Fatalf("expected isActive=%t and hari=Senin, got %v", want, row)
		}
		shifts := s.call("GET", "/api/v1/admin/shift", admin, "", 200)["data"].([]any)
		shift := shifts[0].(map[string]any)
		pegawai := shift["pegawai"].([]any)
		if _, ok := shift["kodeIpp"]; ok || len(pegawai) != 1 {
			t.Fatalf("unexpected shift response: %v", shift)
		}
		got := pegawai[0].(map[string]any)
		if len(got) != 7 || got["id"] != weeklyAssignmentID || got["pegawaiId"] != operator.ID ||
			got["loketId"] != loketID || got["nama"] != "Operator Dummy" || got["nomorLoket"] != "1" ||
			got["isActive"] != want || got["createdAt"] != "" {
			t.Fatalf("unexpected nested assignment: %v", got)
		}
	}
	assertAssignmentActive(false)
	detail := record(s.call("GET", "/api/v1/admin/pegawai/"+operator.ID, admin, "", 200))
	if detail["statusPenugasan"] != "active" {
		t.Fatal("employee detail should indicate an active assignment")
	}
	if _, exists := detail["penugasanAktif"]; exists {
		t.Fatal("employee detail should omit assignment records")
	}

	s.call("POST", "/api/v1/admin/penugasan", admin, payload, 409)
	s.call("POST", "/api/v1/auth/login", "", string(b), 403)
	s.now = s.now.Add(time.Second)
	token := s.login(operator)
	assertAssignmentActive(true)
	var occurrenceID string
	if err := s.db.Get(&occurrenceID, "SELECT id FROM penugasan_operator WHERE pegawai_id=$1", operator.ID); err != nil {
		t.Fatal(err)
	}
	assignment["id"] = occurrenceID
	ctx := record(s.call("GET", "/api/v1/operator/context", token, "", 200))
	if ctx["loketId"] != loket["id"] || ctx["penugasanId"] != assignment["id"] {
		t.Fatal("wrong assigned counter")
	}
	s.call("GET", "/api/v1/admin/pegawai", token, "", 403)
	s.now = s.now.Add(10 * time.Minute)
	token2 := s.login(operator)
	s.call("GET", "/api/v1/auth/me", token, "", 401)
	var count int
	var entered time.Time
	var left *time.Time
	if err := s.db.QueryRow("SELECT count(*),min(jam_masuk),max(jam_pulang) FROM absensi WHERE penugasan_id=$1", assignment["id"]).Scan(&count, &entered, &left); err != nil || count != 1 || entered.UTC().Hour() != 1 || left != nil {
		t.Fatal("relogin duplicated/changed attendance")
	}
	s.now = s.now.Add(5 * time.Minute)
	s.call("POST", "/api/v1/auth/logout", token2, `{}`, 200)
	assertAssignmentActive(false)
	s.call("GET", "/api/v1/auth/me", token2, "", 401)
	s.now = s.now.Add(5 * time.Minute)
	token = s.login(operator)
	s.now, _ = time.Parse(time.RFC3339, "2026-11-16T08:00:00Z")
	s.call("GET", "/api/v1/operator/context", token, "", 403)
	s.call("POST", "/api/v1/auth/login", "", string(b), 403)
	s.now = s.now.Add(5 * time.Minute)
	s.call("POST", "/api/v1/auth/logout", token, `{}`, 200)
	if err := s.db.Get(&left, "SELECT jam_pulang FROM absensi WHERE penugasan_id=$1", assignment["id"]); err != nil || left == nil || !left.Equal(s.now) {
		t.Fatal("logout after shift must record actual departure")
	}
	s.call("GET", "/api/v1/admin/absensi?tanggal=2026-11-16", admin, "", 200)
	// A forgotten logout stays null; expiry does not fabricate departure.
	s.now, _ = time.Parse(time.RFC3339, "2026-11-23T08:00:00+07:00")
	forgot := s.login(operator)
	if err := s.db.Get(&occurrenceID, "SELECT id FROM penugasan_operator WHERE pegawai_id=$1 AND tanggal='2026-11-23'", operator.ID); err != nil {
		t.Fatal(err)
	}
	s.now = s.now.Add(13 * time.Hour)
	s.call("GET", "/api/v1/auth/me", forgot, "", 401)
	admin = s.login(s.admin)
	assertAssignmentActive(false)
	if err := s.db.Get(&left, "SELECT jam_pulang FROM absensi WHERE penugasan_id=$1", occurrenceID); err != nil || left != nil {
		t.Fatal("expiry fabricated departure")
	}
}
func TestCatalogApprovalScopeAndInvalidation(t *testing.T) {
	s := setup(t)
	admin := s.login(s.admin)
	other := s.login(s.other)
	super := s.login(s.super)
	if len(s.call("GET", "/api/v1/jenis-layanan", "", "", 200)["data"].([]any)) != 0 {
		t.Fatal("pending seed was published")
	}
	if len(s.call("GET", "/api/v1/layanan", "", "", 200)["data"].([]any)) != 0 {
		t.Fatal("pending services published")
	}
	s.call("GET", "/api/v1/layanan/mpp-digital-baru/standar-pelayanan", "", "", 404)
	if len(s.call("GET", "/api/v1/ipp", "", "", 200)["data"].([]any)) != 5 {
		t.Fatal("IPP directory disappeared")
	}
	if len(s.call("GET", "/api/v1/jenis-layanan", admin, "", 200)["data"].([]any)) != 2 {
		t.Fatal("admin scope leaked")
	}
	s.call("GET", "/api/v1/jenis-layanan/536194", admin, "", 404)
	payload := `{"kode_ipp":"2.12.01","jenis_layanan":"Paket Uji","kuota":10,"jadwal":[]}`
	s.call("POST", "/api/v1/jenis-layanan", admin, `{"jenis_layanan":"Tanpa IPP","kuota":10,"jadwal":[]}`, 400)
	key := record(s.call("POST", "/api/v1/jenis-layanan", admin, payload, 201))["id"].(string)
	var savedIPP, savedGerai string
	if err := s.db.QueryRow("SELECT kode_ipp,kode_gerai FROM jenis_layanan WHERE id=$1", key).Scan(&savedIPP, &savedGerai); err != nil || savedIPP != "2.12.01" || savedGerai != "G01" {
		t.Fatal("IPP/gerai not derived from account master")
	}
	s.call("POST", "/api/v1/jenis-layanan", admin, `{"kode_ipp":"2.12.01","kode_gerai":"G03","jenis_layanan":"Salah gerai","kuota":10,"jadwal":[]}`, 400)

	s.call("POST", "/api/v1/jenis-layanan", other, `{"kode_ipp":"2.12.01","jenis_layanan":"Tidak boleh lintas IPP","kuota":10,"jadwal":[]}`, 403)
	s.call("POST", "/api/v1/jenis-layanan/"+key+"/submit", other, `{}`, 404)
	serviceBody := fmt.Sprintf(`{"jenis_id":%q,"layanan":"Layanan Uji","deskripsi":"Dummy","persyaratan":{"dokumen":["KTP"]},"standar_pelayanan":{"waktu_menit":20,"produk":"Dummy"}}`, key)
	s.call("POST", "/api/v1/layanan", admin, strings.TrimSuffix(serviceBody, "}")+`,"is_aktif":false}`, 400)
	service := record(s.call("POST", "/api/v1/layanan", admin, serviceBody, 201))
	if service["isAktif"] != true {
		t.Fatal("new service must be active by default")
	}

	s.call("POST", "/api/v1/jenis-layanan/"+key+"/submit", admin, `{}`, 409)
	schedule := `{"jadwal":[{"hari":"Senin","jam_buka":"08:00","jam_tutup":"15:00"}]}`
	s.call("PUT", "/api/v1/jenis-layanan/"+key+"/jadwal", admin, schedule, 200)
	submission := record(s.call("POST", "/api/v1/jenis-layanan/"+key+"/submit", admin, `{}`, 201))["id"].(string)
	s.call("GET", "/api/v1/admin/pengajuan/verifikasi", "", "", 401)
	s.call("GET", "/api/v1/admin/pengajuan/verifikasi", admin, "", 403)
	pending := s.call("GET", "/api/v1/admin/pengajuan/verifikasi?kode_ipp=2.12.01", super, "", 200)["data"].([]any)
	if len(pending) != 1 {
		t.Fatal("pending submission missing")
	}
	item := pending[0].(map[string]any)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	if len(item) != 8 || item["kuotaHarian"] != float64(10) || item["kodeIpp"] != "2.12.01" || item["jenisLayananId"] != key || item["namaIpp"] == nil || item["jenisLayanan"] != "Paket Uji" || item["statusVerifikasi"] != "pending" || item["submittedAt"] != s.now.In(loc).Format(time.RFC3339Nano) {
		t.Fatal("unexpected verification summary", item)
	}

	s.call("POST", "/api/v1/admin/pengajuan/"+submission+"/approve", admin, `{}`, 403)
	s.call("POST", "/api/v1/admin/pengajuan/"+submission+"/reject", super, `{}`, 400)
	verifyBody := fmt.Sprintf(`{"id":%q,"status_verifikasi":"rejected"}`, key)
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", super, verifyBody, 400)
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", super, `{"id":"","status_verifikasi":"approved"}`, 400)
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", super, fmt.Sprintf(`{"id":%q,"status_verifikasi":"aktif"}`, key), 400)
	rejected := record(s.call("PUT", "/api/v1/jenis-layanan/verifikasi", super, fmt.Sprintf(`{"id":%q,"status_verifikasi":"rejected","catatan":"Perbaiki uraian"}`, key), 200))
	if rejected["id"] != key || rejected["statusVerifikasi"] != "rejected" {
		t.Fatal("verification response incorrect")
	}
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", super, verifyBody, 400)
	s.call("POST", "/api/v1/jenis-layanan/"+key+"/submit", admin, `{}`, 409)
	s.call("PUT", "/api/v1/jenis-layanan/"+key+"/jadwal", admin, schedule, 200)
	submission = record(s.call("POST", "/api/v1/jenis-layanan/"+key+"/submit", admin, `{}`, 201))["id"].(string)
	approvedBody := fmt.Sprintf(`{"id":%q,"status_verifikasi":"approved"}`, key)
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", super, approvedBody, 200)
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", super, approvedBody, 409)
	if len(s.call("GET", "/api/v1/admin/pengajuan/verifikasi", super, "", 200)["data"].([]any)) != 0 {
		t.Fatal("approved submission still pending")
	}

	if len(s.call("GET", "/api/v1/jenis-layanan", "", "", 200)["data"].([]any)) != 1 {
		t.Fatal("approved package not published")
	}
	if len(s.call("GET", "/api/v1/jenis-layanan/"+key+"/layanan", "", "", 200)["data"].([]any)) != 1 {
		t.Fatal("approved service missing")
	}
	// Editing any child immediately hides the entire package and invalidates pending versions.
	s.call("PUT", "/api/v1/layanan/"+service["id"].(string), admin, serviceBody, 200)
	s.call("GET", "/api/v1/jenis-layanan/"+key, "", "", 404)
	submission = record(s.call("POST", "/api/v1/jenis-layanan/"+key+"/submit", admin, `{}`, 201))["id"].(string)
	var original string
	if err := s.db.Get(&original, "SELECT snapshot::text FROM pengajuan_katalog WHERE id=$1", submission); err != nil {
		t.Fatal(err)
	}
	s.call("PUT", "/api/v1/jenis-layanan/"+key+"/jadwal", admin, schedule, 200)
	s.call("POST", "/api/v1/admin/pengajuan/"+submission+"/approve", super, `{}`, 409)
	var after string
	if err := s.db.Get(&after, "SELECT snapshot::text FROM pengajuan_katalog WHERE id=$1", submission); err != nil || original != after {
		t.Fatal("submitted snapshot was overwritten")
	}
	// Concurrent edit/approval serializes on the parent; final revision must be draft.
	submission = record(s.call("POST", "/api/v1/jenis-layanan/"+key+"/submit", admin, `{}`, 201))["id"].(string)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := (ca.WorkflowService{Repo: s.catalog, Now: func() time.Time { return s.now }}).Review(actorCtx(s.super), submission, "approved", "")
		errs <- err
	}()
	go func() {
		defer wg.Done()
		errs <- (ca.Service{Repo: s.catalog}).PutSchedules(actorCtx(s.admin), key, []cd.Schedule{{Hari: "Senin", JamBuka: "08:00", JamTutup: "15:00"}})
	}()
	wg.Wait()
	close(errs)
	for err := range errs {
		var known *apperror.Error
		if err != nil && (!errors.As(err, &known) || known.Status != 409) {
			t.Fatal(err)
		}
	}
	var state string
	if err := s.db.Get(&state, "SELECT status_verifikasi FROM jenis_layanan WHERE id=$1", key); err != nil || state != "draft" {
		t.Fatal("stale approval published an edited revision")
	}
	s.call("GET", "/api/v1/admin/pengajuan", other, "", 200)
	s.call("GET", "/api/v1/admin/katalog", admin, "", 200)
}

func TestConcurrentAssignmentsAndLogin(t *testing.T) {
	s := setup(t)
	svc := newWorkforceServices(s.db)
	ctx := actorCtx(s.admin)
	operator, err := svc.CreateEmployee(ctx, pegawaiEntity.OperatorInput{Nama: "Concurrent Operator", Email: "concurrent@mpp.local", Password: "123"})
	if err != nil {
		t.Fatal(err)
	}
	loket, err := svc.CreateLoket(ctx, loketEntity.LoketInput{Nomor: "C1"})
	if err != nil {
		t.Fatal(err)
	}
	shift, err := svc.CreateShift(ctx, shiftEntity.ShiftInput{Nama: "Night", Mulai: "22:00", Selesai: "06:00"})
	if err != nil {
		t.Fatal(err)
	}
	request := shiftEntity.AssignmentInput{PegawaiID: operator.ID, LoketID: loket.ID, ShiftID: shift.ID, Hari: []string{"Senin"}}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := svc.Assign(ctx, request); errs <- err }()
	}
	wg.Wait()
	close(errs)
	success, conflict := 0, 0
	for err := range errs {
		var known *apperror.Error
		if err == nil {
			success++
		} else if errors.As(err, &known) && known.Status == 409 {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatal("overlapping assignments accepted")
	}
	s.now, _ = time.Parse(time.RFC3339, "2026-11-16T15:00:00Z")
	logins := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.serviceLogin(context.Background(), operator.Email, "123", "concurrent-client")
			logins <- err
		}()
	}
	wg.Wait()
	close(logins)
	for err := range logins {
		if err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err = s.db.Get(&count, "SELECT count(*) FROM absensi"); err != nil || count != 1 {
		t.Fatal("parallel login duplicated attendance")
	}
	if err = s.db.Get(&count, "SELECT count(*) FROM auth_sessions WHERE pegawai_id=$1 AND revoked_at IS NULL", operator.ID); err != nil || count != 1 {
		t.Fatal("old operator session not replaced")
	}
}
func TestLoginRateLimit(t *testing.T) {
	s := setup(t)
	wrong, _ := json.Marshal(map[string]string{"email": s.admin.Email, "password": "wrong"})
	correct, _ := json.Marshal(map[string]string{"email": s.admin.Email, "password": testsupport.Password})
	for cycle := 0; cycle < 2; cycle++ {
		s.call("POST", "/api/v1/auth/login", "", string(wrong), 401)
		s.call("POST", "/api/v1/auth/login", "", string(wrong), 401)
		blocked := s.call("POST", "/api/v1/auth/login", "", string(wrong), 429)
		if blocked["message"] != "Terlalu banyak percobaan login, coba setelah 5 menit" {
			t.Fatal("wrong cooldown message")
		}
		data := record(blocked)
		if data["retryAfterSeconds"] != float64(300) {
			t.Fatal("wrong cooldown", data)
		}
		for i := 0; i < 2; i++ {
			s.call("POST", "/api/v1/auth/login", "", string(correct), 429)
		}
		var count int
		if err := s.redisFailures(&count); err != nil || count != 3 {
			t.Fatal("blocked request counted")
		}
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(string(correct)))
		req.Header.Set("Content-Type", "application/json")
		req.SetBasicAuth(s.basic.Username, s.basic.Password)
		s.r.ServeHTTP(w, req)
		if w.Code != 429 || w.Header().Get("Retry-After") != "300" {
			t.Fatal("wrong Retry-After")
		}
		s.now = s.now.Add(5*time.Minute - time.Second)
		s.call("POST", "/api/v1/auth/login", "", string(correct), 429)
		s.now = s.now.Add(time.Second)
	}
	// A successful login resets the failure streak; three successes then block the fourth.
	for i := 0; i < 3; i++ {
		s.call("POST", "/api/v1/auth/login", "", string(correct), 200)
	}
	var count int
	if err := s.redisFailures(&count); err != nil || count != 0 {
		t.Fatal("success did not reset failures")
	}
	s.call("POST", "/api/v1/auth/login", "", string(correct), 429)
	s.call("POST", "/api/v1/auth/login", "", string(wrong), 429)
	if err := s.db.Get(&count, "SELECT count(*) FROM auth_sessions"); err != nil || count != 3 {
		t.Fatal("blocked login created session")
	}
	s.now = s.now.Add(5 * time.Minute)
	s.call("POST", "/api/v1/auth/login", "", string(correct), 200)
	s.call("POST", "/api/v1/auth/login", "", string(wrong), 401)
	s.call("POST", "/api/v1/auth/login", "", string(correct), 200)
	s.call("POST", "/api/v1/auth/login", "", string(wrong), 401)
	if err := s.redisFailures(&count); err != nil || count != 1 {
		t.Fatal("success did not reset failure streak")
	}
	s.login(s.other)
}

func TestCatalogAuthorizationMatrix(t *testing.T) {
	s := setup(t)
	admin := s.login(s.admin)
	super := s.login(s.super)
	work := newWorkforceServices(s.db)
	ctx := actorCtx(s.admin)
	operator, err := work.CreateEmployee(ctx, pegawaiEntity.OperatorInput{Nama: "Authorization Operator", Email: "auth-matrix@mpp.local", Password: testsupport.Password})
	if err != nil {
		t.Fatal(err)
	}
	loket, err := work.CreateLoket(ctx, loketEntity.LoketInput{Nomor: "AUTH"})
	if err != nil {
		t.Fatal(err)
	}
	shift, err := work.CreateShift(ctx, shiftEntity.ShiftInput{Nama: "Auth shift", Mulai: "07:00", Selesai: "09:00"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = work.Assign(ctx, shiftEntity.AssignmentInput{PegawaiID: operator.ID, LoketID: loket.ID, ShiftID: shift.ID, Hari: []string{"Senin"}}); err != nil {
		t.Fatal(err)
	}
	opToken := s.login(operator)
	for _, endpoint := range []struct{ method, path string }{{"POST", "/api/v1/jenis-layanan"}, {"PUT", "/api/v1/jenis-layanan/162407"}, {"DELETE", "/api/v1/jenis-layanan/162407"}, {"PUT", "/api/v1/jenis-layanan/162407/jadwal"}, {"POST", "/api/v1/layanan"}, {"PUT", "/api/v1/layanan/184526"}, {"DELETE", "/api/v1/layanan/184526"}, {"PUT", "/api/v1/layanan/184526/standar-pelayanan"}, {"POST", "/api/v1/jenis-layanan/162407/submit"}} {
		s.call(endpoint.method, endpoint.path, "", `{}`, 401)
		s.call(endpoint.method, endpoint.path, super, `{}`, 403)
		s.call(endpoint.method, endpoint.path, opToken, `{}`, 403)
	}
	for _, command := range []string{"approve", "reject"} {
		path := "/api/v1/admin/pengajuan/authorization-test/" + command
		s.call("POST", path, "", `{}`, 401)
		s.call("POST", path, admin, `{}`, 403)
		s.call("POST", path, opToken, `{}`, 403)
	}
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", "", `{}`, 401)
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", admin, `{}`, 403)
	s.call("PUT", "/api/v1/jenis-layanan/verifikasi", opToken, `{}`, 403)
	var rows int
	if err = s.db.Get(&rows, "SELECT count(*) FROM pengajuan_katalog"); err != nil || rows != 0 {
		t.Fatal("denied requests created submissions")
	}
}

func TestBasicEntryAndStaffAuthorization(t *testing.T) {
	s := setup(t)
	for _, path := range []string{"/api/v1/auth/login", "/swagger/", "/swagger/openapi.json"} {
		method := "GET"
		if path == "/api/v1/auth/login" {
			method = "POST"
		}
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(`{"email":"x@mpp.local","password":"invalid"}`))
		req.Header.Set("Content-Type", "application/json")
		s.r.ServeHTTP(w, req)
		if w.Code != 401 || w.Header().Get("WWW-Authenticate") == "" {
			t.Fatalf("Basic gate absent: %s %d", path, w.Code)
		}
	}
	// Valid Basic credentials do not bypass the staff login or registration roles.
	for _, path := range []string{"/api/v1/admin/pegawai", "/api/v1/jenis-layanan"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", path, strings.NewReader(`{}`))
		req.SetBasicAuth(s.basic.Username, s.basic.Password)
		req.Header.Set("Content-Type", "application/json")
		s.r.ServeHTTP(w, req)
		if w.Code != 401 {
			t.Fatalf("Basic granted staff access: %s", path)
		}
	}
	token := s.login(s.admin)
	s.call("GET", "/api/v1/auth/me", token, "", 200)
}

func TestSuperAdminCreatesOnlyAdminIPP(t *testing.T) {
	s := setup(t)
	super := s.login(s.super)
	admin := s.login(s.admin)
	s.call("POST", "/api/v1/admin/pegawai", super, `{"nama":"Admin Baru","email":"newadmin@mpp.local","password":"123"}`, 400)
	s.call("POST", "/api/v1/admin/pegawai", admin, `{"nama":"Admin Baru","email":"newadmin@mpp.local","password":"123","kode_ipp":"2.10.01"}`, 403)
	s.call("POST", "/api/v1/admin/pegawai", super, `{"nama":"Admin Baru","email":"newadmin@mpp.local","password":"123","kode_ipp":"unknown"}`, 400)
	s.call("POST", "/api/v1/admin/pegawai", super, `{"nama":"Admin Baru","email":"newadmin@mpp.local","password":"123","kode_ipp":"2.10.01","role":"super_admin"}`, 400)
	out := record(s.call("POST", "/api/v1/admin/pegawai", super, `{"nama":"Admin Baru","email":"newadmin@mpp.local","password":"123","kode_ipp":"2.10.01"}`, 201))
	if out["role"] != "admin_ipp" || out["namaIpp"] == nil {
		t.Fatal("incorrect role or IPP")
	}
	if _, ok := out["id"]; ok {
		t.Fatal("ID exposed")
	}
	s.call("POST", "/api/v1/admin/pegawai", super, `{"nama":"Duplicate Admin","email":"another@mpp.local","password":"123","kode_ipp":"2.10.01"}`, 409)
	s.call("POST", "/api/v1/admin/pegawai", admin, `{"nama":"Operator IPP Lama","email":"existingoperator@mpp.local","password":"123"}`, 201)
	protector, err := pii.Load()
	if err != nil {
		t.Fatal(err)
	}
	list := s.call("GET", "/api/v1/admin/pegawai", super, "", 200)["data"].([]any)
	seen := make(map[string]bool)
	const revealPath = "/api/v1/hash/read"
	s.call("POST", revealPath, super, `{"hash":"newadmin@mpp.local"}`, 400)
	s.call("POST", revealPath, super, `{"hash":"h1:`+strings.Repeat("0", 64)+`"}`, 404)
	for _, item := range list {
		row := item.(map[string]any)
		if row["role"] != "admin_ipp" {
			t.Fatalf("super admin received unexpected role: %v", row["role"])
		}
		adminDetailPath := "/api/v1/admin/pegawai/" + row["id"].(string)
		adminDetail := record(s.call("GET", adminDetailPath, super, "", 200))
		if _, exists := adminDetail["statusPenugasan"]; exists {
			t.Fatal("assignment status should only appear for operators")
		}
		code, ok := row["kodeIpp"].(string)
		if !ok {
			t.Fatalf("missing IPP code in employee response: %+v", row)
		}
		if ipp, ok := row["ipp"].(string); !ok || ipp == "" {
			t.Fatalf("expected IPP name in employee response: %+v", row)
		}
		if createdAt, ok := row["createdAt"].(string); !ok || createdAt == "" {
			t.Fatalf("expected creation timestamp in employee response: %+v", row)
		}
		email, ok := row["email"].(string)
		if !ok || !strings.HasPrefix(email, "h1:") {
			t.Fatalf("expected email hash for IPP %s", code)
		}
		body, _ := json.Marshal(map[string]string{"hash": email})
		switch code {
		case "2.12.01":
			if got := s.call("POST", revealPath, super, string(body), 200)["data"]; got != s.admin.Email {
				t.Fatal("expected email restored on login")
			}
		case "5.02.01":
			s.call("POST", revealPath, super, string(body), 409)
		case "2.10.01":
			if got := s.call("POST", revealPath, super, string(body), 200)["data"]; got != "newadmin@mpp.local" {
				t.Fatal("expected email saved on employee creation")
			}
		}
		s.call("POST", revealPath, admin, string(body), 404)
		s.call("POST", revealPath, "", string(body), 401)
		if value, ok := row["updatedAt"]; !ok || value != nil {
			t.Fatalf("expected updatedAt to be null in employee response: %+v", row)
		}
		seen[code] = true
	}
	for _, code := range []string{"2.12.01", "5.02.01", "2.10.01"} {
		if !seen[code] {
			t.Errorf("super admin did not receive the admin for IPP %s", code)
		}
	}

	result, err := s.serviceLogin(context.Background(), "newadmin@mpp.local", "123", "new-admin-test")
	if err != nil || result.User.Role != id.AdminIPP || result.User.KodeIPP == nil || *result.User.KodeIPP != "2.10.01" {
		t.Fatalf("new admin login failed: %v", err)
	}
	s.call("POST", "/api/v1/admin/pegawai", result.AccessToken, `{"nama":"Operator Baru","email":"newoperator@mpp.local","password":"123","nip":"123456"}`, 201)
	list = s.call("GET", "/api/v1/admin/pegawai", result.AccessToken, "", 200)["data"].([]any)
	if len(list) != 1 {
		t.Fatalf("admin IPP received unexpected employees: %v", list)
	}
	row := list[0].(map[string]any)
	if row["role"] != "operator" || row["kodeIpp"] != "2.10.01" || row["email"] != protector.Hash("email", "newoperator@mpp.local") {
		t.Fatalf("admin IPP received unexpected employee: %+v", row)
	}
	detailPath := "/api/v1/admin/pegawai/" + row["id"].(string)
	detail := record(s.call("GET", detailPath, result.AccessToken, "", 200))
	if detail["id"] != row["id"] || detail["email"] != row["email"] || detail["nip"] != row["nip"] {
		t.Fatal("employee detail differs from the list")
	}
	if detail["statusPenugasan"] != "nonactive" {
		t.Fatal("employee detail should indicate no active assignment")
	}
	s.call("GET", detailPath, admin, "", 404)
	s.call("GET", detailPath, "", "", 401)
	nip, ok := row["nip"].(string)
	if !ok || !strings.HasPrefix(nip, "enc1:") {
		t.Fatal("expected encrypted NIP in employee list")
	}
	body, _ := json.Marshal(map[string]any{"hash": row["email"]})
	if got := s.call("POST", revealPath, result.AccessToken, string(body), 200)["data"]; got != "newoperator@mpp.local" {
		t.Fatal("expected email for operator hash")
	}
	s.call("POST", revealPath, admin, string(body), 404)
	s.call("POST", revealPath, super, string(body), 404)
	const decryptPath = "/api/v1/decrypt"
	nipBody, _ := json.Marshal(map[string]string{"nip": nip})
	response := s.call("POST", decryptPath, result.AccessToken, string(nipBody), 200)
	if response["data"] != "123456" || response["message"] != "Success" {
		t.Fatal("expected decrypted NIP and success message")
	}
	s.call("POST", decryptPath, admin, string(nipBody), 404)
	s.call("POST", decryptPath, super, string(nipBody), 404)
	s.call("POST", decryptPath, "", string(nipBody), 401)
	s.call("POST", decryptPath, result.AccessToken, `{"nip":"123456"}`, 400)
}

func TestShiftNamesAndOverlap(t *testing.T) {
	s := setup(t)
	admin := s.login(s.admin)
	other := s.login(s.other)
	create := func(token, name, start, end string, status int) {
		body, _ := json.Marshal(map[string]string{"nama": name, "jam_mulai": start, "jam_selesai": end})
		s.call("POST", "/api/v1/admin/shift", token, string(body), status)
	}
	create(admin, "Pagi", "08:00", "11:00", 201)
	create(admin, " pagi ", "15:00", "16:00", 409)
	create(admin, "Siang", "10:00", "14:00", 409)
	create(admin, "Same range", "08:00", "11:00", 409)
	create(admin, "Contains", "07:00", "12:00", 409)
	create(admin, "Inside", "09:00", "10:00", 409)
	create(admin, "Siang", "11:00", "14:00", 201)
	create(other, "Pagi", "08:00", "11:00", 201)
	create(admin, "Malam", "22:00", "06:00", 201)
	create(admin, "Dini", "05:00", "07:00", 409)
	create(admin, "Late", "23:00", "01:00", 409)
	create(admin, "Wrap", "21:00", "07:00", 409)
	create(admin, "Subuh", "06:00", "08:00", 201)
	svc := newWorkforceServices(s.db)
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, name := range []string{"Race A", "Race B"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			_, err := svc.CreateShift(actorCtx(s.admin), shiftEntity.ShiftInput{Nama: name, Mulai: "14:00", Selesai: "15:00"})
			results <- err
		}(name)
	}
	wg.Wait()
	close(results)
	success, conflict := 0, 0
	for err := range results {
		var known *apperror.Error
		if err == nil {
			success++
		} else if errors.As(err, &known) && known.Status == 409 {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("race allowed overlap: %d %d", success, conflict)
	}
}

func TestAssignmentResponseOvernight(t *testing.T) {
	s := setup(t)
	adminToken := s.login(s.admin)
	svc := newWorkforceServices(s.db)
	ctx := actorCtx(s.admin)
	nip := "1998040720050510001"
	op, err := svc.CreateEmployee(ctx, pegawaiEntity.OperatorInput{Nama: "Ilham Akbar Syahputra", Email: "night@mpp.local", NIP: &nip, Password: "123"})
	if err != nil {
		t.Fatal(err)
	}
	loket, err := svc.CreateLoket(ctx, loketEntity.LoketInput{Nomor: "2"})
	if err != nil {
		t.Fatal(err)
	}
	shift, err := svc.CreateShift(ctx, shiftEntity.ShiftInput{Nama: "malam", Mulai: "20:00", Selesai: "04:00"})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(shiftEntity.AssignmentInput{PegawaiID: op.ID, LoketID: loket.ID, ShiftID: shift.ID, Hari: []string{"Minggu"}})
	data := record(s.call("POST", "/api/v1/admin/penugasan", adminToken, string(body), 201))
	var ipp string
	if err := s.db.Get(&ipp, "SELECT ipp FROM instansi_perangkat_daerah WHERE kode_ipp='2.12.01'"); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"ipp": ipp, "nama": "Ilham Akbar Syahputra", "nomorLoket": "2", "shift": "malam", "hari": []any{"Minggu"}}
	if len(data) != 6 || data["id"] == nil {
		t.Fatal("unexpected weekly assignment", data)
	}
	for k, v := range want {
		if fmt.Sprint(data[k]) != fmt.Sprint(v) {
			t.Fatalf("%s: got %v want %v", k, data[k], v)
		}
	}
	list := s.call("GET", "/api/v1/admin/penugasan?tanggal=2026-11-15", adminToken, "", 200)["data"].([]any)
	if len(list) != 1 {
		t.Fatal("assignment list missing", list)
	}
	row := list[0].(map[string]any)
	if row["pegawaiId"] != op.ID || row["jamMulai"] != "20:00" || row["jamSelesai"] != "04:00" {
		t.Fatal("unexpected weekly list", row)
	}
	want["hari"] = "Minggu"
	for k, v := range want {
		if fmt.Sprint(row[k]) != fmt.Sprint(v) {
			t.Fatalf("GET %s: got %v want %v", k, row[k], v)
		}
	}

	empty := s.call("GET", "/api/v1/admin/penugasan?tanggal=2026-11-16", adminToken, "", 200)["data"].([]any)
	if len(empty) != 0 {
		t.Fatal("date filter ignored")
	}
	other := s.call("GET", "/api/v1/admin/penugasan", s.login(s.other), "", 200)["data"].([]any)
	if len(other) != 0 {
		t.Fatal("IPP scope leaked")
	}

	s.now, _ = time.Parse(time.RFC3339, "2026-11-16T00:53:31+07:00")
	login := record(s.call("POST", "/api/v1/auth/login", "", `{"email":"NIGHT@mpp.local","password":"123"}`, 200))
	user := login["user"].(map[string]any)
	if len(login) != 7 || len(user) != 11 {
		t.Fatal("unexpected login shape", login)
	}
	expected := map[string]any{"id": op.ID, "email": "night@mpp.local", "nip": nip, "nama": op.Nama, "role": "operator", "kodeIpp": "2.12.01", "ipp": ipp, "shift": "malam", "tanggal": "2026-11-15", "mulai": "2026-11-15T20:00:00+07:00", "selesai": "2026-11-16T04:00:00+07:00"}
	for k, v := range expected {
		if user[k] != v {
			t.Fatalf("login %s: got %v want %v", k, user[k], v)
		}
	}
	if login["jamMasuk"] != "2026-11-16T00:53:31+07:00" || login["expiresAt"] != "2026-11-16T12:53:31+07:00" || login["loketId"] != loket.ID || login["nomorLoket"] != "2" {
		t.Fatal("login clock or counter mismatch", login)
	}
}

func TestRemovedScheduleEndpoint(t *testing.T) {
	s := setup(t)
	for _, route := range s.r.Routes() {
		if route.Method == "GET" && route.Path == "/api/v1/jenis-layanan/:id/jadwal" {
			t.Fatal("removed route still registered")
		}
	}
	w := httptest.NewRecorder()
	s.r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/jenis-layanan/162407/jadwal", nil))
	if w.Code != 405 {
		t.Fatalf("removed endpoint got %d", w.Code)
	}
}

// Fixture composition only: production handlers own independent feature services.
type employeeService = pegawaiService.Service
type counterService = loketService.Service
type scheduleService = shiftpenugasanService.Service
type workforceServices struct {
	employeeService
	counterService
	scheduleService
}

func newWorkforceServices(db *sqlx.DB) workforceServices {
	return workforceServices{pegawaiService.Service{Repo: pegawaiRepo.Repository{DB: db}, Passwords: password.Hasher{Cost: 4}}, loketService.Service{Repo: loketRepo.Repository{DB: db}}, shiftpenugasanService.Service{Repo: shiftpenugasanRepo.Repository{DB: db}}}
}

func TestConcurrentLoginFailures(t *testing.T) {
	s := setup(t)
	var wg sync.WaitGroup
	results := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.serviceLogin(context.Background(), s.admin.Email, "wrong", "parallel-client")
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	unauthorized, limited := 0, 0
	for err := range results {
		var known *apperror.Error
		if !errors.As(err, &known) {
			t.Fatal(err)
		}
		switch known.Status {
		case 401:
			unauthorized++
		case 429:
			limited++
		default:
			t.Fatal(err)
		}
	}
	if unauthorized != 2 || limited != 2 {
		t.Fatalf("failures not serialized: %d %d", unauthorized, limited)
	}
	var count int
	if err := s.redisFailures(&count); err != nil || count != 3 {
		t.Fatal("parallel blocked requests increased count")
	}
}

func TestConcurrentSuccessfulLoginLimit(t *testing.T) {
	s := setup(t)
	var wg sync.WaitGroup
	results := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.serviceLogin(context.Background(), s.admin.Email, testsupport.Password, "parallel-success")
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	success, limited := 0, 0
	for err := range results {
		var known *apperror.Error
		if err == nil {
			success++
		} else if errors.As(err, &known) && known.Status == 429 {
			limited++
		} else {
			t.Fatal(err)
		}
	}
	if success != 3 || limited != 1 {
		t.Fatalf("success limit bypassed: %d %d", success, limited)
	}
	var count int
	if err := s.db.Get(&count, "SELECT count(*) FROM auth_sessions"); err != nil || count != 3 {
		t.Fatal("blocked request created session")
	}
}

func TestUniqueJenisLayanan(t *testing.T) {
	s := setup(t)
	admin := s.login(s.admin)
	other := s.login(s.other)
	create := func(code, name string) string {
		b, _ := json.Marshal(map[string]any{"kode_ipp": code, "jenis_layanan": name, "kuota": 10, "jadwal": []any{}})
		return string(b)
	}
	key := record(s.call("POST", "/api/v1/jenis-layanan", admin, create("2.12.01", "Nama Unik"), 201))["id"].(string)
	s.call("POST", "/api/v1/jenis-layanan", admin, create("2.12.01", "  nAmA Unik  "), 409)
	s.call("POST", "/api/v1/jenis-layanan", other, create("5.02.01", "Nama Unik"), 201)
	another := record(s.call("POST", "/api/v1/jenis-layanan", admin, create("2.12.01", "Nama Lain"), 201))["id"].(string)
	update := `{"kode_ipp":"2.12.01","kode_gerai":"G01","jenis_layanan":"Nama Unik","kuota":10,"jadwal":[]}`
	s.call("PUT", "/api/v1/jenis-layanan/"+key, admin, update, 200)
	s.call("PUT", "/api/v1/jenis-layanan/"+another, admin, update, 409)
	s.call("DELETE", "/api/v1/jenis-layanan/"+key, admin, "", 200)
	s.call("POST", "/api/v1/jenis-layanan", admin, create("2.12.01", "Nama Unik"), 201)
	// Same IPP, same normalized name, two concurrent creates: only one succeeds.
	svc := ca.TypeService{Repo: s.catalog}
	kuota := 10
	jadwal := []cd.Schedule{}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Create(actorCtx(s.admin), cd.TypeInput{KodeIPP: "2.12.01", Nama: "Race Jenis", Kuota: &kuota, Jadwal: &jadwal})
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	success, conflict := 0, 0
	for err := range results {
		var known *apperror.Error
		if err == nil {
			success++
		} else if errors.As(err, &known) && known.Status == 409 {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatal("duplicate race allowed")
	}
}

func TestSchedulesAvailabilityHolidaysAndQuota(t *testing.T) {
	s := setup(t)
	s.now = s.now.Add(time.Second)
	admin := s.login(s.admin)
	super := s.login(s.super)
	const list = "/api/v1/ipp/2.12.01/jenis-layanan?tanggal=2026-11-16"
	const check = "/api/v1/jadwal/available?kode_ipp=2.12.01&jenis_id=162407&tanggal=2026-11-16"
	if kinds := s.call("GET", list, "", "", 200)["data"].([]any); len(kinds) != 0 {
		t.Fatal("draft leaked to public list")
	}
	s.call("GET", "/api/v1/jadwal", "", "", 404)
	s.call("GET", "/api/v1/jadwal/available?kode_ipp=2.12.01&tanggal=2026-11-16", "", "", 400)
	s.call("GET", "/api/v1/jadwal/available?kode_ipp=2.12.01&jenis_id=162407&tanggal=2026-02-30", "", "", 400)
	if _, err := s.db.Exec("UPDATE jenis_layanan SET status_verifikasi='approved',kuota=1 WHERE id='162407'; UPDATE jenis_layanan SET status_verifikasi='approved' WHERE id='536194'"); err != nil {
		t.Fatal(err)
	}
	kinds := s.call("GET", list, "", "", 200)["data"].([]any)
	if len(kinds) != 1 || kinds[0].(map[string]any)["sisaKuota"] != float64(1) {
		t.Fatal("wrong initial quota", kinds)
	}
	available := func(url string, want bool) map[string]any {
		data := record(s.call("GET", url, "", "", 200))
		if data["available"] != want {
			t.Fatal("wrong availability", data)
		}
		return data
	}
	available(check, true)
	available("/api/v1/jadwal/available?kode_ipp=2.12.01&jenis_id=162407&tanggal=2026-11-17", false)
	available("/api/v1/jadwal/available?kode_ipp=2.12.01&jenis_id=162407&tanggal=2026-11-15", false)
	s.call("GET", "/api/v1/jadwal/available?kode_ipp=2.12.01&jenis_id=536194&tanggal=2026-11-16", "", "", 404)
	// Only Super Admin can manage holidays.
	s.call("POST", "/api/v1/admin/hari-libur", "", `{}`, 401)
	s.call("GET", "/api/v1/admin/hari-libur", admin, "", 403)
	s.call("POST", "/api/v1/admin/hari-libur", admin, `{}`, 403)
	s.call("PUT", "/api/v1/admin/hari-libur/missing", admin, `{}`, 403)
	s.call("DELETE", "/api/v1/admin/hari-libur/missing", admin, "", 403)
	s.call("POST", "/api/v1/admin/hari-libur", super, `{"tanggal":"2026-02-30","keterangan":"Invalid"}`, 400)
	s.call("POST", "/api/v1/admin/hari-libur", super, `{"tanggal":"2026-11-16","kode_ipp":"missing","keterangan":"Unknown"}`, 400)
	local := record(s.call("POST", "/api/v1/admin/hari-libur", super, `{"tanggal":"2026-11-16","kode_ipp":"2.12.01","keterangan":"Libur IPP"}`, 201))["id"].(string)
	available(check, false)
	available("/api/v1/jadwal/available?kode_ipp=5.02.01&jenis_id=536194&tanggal=2026-11-16", true)
	s.call("POST", "/api/v1/admin/hari-libur", super, `{"tanggal":"2026-11-16","kode_ipp":"2.12.01","keterangan":"Duplikat"}`, 409)
	holiday := record(s.call("POST", "/api/v1/admin/hari-libur", super, `{"tanggal":"2026-11-16","keterangan":"Libur Global"}`, 201))["id"].(string)
	available("/api/v1/jadwal/available?kode_ipp=5.02.01&jenis_id=536194&tanggal=2026-11-16", false)
	listH := s.call("GET", "/api/v1/admin/hari-libur?kode_ipp=2.12.01&tanggal=2026-11-16", super, "", 200)["data"].([]any)
	if len(listH) != 2 {
		t.Fatal("global or local holiday missing")
	}
	booking := `{"pemohon":{"nama":"Pemohon Dummy","nik":"0000000000000001"},"tanggal_kunjungan":"2026-11-16","layanan_ids":["184526","295731"]}`
	s.call("POST", "/api/v1/pendaftaran", "", booking, 409)
	s.call("PUT", "/api/v1/admin/hari-libur/"+holiday, super, `{"tanggal":"2026-11-18","keterangan":"Dipindah"}`, 200)
	s.call("DELETE", "/api/v1/admin/hari-libur/"+local, super, "", 200)
	available(check, true)
	available("/api/v1/jadwal/available?kode_ipp=2.12.01&jenis_id=162407&tanggal=2026-11-18", false)
	s.call("DELETE", "/api/v1/admin/hari-libur/"+holiday, super, "", 200)
	made := record(s.call("POST", "/api/v1/pendaftaran", "", booking, 201))
	token := made["barcodeToken"].(string)
	available(check, false)
	detail := s.call("GET", list, "", "", 200)["data"].([]any)[0].(map[string]any)
	if detail["kuotaTerpakai"] != float64(1) || detail["sisaKuota"] != float64(0) {
		t.Fatal("multi-service consumed incorrect quota", detail)
	}
	s.call("POST", "/api/v1/pendaftaran", "", booking, 409)
	cancelBody := fmt.Sprintf(`{"manual_code":%q}`, made["manualCode"])
	s.call("POST", "/api/v1/pendaftaran/batal", admin, `{"manual_code":"bad"}`, 400)
	for i := 0; i < 2; i++ {
		out := record(s.call("POST", "/api/v1/pendaftaran/batal", admin, cancelBody, 200))
		if out["status"] != "canceled" {
			t.Fatal("cancel status missing")
		}
	}
	scan := record(s.call("POST", "/api/v1/barcode/scan", "", fmt.Sprintf(`{"barcode_token":%q}`, token), 200))
	if scan["status"] != "canceled" {
		t.Fatal("canceled snapshot changed by scan")
	}
	available(check, true)
	// Last-slot race must allow exactly one successful registration.
	svc := ra.Service{Repo: ri.Repository{DB: s.db}, Now: func() time.Time { return s.now }}
	var request rd.Request
	if err := json.Unmarshal([]byte(booking), &request); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := svc.Create(context.Background(), request); results <- err }()
	}
	wg.Wait()
	close(results)
	success, conflict := 0, 0
	for err := range results {
		var known *apperror.Error
		if err == nil {
			success++
		} else if errors.As(err, &known) && known.Status == 409 {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("quota race: %d %d", success, conflict)
	}
	available(check, false)
}

// Test fixtures insert known challenges; production has no answer/bypass endpoint.
func (s *suite) captcha(client string) (string, string) {
	s.t.Helper()
	key, err := opaque.Generate()
	if err != nil {
		s.t.Fatal(err)
	}
	p, err := pii.Load()
	if err != nil {
		s.t.Fatal(err)
	}
	if err = s.security.SaveCaptcha(context.Background(), key, hashing.Digest(client), p.Hash("captcha", key+":AB23"), s.now, s.now.Add(5*time.Minute)); err != nil {
		s.t.Fatal(err)
	}

	return key, "AB23"
}
func (s *suite) serviceLogin(ctx context.Context, email, password, client string) (id.LoginResult, error) {
	key, answer := s.captcha(client)
	return s.auth.Login(ctx, email, password, client, key, answer)
}

func TestLoginCaptcha(t *testing.T) {
	s := setup(t)
	wOld := httptest.NewRecorder()
	s.r.ServeHTTP(wOld, httptest.NewRequest("GET", "/api/v1/user/auth/captcha", nil))
	if wOld.Code != 404 {
		t.Fatalf("obsolete CAPTCHA route returned %d", wOld.Code)
	}

	send := func(key, answer, client string, status int) map[string]any {
		body, _ := json.Marshal(map[string]string{"email": s.admin.Email, "password": testsupport.Password, "captcha_id": key, "captcha_answer": answer})
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(string(body)))
		req.RemoteAddr = client + ":1234"
		req.SetBasicAuth(s.basic.Username, s.basic.Password)
		req.Header.Set("Content-Type", "application/json")
		s.r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("captcha expected %d got %d: %s", status, w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	// Generation requires Basic auth and never includes the plaintext answer.
	w := httptest.NewRecorder()
	s.r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/auth/captcha", nil))
	if w.Code != 401 {
		t.Fatal("captcha endpoint missing Basic gate")
	}
	req := httptest.NewRequest("GET", "/api/v1/auth/captcha", nil)
	req.SetBasicAuth(s.basic.Username, s.basic.Password)
	w = httptest.NewRecorder()
	s.r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	var generated map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &generated); err != nil {
		t.Fatal(err)
	}
	challenge := record(generated)
	if len(challenge) != 3 || len(challenge["captchaId"].(string)) != 64 {
		t.Fatal("answer leaked or challenge invalid")
	}
	encoded := strings.TrimPrefix(challenge["image"].(string), "data:image/png;base64,")
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	send("", "", "192.0.2.1", 400)
	key, _ := s.captcha("192.0.2.1")
	send(key, "ZZZZ", "192.0.2.1", 400)
	send(key, "AB23", "192.0.2.1", 400)
	var count int
	if err = s.db.Get(&count, "SELECT count(*) FROM auth_login_limit"); err != nil || count != 0 {
		t.Fatal("captcha failure counted as password failure")
	}
	key, _ = s.captcha("192.0.2.1")
	send(key, "ab23", "192.0.2.1", 200)
	send(key, "AB23", "192.0.2.1", 400)
	key, _ = s.captcha("192.0.2.1")
	send(key, "AB23", "203.0.113.1", 400)
	send(key, "AB23", "192.0.2.1", 200)
	key, _ = s.captcha("192.0.2.1")
	s.now = s.now.Add(5 * time.Minute)
	send(key, "AB23", "192.0.2.1", 400)
	// A challenge cannot produce two sessions through parallel submissions.
	key, _ = s.captcha("parallel-captcha")
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.auth.Login(context.Background(), s.admin.Email, testsupport.Password, "parallel-captcha", key, "AB23")
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	success, invalid := 0, 0
	for err := range results {
		var known *apperror.Error
		if err == nil {
			success++
		} else if errors.As(err, &known) && known.Status == 400 {
			invalid++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || invalid != 1 {
		t.Fatal("captcha replay race allowed")
	}
	// Used challenges remain in issuance counts, so consuming them cannot bypass the cap.
	client := hashing.Digest("issuance-test")
	repo := s.security
	for i := 0; i < 60; i++ {
		if err := repo.SaveCaptcha(context.Background(), fmt.Sprintf("issued-%d", i), client, "hash", s.now, s.now.Add(5*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 60; i++ {
		_ = repo.ConsumeCaptcha(context.Background(), fmt.Sprintf("issued-%d", i), client, "wrong", s.now)
	}

	err = repo.SaveCaptcha(context.Background(), "too-many", client, "hash", s.now, s.now.Add(5*time.Minute))
	var known *apperror.Error
	if !errors.As(err, &known) || known.Status != 429 {
		t.Fatal("captcha issuance unbounded", err)
	}
}

func (s *suite) redisFailures(value *int) error {
	keys, err := s.security.Client.Keys(context.Background(), s.security.Prefix+":{login:*}:state").Result()
	if err != nil {
		return err
	}
	*value = 0
	for _, key := range keys {
		n, err := s.security.Client.HGet(context.Background(), key, "f").Int()
		if err != nil {
			return err
		}
		*value += n
	}
	return nil
}

func TestRoleCRUD(t *testing.T) {
	s := setup(t)
	const roles = "/api/v1/admin/role"
	const detail = roles + "/auditor"
	super := s.login(s.super)
	admin := s.login(s.admin)

	s.call("GET", roles, "", "", 401)
	s.call("GET", roles, admin, "", 403)
	s.call("GET", roles, super, "", 200)
	s.call("POST", roles, admin, `{"kode":"auditor","nama":"Auditor"}`, 403)
	s.call("POST", roles, super, `{"kode":"auditor","nama":"Auditor"}`, 201)
	s.call("POST", roles, super, `{"kode":"auditor","nama":"Auditor"}`, 409)
	s.call("GET", detail, super, "", 404)
	updated := record(s.call("PUT", detail, super, `{"nama":"Auditor Internal"}`, 200))
	if updated["kode"] != "auditor" || updated["nama"] != "Auditor Internal" {
		t.Fatal("unexpected role after update", updated)
	}
	s.call("DELETE", roles+"/operator", super, "", 409)
	s.call("DELETE", detail, super, "", 200)
	s.call("DELETE", detail, super, "", 404)
}
