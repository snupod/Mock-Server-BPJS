package main

// Server simulasi Web Service BPJS Kesehatan.
// Meniru mekanisme nyata: validasi header signature, envelope metaData,
// dan response terenkripsi (LZString + AES-256-CBC).
//
// Jalankan: go run . -port 8080
// Dump data semua endpoint: go run . -dump dump

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

//go:embed spec/endpoints.json
var specFS embed.FS

//go:embed ui.html static
var uiFS embed.FS

type Field struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Placeholder string `json:"placeholder"`
	Default     string `json:"default"`
}

type Endpoint struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Method  string   `json:"method"`
	Path    string   `json:"path"`
	Params  []Field  `json:"params,omitempty"`
	Body    []Field  `json:"body,omitempty"`
	Headers []string `json:"headers,omitempty"`
}

type Service struct {
	Label     string     `json:"label"`
	Prefixes  []string   `json:"prefixes"`
	Endpoints []Endpoint `json:"endpoints"`
}

type Spec struct {
	Services map[string]Service `json:"services"`
}

type route struct {
	service string
	prefix  string
	ep      Endpoint
}

type server struct {
	spec      Spec
	routes    []route
	fixtures  map[string]any
	consID    string
	secretKey string
	userKey   string
	ppkCode   string
	strict    bool
	encrypt   bool
}

func loadSpec() (Spec, error) {
	data, err := specFS.ReadFile("spec/endpoints.json")
	if err != nil {
		return Spec{}, err
	}
	var s Spec
	err = json.Unmarshal(data, &s)
	return s, err
}

func matchPath(pattern, actual string) bool {
	ps := strings.Split(strings.Trim(pattern, "/"), "/")
	as := strings.Split(strings.Trim(actual, "/"), "/")
	if len(ps) != len(as) {
		return false
	}
	for i := range ps {
		if strings.HasPrefix(ps[i], "{") && strings.HasSuffix(ps[i], "}") {
			continue
		}
		if !strings.EqualFold(ps[i], as[i]) {
			return false
		}
	}
	return true
}

func (s *server) find(method, urlPath string) (rt route, rest string, ok bool, allowed []string) {
	for _, r := range s.routes {
		if !strings.HasPrefix(strings.ToLower(urlPath), strings.ToLower(r.prefix)) {
			continue
		}
		rest := urlPath[len(r.prefix):]
		if rest != "" && !strings.HasPrefix(rest, "/") {
			continue
		}
		if !matchPath(r.ep.Path, rest) {
			continue
		}
		allowed = append(allowed, r.ep.Method)
		if strings.EqualFold(r.ep.Method, method) || method == http.MethodHead {
			return r, rest, true, nil
		}
	}
	return route{}, "", false, allowed
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// serviceAt mengenali root prefix sebuah service (mis. /vclaim-rest).
func (s *server) serviceAt(urlPath string) (Service, string, bool) {
	trimmed := strings.TrimRight(urlPath, "/")
	for _, svc := range s.spec.Services {
		for _, prefix := range svc.Prefixes {
			if strings.EqualFold(trimmed, prefix) {
				return svc, prefix, true
			}
		}
	}
	return Service{}, "", false
}

// validatePathParams memastikan setiap placeholder path terisi.
func validatePathParams(ep Endpoint, rest string) *mockError {
	ps := strings.Split(strings.Trim(ep.Path, "/"), "/")
	as := strings.Split(strings.Trim(rest, "/"), "/")
	for i, seg := range ps {
		if i >= len(as) {
			break
		}
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") && strings.TrimSpace(as[i]) == "" {
			return fail(201, "Parameter %s tidak boleh kosong.", strings.Trim(seg, "{}"))
		}
	}
	return nil
}

