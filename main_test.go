package main

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMatchPath(t *testing.T) {
	cases := []struct {
		pattern, actual string
		want            bool
	}{
		{"/SEP/2.0/insert", "/SEP/2.0/insert", true},
		{"/Peserta/nokartu/{noKartu}/tglSEP/{tglSEP}", "/peserta/nokartu/123/tglsep/2026-01-01", true},
		{"/Peserta/nokartu/{noKartu}", "/Peserta/nik/123", false},
		{"/ref/poli/{param}", "/ref/poli", false},
	}
	for _, c := range cases {
		if got := matchPath(c.pattern, c.actual); got != c.want {
			t.Errorf("matchPath(%q,%q)=%v want %v", c.pattern, c.actual, got, c.want)
		}
	}
}

func TestHmacSignatureVector(t *testing.T) {
	// Vektor dari katalog resmi WS BPJS: message "aaa", key "bbb".
	got := hmacSignature("aaa", "bbb")
	want := "20BKS3PWnD3XU4JbSSZvVlGi2WWnDa8Sv9uHJ+wsELA="
	if got != want {
		t.Fatalf("hmacSignature = %q, want %q", got, want)
	}
	if !validateSignature("1234", "pwd", "433223232", generateSignature("1234", "pwd", "433223232")) {
		t.Fatal("validateSignature harus menerima signature yang benar")
	}
	if validateSignature("1234", "pwd", "433223232", "salah") {
		t.Fatal("validateSignature harus menolak signature yang salah")
	}
}

func TestEnvelopeConventions(t *testing.T) {
	s := &server{encrypt: false}
	read := func(service string) map[string]any {
		rec := httptest.NewRecorder()
		s.writeEnvelope(rec, 200, service, map[string]any{"ok": true}, "200", "OK", "123", "mock-cons-id", "mock-secret-key", "0301R001")
		var v map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}

	v := read("vclaim")
	if _, ok := v["metaData"].(map[string]any)["code"].(string); !ok {
		t.Fatal("VClaim harus memakai metaData dengan code string")
	}
	a := read("antrean_rs")
	if _, ok := a["metadata"].(map[string]any)["code"].(float64); !ok {
		t.Fatal("Antrean harus memakai metadata dengan code number")
	}
	af := read("antrean_fktp")
	if _, ok := af["metadata"].(map[string]any)["code"].(float64); !ok {
		t.Fatal("Antrean FKTP harus memakai metadata dengan code number")
	}
	p := read("pcare")
	if _, ok := p["metaData"].(map[string]any)["code"].(float64); !ok {
		t.Fatal("PCare harus memakai metaData dengan code number")
	}
}

func TestLZStringCharset(t *testing.T) {
	in := `{"peserta":{"nama":"PESERTA SIMULASI","umur":"35 tahun"}}`
	out := compressToEncodedURIComponent(in)
	if out == "" {
		t.Fatal("hasil kompresi kosong")
	}
	for _, r := range out {
		if !strings.ContainsRune(keyStrURISafe, r) {
			t.Fatalf("karakter %q di luar charset URI-safe", r)
		}
	}
	if compressToEncodedURIComponent(in) != out {
		t.Fatal("kompresi harus deterministik")
	}
}

func newTestServer(t *testing.T) *server {
	t.Helper()
	spec, err := loadSpec()
	if err != nil {
		t.Fatal(err)
	}
	s := &server{spec: spec, fixtures: map[string]any{}, encrypt: false}
	for service, svc := range spec.Services {
		for _, prefix := range svc.Prefixes {
			for _, ep := range svc.Endpoints {
				s.routes = append(s.routes, route{service: service, prefix: prefix, ep: ep})
			}
		}
	}
	return s
}

func TestMethodNotAllowedAndServiceRoot(t *testing.T) {
	s := newTestServer(t)
	call := func(method, target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		s.handle(rec, httptest.NewRequest(method, target, nil))
		return rec
	}

	// POST ke endpoint GET -> 405 dengan info method yang benar.
	rec := call("POST", "/antreanfktp/auth")
	if rec.Code != 405 || !strings.Contains(rec.Body.String(), "GET") {
		t.Fatalf("harus 405 dan menyebut GET, dapat %d %s", rec.Code, rec.Body.String())
	}

	// Root service -> ringkasan, bukan 404.
	rec = call("GET", "/vclaim-rest")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"service": "VClaim"`) {
		t.Fatalf("root service: %d %s", rec.Code, rec.Body.String())
	}

	// Path tidak dikenal tetap 404.
	rec = call("GET", "/tidak-ada")
	if rec.Code != 404 {
		t.Fatalf("path asing harus 404, dapat %d", rec.Code)
	}
}

func TestRekamMedisGzipEncryption(t *testing.T) {
	consID, secret, kode := "c", "s", "0301R001"
	plain := `{"status":"tes"}`
	enc, err := encryptResponseGzip(consID, secret, kode, plain)
	if err != nil {
		t.Fatal(err)
	}
	kh := sha256.Sum256([]byte(consID + secret + kode))
	block, _ := aes.NewCipher(kh[:])
	ct, _ := base64.StdEncoding.DecodeString(enc)
	pt := make([]byte, len(ct))
	cipher.NewCBCDecrypter(block, kh[:16]).CryptBlocks(pt, ct)
	pad := int(pt[len(pt)-1])
	pt = pt[:len(pt)-pad]
	zr, err := gzip.NewReader(bytes.NewReader(pt))
	if err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(zr)
	if string(out) != plain {
		t.Fatalf("hasil dekripsi %q, mau %q", out, plain)
	}
}

func TestResepMasaBerlaku(t *testing.T) {
	state.reset()
	// SEP lama (lebih dari 15 hari) -> resep ditolak.
	state.putSep(map[string]any{"noSep": "SEP-LAMA", "tglSep": time.Now().AddDate(0, 0, -20).Format("2006-01-02")})
	ep := Endpoint{Key: "simpan_resep", Label: "Simpan Resep", Method: "POST", Path: "/sjpresep/v3/insert"}
	if got, ok := dynamicResponse("apotek", ep, "", nil, map[string]any{"noSep": "SEP-LAMA", "noResep": "R1"}); !ok {
		t.Fatal("harus tertangani")
	} else if me, isErr := got.(*mockError); !isErr || me.Code != 201 {
		t.Fatalf("resep SEP lama harus ditolak 201, dapat %v", got)
	}

	// SEP baru -> resep diterima.
	state.putSep(map[string]any{"noSep": "SEP-BARU", "tglSep": time.Now().Format("2006-01-02")})
	if got, _ := dynamicResponse("apotek", ep, "", nil, map[string]any{"noSep": "SEP-BARU", "noResep": "R2"}); got == nil {
		t.Fatal("resep SEP baru harus diterima")
	} else if _, isErr := got.(*mockError); isErr {
		t.Fatalf("resep SEP baru tidak boleh error: %v", got)
	}
	state.reset()
}

func TestCredentialRegistry(t *testing.T) {
	cl := credentials.issue("unit-test")
	if cl.ConsID == "" || cl.SecretKey == "" || cl.UserKey == "" || cl.PCareUser == "" {
		t.Fatal("kredensial terbitan tidak lengkap")
	}
	if got, ok := credentials.byConsID(cl.ConsID); !ok || got.SecretKey != cl.SecretKey {
		t.Fatal("kredensial terbitan harus bisa dicari berdasarkan Cons ID")
	}
	if !credentials.validPCareAuth(pcareAuthorization(cl)) {
		t.Fatal("X-authorization dari kredensial terbitan harus valid")
	}
	if credentials.validPCareAuth("c2FsYWg6c2FsYWg6OTk5") {
		t.Fatal("X-authorization asing harus ditolak")
	}
	tok := credentials.issueToken()
	if !credentials.validToken(tok) {
		t.Fatal("token terbitan harus valid")
	}
	if credentials.validToken("TIDAK-ADA") {
		t.Fatal("token asing harus ditolak")
	}
}

func TestHandleScenariosAndAdmin(t *testing.T) {
	s := newTestServer(t)
	call := func(method, target, body string) *httptest.ResponseRecorder {
		var rd io.Reader
		if body != "" {
			rd = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, target, rd)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		s.handle(rec, req)
		return rec
	}

	if rec := call("GET", "/vclaim-rest/referensi/propinsi?scenario=html", ""); rec.Code != 500 || !strings.Contains(rec.Body.String(), "<html>") {
		t.Fatalf("scenario html: code=%d", rec.Code)
	}
	if rec := call("GET", "/vclaim-rest/referensi/propinsi?scenario=maintenance", ""); rec.Code != 503 {
		t.Fatalf("scenario maintenance: code=%d", rec.Code)
	}
	if rec := call("POST", "/antreanrs/antrean/add?scenario=empty", "{}"); !strings.Contains(rec.Body.String(), `"response": ""`) {
		t.Fatalf("scenario empty: %s", rec.Body.String())
	}
	if rec := call("GET", "/vclaim-rest/referensi/propinsi?scenario=error", ""); !strings.Contains(rec.Body.String(), `"201"`) {
		t.Fatalf("scenario error: %s", rec.Body.String())
	}

	call("POST", "/__admin/reset", "")
	sepBody := fmt.Sprintf(`{"request":{"t_sep":{"noKartu":"0001234567890","tglSep":%q,"jnsPelayanan":"2","poli":{"tujuan":"INT"}}}}`, time.Now().Format("2006-01-02"))
	if rec := call("POST", "/vclaim-rest/SEP/2.0/insert", sepBody); !strings.Contains(rec.Body.String(), `"noSep"`) {
		t.Fatalf("insert SEP: %s", rec.Body.String())
	}
	if rec := call("GET", "/__admin/state", ""); !strings.Contains(rec.Body.String(), `"sep": 1`) {
		t.Fatalf("state setelah insert: %s", rec.Body.String())
	}
	call("POST", "/__admin/reset", "")
	if rec := call("GET", "/__admin/state", ""); !strings.Contains(rec.Body.String(), `"sep": 0`) {
		t.Fatalf("state setelah reset: %s", rec.Body.String())
	}
	if rec := call("GET", "/__admin/state/detail", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"bed"`) {
		t.Fatalf("state detail: %d %s", rec.Code, rec.Body.String())
	}
}