func header(r *http.Request, name string) string {
	return r.Header.Get(name)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

// envelopeField menentukan nama field metadata dan tipe code per service.
func envelopeField(service string) (field string, numeric bool) {
	lower := service == "antrean_rs" || service == "antrean_fktp" || service == "aplicares" || service == "ws_rekam_medis"
	numeric = lower || service == "pcare" || service == "icare"
	field = "metaData"
	if lower {
		field = "metadata"
	}
	return field, numeric
}

// writeEnvelope menulis response bergaya BPJS dengan konvensi per service:
// - Antrean RS/FKTP, Aplicares, Rekam Medis: "metadata" (huruf kecil), code angka
// - PCare/i-Care: "metaData", code angka
// - VClaim/Apotek: "metaData", code string
func (s *server) writeEnvelope(w http.ResponseWriter, status int, service string, inner any, code, msg, timestamp, consID, secretKey, kodeRS string) {
	field, numeric := envelopeField(service)

	var codeVal any = code
	if numeric {
		if n, err := strconv.Atoi(code); err == nil {
			codeVal = n
		}
	}

	env := map[string]any{field: map[string]any{"code": codeVal, "message": msg}}
	if inner == nil {
		env["response"] = nil
	} else if s.encrypt {
		plain, err := json.Marshal(inner)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var enc string
		if service == "ws_rekam_medis" {
			// Rekam Medis: gZip + AES dengan key consId+secretKey+kodeRS.
			enc, err = encryptResponseGzip(consID, secretKey, kodeRS, string(plain))
		} else {
			enc, err = encryptResponse(consID, secretKey, timestamp, string(plain))
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		env["response"] = enc
	} else {
		env["response"] = inner
	}
	writeJSON(w, status, env)
}

// writeEnvelopeEmpty meniru response BPJS yang berisi string kosong.
func (s *server) writeEnvelopeEmpty(w http.ResponseWriter, service string) {
	field, numeric := envelopeField(service)
	var codeVal any = "200"
	if numeric {
		codeVal = 200
	}
	writeJSON(w, http.StatusOK, map[string]any{
		field:      map[string]any{"code": codeVal, "message": "OK"},
		"response": "",
	})
}

func (s *server) handle(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	rec := &statusRecorder{ResponseWriter: w}
	w = rec
	serviceName := ""
	defer func() {
		if loggablePath(r.URL.Path) {
			reqLogs.add(logEntry{Time: nowLogTime(), Service: serviceName, Method: r.Method, Path: r.URL.Path, Status: rec.status})
		}
	}()

	if r.URL.Path == "/" || r.URL.Path == "/ui" || r.URL.Path == "/index.html" {
		serveEmbedded(w, "ui.html", "text/html; charset=utf-8")
		return
	}
	if strings.HasPrefix(r.URL.Path, "/static/") {
		name := strings.TrimPrefix(r.URL.Path, "/")
		ctype := "application/octet-stream"
		switch {
		case strings.HasSuffix(name, ".js"):
			ctype = "application/javascript; charset=utf-8"
		case strings.HasSuffix(name, ".css"):
			ctype = "text/css; charset=utf-8"
		}
		serveEmbedded(w, name, ctype)
		return
	}
	if r.URL.Path == "/__spec" {
		writeJSON(w, http.StatusOK, s.spec)
		return
	}
	if r.URL.Path == "/health" {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().Format(time.RFC3339)})
		return
	}
	if r.URL.Path == "/__admin/reset" && r.Method == http.MethodPost {
		state.reset()
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "message": "state direset"})
		return
	}
	if r.URL.Path == "/__admin/state" {
		writeJSON(w, http.StatusOK, state.summary())
		return
	}
	if r.URL.Path == "/__admin/state/detail" {
		writeJSON(w, http.StatusOK, state.details())
		return
	}
	if r.URL.Path == "/__admin/logs" {
		writeJSON(w, http.StatusOK, map[string]any{"logs": reqLogs.list()})
		return
	}
	if r.URL.Path == "/__admin/master" {
		writeJSON(w, http.StatusOK, map[string]any{
			"dokter": dokterList, "poli": poliList, "pasien": pasienList,
			"rujukan": rujukanList, "spri": spriList, "kamar": state.bedList(),
		})
		return
	}
	if r.URL.Path == "/__admin/clients" {
		if r.Method == http.MethodPost {
			var req struct {
				Name string `json:"name"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			cl := credentials.issue(req.Name)
			log.Printf("kredensial baru diterbitkan: %s (%s)", cl.Name, cl.ConsID)
			writeJSON(w, http.StatusCreated, cl)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"clients": credentials.list()})
		return
	}

	rt, rest, ok, allowed := s.find(r.Method, r.URL.Path)
	if ok {
		serviceName = s.spec.Services[rt.service].Label
	}
	if !ok {
		if len(allowed) > 0 {
			methods := strings.Join(uniqueStrings(allowed), ", ")
			log.Printf("%-6s %-55s -> 405 (gunakan %s)", r.Method, r.URL.Path, methods)
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{
				"metaData": map[string]string{"code": "405", "message": "Method " + r.Method + " tidak diizinkan untuk endpoint ini. Gunakan: " + methods},
			})
			return
		}
		// Root sebuah service: tampilkan ringkasannya.
		if svc, prefix, okSvc := s.serviceAt(r.URL.Path); okSvc {
			writeJSON(w, http.StatusOK, map[string]any{"service": svc.Label, "prefix": prefix, "endpoints": len(svc.Endpoints)})
			return
		}
		log.Printf("%-6s %-55s -> 404 (endpoint tidak ada di spec)", r.Method, r.URL.Path)
		writeJSON(w, http.StatusNotFound, map[string]any{
			"metaData": map[string]string{"code": "404", "message": "Endpoint tidak ditemukan pada server simulasi"},
		})
		return
	}

	consID := header(r, "x-cons-id")
	timestamp := header(r, "x-timestamp")
	signature := header(r, "x-signature")
	userKey := header(r, "user_key")
	if timestamp == "" {
		timestamp = strconv.FormatInt(time.Now().Unix(), 10)
	}

	// Kredensial efektif: milik client yang terdaftar di registry server.
	effConsID, effSecret, effKodeRS := s.consID, s.secretKey, s.ppkCode
	if cl, ok := credentials.byConsID(consID); ok {
		effConsID, effSecret = cl.ConsID, cl.SecretKey
		if cl.PPKCode != "" {
			effKodeRS = cl.PPKCode
		}
	}

	// Validasi parameter path (placeholder tidak boleh kosong).
	if me := validatePathParams(rt.ep, rest); me != nil {
		s.writeEnvelope(w, http.StatusOK, rt.service, nil, strconv.Itoa(me.Code), me.Message, timestamp, effConsID, effSecret, effKodeRS)
		return
	}

	if s.strict {
		cl, found := credentials.byConsID(consID)
		if !found || !validateSignature(consID, cl.SecretKey, timestamp, signature) {
			log.Printf("%-6s %-55s -> 401 (signature/cons-id tidak valid)", r.Method, r.URL.Path)
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"metaData": map[string]string{"code": "201", "message": "Cons ID / Signature tidak valid"},
			})
			return
		}
		if userKey != cl.UserKey {
			log.Printf("%-6s %-55s -> 401 (user key tidak valid)", r.Method, r.URL.Path)
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"metaData": map[string]string{"code": "201", "message": "User Key tidak valid"},
			})
			return
		}
		// Toleransi jam maksimal 2 menit (terbukti dari panduan error VClaim).
		if tsInt, err := strconv.ParseInt(timestamp, 10, 64); err != nil || time.Since(time.Unix(tsInt, 0)).Abs() > 2*time.Minute {
			log.Printf("%-6s %-55s -> 401 (timestamp tidak valid)", r.Method, r.URL.Path)
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"metaData": map[string]string{"code": "201", "message": "Timestamp tidak valid atau kedaluwarsa (selisih maks 2 menit)"},
			})
			return
		}
	}

	// Autentikasi per service (selalu aktif, meniru server BPJS).
	switch rt.service {
	case "pcare":
		if !credentials.validPCareAuth(header(r, "x-authorization")) {
			s.writeEnvelope(w, http.StatusUnauthorized, rt.service, nil, "401", "Authorization PCare tidak valid", timestamp, effConsID, effSecret, effKodeRS)
			return
		}
	case "antrean_fktp":
		if strings.HasSuffix(strings.ToLower(rt.ep.Path), "/auth") {
			if header(r, "x-username") == "" || header(r, "x-password") == "" {
				s.writeEnvelope(w, http.StatusOK, rt.service, nil, "201", "Username atau Password Tidak Sesuai", timestamp, effConsID, effSecret, effKodeRS)
				return
			}
		} else if !credentials.validToken(header(r, "x-token")) {
			s.writeEnvelope(w, http.StatusOK, rt.service, nil, "201", "Token Expired", timestamp, effConsID, effSecret, effKodeRS)
			return
		}
	case "antrean_rs":
		if strings.HasSuffix(strings.ToLower(rt.ep.Path), "/rs/token") && (header(r, "x-username") == "" || header(r, "x-password") == "") {
			s.writeEnvelope(w, http.StatusUnauthorized, rt.service, nil, "401", "Username/password wajib diisi", timestamp, effConsID, effSecret, effKodeRS)
			return
		}
	}

	// Skenario gangguan & delay untuk pengujian: ?scenario=html|maintenance|empty|error&delay=500
	if d := r.URL.Query().Get("delay"); d != "" {
		if ms, err := strconv.Atoi(d); err == nil && ms > 0 {
			if ms > 10000 {
				ms = 10000
			}
			time.Sleep(time.Duration(ms) * time.Millisecond)
		}
	}
	switch strings.ToLower(r.URL.Query().Get("scenario")) {
	case "html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, "<!DOCTYPE html><html><head><title>504 Gateway Time-out</title></head><body><h1>504 Gateway Time-out</h1><p>Simulasi halaman HTML error dari server BPJS.</p></body></html>")
		log.Printf("%-6s %-55s -> 500 (scenario html)", r.Method, r.URL.Path)
		return
	case "maintenance":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprint(w, "<!DOCTYPE html><html><head><title>503 Service Unavailable</title></head><body><h1>503 Service Unavailable</h1><p>Simulasi maintenance server BPJS.</p></body></html>")
		log.Printf("%-6s %-55s -> 503 (scenario maintenance)", r.Method, r.URL.Path)
		return
	case "empty":
		s.writeEnvelopeEmpty(w, rt.service)
		log.Printf("%-6s %-55s -> 200 (scenario empty)", r.Method, r.URL.Path)
		return
	}

	// Baca body untuk endpoint non-GET (dipakai perilaku stateful).
	var body any
	if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Body != nil {
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if len(bytes.TrimSpace(raw)) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				if strings.Contains(strings.ToLower(header(r, "content-type")), "json") {
					writeJSON(w, http.StatusOK, map[string]any{"metaData": map[string]string{"code": "201", "message": "Format JSON tidak valid"}})
					return
				}
				body = string(raw)
			}
		}
	}

	var inner any
	if d, ok := dynamicResponse(rt.service, rt.ep, rest, r.URL.Query(), body); ok {
		if me, isErr := d.(*mockError); isErr {
			status := http.StatusOK
			if me.Code == 401 {
				status = http.StatusUnauthorized
			}
			s.writeEnvelope(w, status, rt.service, nil, strconv.Itoa(me.Code), me.Message, timestamp, effConsID, effSecret, effKodeRS)
			log.Printf("%-6s %-55s -> %d %s", r.Method, r.URL.Path, me.Code, me.Message)
			return
		}
		inner = d
	} else {
		inner = s.responseFor(rt.service, rt.ep, rest, r.URL.Query())
	}
	envCode, envMsg := "200", "OK"
	if strings.EqualFold(r.URL.Query().Get("scenario"), "error") {
		envCode = "201"
		envMsg = "Simulasi error dari server bayangan"
		inner = map[string]any{"message": "Simulasi error", "endpoint": rt.ep.Label, "path": rt.ep.Path}
	}
	// Endpoint sisi RS (/rs/*) mengembalikan JSON biasa seperti server RS nyata.
	rsSide := rt.service == "antrean_rs" && strings.HasPrefix(strings.ToLower(rt.ep.Path), "/rs/")
	if rsSide {
		writeJSON(w, http.StatusOK, inner)
		log.Printf("%-6s %-55s -> 200 (plain, %s)", r.Method, r.URL.Path, rt.ep.Label)
		return
	}

	s.writeEnvelope(w, http.StatusOK, rt.service, inner, envCode, envMsg, timestamp, effConsID, effSecret, effKodeRS)
	log.Printf("%-6s %-55s -> 200 (encrypted=%v, %s, %s)", r.Method, r.URL.Path, s.encrypt, rt.ep.Label, time.Since(start).Round(time.Millisecond))
}

func serveEmbedded(w http.ResponseWriter, name, ctype string) {
	b, err := uiFS.ReadFile(name)
	if err != nil {
		http.Error(w, "file tidak ditemukan", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", ctype)
	_, _ = w.Write(b)
}

func main() {
	port := flag.Int("port", 8080, "port server")
	host := flag.String("host", "127.0.0.1", "host/alamat bind")
	consID := flag.String("cons-id", "mock-cons-id", "Consumer ID yang diharapkan")
	secretKey := flag.String("secret-key", "mock-secret-key", "Consumer Secret untuk validasi signature")
	userKey := flag.String("user-key", "mock-user-key", "User Key yang diharapkan (opsional)")
	pcareUser := flag.String("pcare-user", "mock-pcare", "Username PCare")
	pcarePass := flag.String("pcare-pass", "mock-pass", "Password PCare")
	pcareApp := flag.String("pcare-app", "095", "Kode aplikasi PCare")
	kodeRS := flag.String("kode-rs", "0301R001", "Kode PPK/RS untuk enkripsi Rekam Medis")
	strict := flag.Bool("strict", true, "validasi signature/cons-id/user_key seperti server asli (set false untuk melonggarkan)")
	encrypt := flag.Bool("encrypt", true, "enkripsi response (LZString + AES-256-CBC)")
	dumpDir := flag.String("dump", "", "dump data simulasi semua endpoint ke folder lalu keluar")
	flag.Parse()

	spec, err := loadSpec()
	if err != nil {
		log.Fatalf("gagal memuat spec: %v", err)
	}

	// Kredensial awal milik server (bisa ditambah lewat /__admin/clients).
	credentials.add(Client{
		Name: "default", ConsID: *consID, SecretKey: *secretKey, UserKey: *userKey,
		PCareUser: *pcareUser, PCarePass: *pcarePass, PCareApp: *pcareApp, PPKCode: *kodeRS,
	})

	s := &server{spec: spec, fixtures: loadFixtures(), consID: *consID, secretKey: *secretKey, userKey: *userKey, ppkCode: *kodeRS, strict: *strict, encrypt: *encrypt}
	for service, svc := range spec.Services {
		for _, prefix := range svc.Prefixes {
			for _, ep := range svc.Endpoints {
				s.routes = append(s.routes, route{service: service, prefix: prefix, ep: ep})
			}
		}
	}

	if *dumpDir != "" {
		if err := dumpAll(s, *dumpDir); err != nil {
			log.Fatalf("gagal dump: %v", err)
		}
		return
	}

	addr := fmt.Sprintf("%s:%d", *host, *port)
	log.Printf("BPJS Mock Server di http://%s", addr)
	log.Printf("%d service, %d endpoint, %d route | strict=%v encrypt=%v", len(spec.Services), countEndpoints(spec), len(s.routes), *strict, *encrypt)
	log.Fatal(http.ListenAndServe(addr, http.HandlerFunc(s.handle)))
}

func countEndpoints(spec Spec) int {
	n := 0
	for _, svc := range spec.Services {
		n += len(svc.Endpoints)
	}
	return n
}

// queryVal mengembalikan nilai query pertama (atau default).
func queryVal(q url.Values, key, def string) string {
	if v := q.Get(key); v != "" {
		return v
	}
	return def
}
