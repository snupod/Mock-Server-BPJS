package main

// Perilaku stateful dan validasi agar mock menyerupai server BPJS:
// SEP yang dibuat bisa dicari/diubah/dihapus, antrean bisa diambil/
// dipanggil/dibatalkan/check-in dengan Task ID, bed Aplicares bisa
// di-update, dan resep Apotek tersimpan.

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// mockError adalah response error bergaya BPJS:
// {"metaData":{"code":"...","message":"..."},"response":null}
type mockError struct {
	Code    int
	Message string
}

func (e *mockError) Error() string { return e.Message }

func fail(code int, format string, args ...any) *mockError {
	return &mockError{Code: code, Message: fmt.Sprintf(format, args...)}
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// knownCards: nomor kartu/NIK contoh -> status aktif (meniru data peserta simulator).
var knownCards = map[string]bool{
	"0001234567890":    true,
	"0001234567891":    false,
	"3201010101010001": true,
	"3201010101010002": false,
}

type antreanItem struct {
	KodeBooking string
	Poli        string
	Nomor       int
	Status      string // menunggu, dipanggil, checkin, batal
	NoKartu     string
	Tgl         string
}

type mockState struct {
	mu          sync.Mutex
	seps        map[string]map[string]any
	antrean     map[string]*antreanItem
	order       []string
	called      int
	tasks       map[string]map[string]string
	beds        map[string]map[string]any
	resep       map[string]map[string]any
	pendaftaran map[string]bool
}

var state = newMockState()

func defaultBeds() map[string]map[string]any {
	type room struct {
		kode, nama, kelas              string
		kapasitas, tersedia, pria, wan int
	}
	rooms := []room{
		{"VIP-01", "RUANG CEMPAKA VIP 1", "VIP", 5, 3, 2, 1},
		{"VIP-02", "RUANG CEMPAKA VIP 2", "VIP", 5, 3, 2, 1},
		{"NICU-01", "NEONATAL ICU", "NICU", 4, 1, 0, 0},
		{"ICU-01", "INTENSIVE CARE UNIT", "ICU", 6, 2, 1, 1},
		{"HCU-01", "HIGH CARE UNIT", "ICU", 8, 3, 1, 2},
		{"PICU-01", "PEDIATRIC ICU", "ICU", 4, 1, 0, 1},
		{"K1-01", "RUANG MAWAR KELAS 1", "KL1", 12, 4, 2, 2},
		{"K1-02", "RUANG MELATI KELAS 1", "KL1", 12, 5, 3, 2},
		{"K2-01", "RUANG ANGGREK KELAS 2", "KL2", 20, 8, 4, 4},
		{"K2-02", "RUANG TULIP KELAS 2", "KL2", 20, 6, 3, 3},
		{"K3-01", "RUANG FLAMBOYAN KELAS 3", "KL3", 30, 10, 5, 5},
		{"K3-02", "RUANG BOUGENVILLE KELAS 3", "KL3", 30, 12, 6, 6},
		{"ISO-01", "RUANG ISOLASI", "KL3", 6, 2, 1, 1},
		{"BED-01", "BANGSAL BEDAH PRIA", "KL2", 16, 5, 5, 0},
		{"BED-02", "BANGSAL BEDAH WANITA", "KL2", 16, 6, 0, 6},
		{"PD-01", "BANGSAL PENYAKIT DALAM PRIA", "KL3", 24, 9, 9, 0},
		{"PD-02", "BANGSAL PENYAKIT DALAM WANITA", "KL3", 24, 11, 0, 11},
		{"ANAK-01", "BANGSAL ANAK", "KL3", 18, 7, 4, 3},
		{"OBG-01", "BANGSAL KEBIDANAN", "KL2", 14, 6, 0, 6},
		{"VK-01", "KAMAR VK / PERSALINAN", "KL1", 5, 2, 0, 2},
	}
	m := map[string]map[string]any{}
	for _, r := range rooms {
		m[r.kode] = map[string]any{
			"koderuang": r.kode, "namaruang": r.nama, "kodekelas": r.kelas,
			"kapasitas": r.kapasitas, "tersedia": r.tersedia,
			"tersediapria": r.pria, "tersediawanita": r.wan, "tersediapriawanita": 0,
		}
	}
	return m
}

func newMockState() *mockState {
	m := &mockState{}
	m.reset()
	return m
}

// reset mengosongkan seluruh state (dipakai /__admin/reset).
func (m *mockState) reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seps = map[string]map[string]any{}
	m.antrean = map[string]*antreanItem{}
	m.order = nil
	m.called = 0
	m.tasks = map[string]map[string]string{}
	m.resep = map[string]map[string]any{}
	m.pendaftaran = map[string]bool{}
	m.beds = defaultBeds()
}

// summary merangkum isi state saat ini (dipakai /__admin/state).
func (m *mockState) summary() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return map[string]any{
		"sep": len(m.seps), "antrean": len(m.antrean), "dipanggil": m.called,
		"task": len(m.tasks), "resep": len(m.resep), "bed": len(m.beds),
	}
}

// details mengembalikan seluruh isi state (dipakai /__admin/state/detail).
func (m *mockState) details() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()

	seps := make([]map[string]any, 0, len(m.seps))
	for _, v := range m.seps {
		seps = append(seps, v)
	}
	antrean := make([]map[string]any, 0, len(m.order))
	for _, kb := range m.order {
		it := m.antrean[kb]
		antrean = append(antrean, map[string]any{"kodebooking": it.KodeBooking, "poli": it.Poli, "nomor": it.Nomor, "status": it.Status})
	}
	tasks := map[string]any{}
	for kb, ts := range m.tasks {
		tasks[kb] = ts
	}
	resep := make([]map[string]any, 0, len(m.resep))
	for _, v := range m.resep {
		resep = append(resep, v)
	}
	beds := make([]map[string]any, 0, len(m.beds))
	for _, v := range m.beds {
		beds = append(beds, v)
	}
	return map[string]any{"sep": seps, "antrean": antrean, "task": tasks, "resep": resep, "bed": beds, "dipanggil": m.called}
}

// dig mengambil nilai bertingkat dari JSON hasil decode.
func dig(v any, keys ...string) any {
	cur := v
	for _, k := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[k]
	}
	return cur
}

func digStr(v any, keys ...string) string {
	x := dig(v, keys...)
	switch t := x.(type) {
	case nil:
		return ""
	case string:
		return t
	default:
		return fmt.Sprint(t)
	}
}

func sepFromBody(body any) map[string]any {
	noKartu := digStr(body, "request", "t_sep", "noKartu")
	if noKartu == "" {
		noKartu = "0001234567890"
	}
	jns := digStr(body, "request", "t_sep", "jnsPelayanan")
	if jns == "" {
		jns = "2"
	}
	return map[string]any{
		"noSep": nextSEP(), "tglSep": today(), "jnsPelayanan": jns,
		"klsRawat":  map[string]any{"klsRawatHak": digStr(body, "request", "t_sep", "klsRawat", "klsRawatHak"), "klsRawatNaik": "", "pembiayaan": "", "penanggungJawab": ""},
		"poli":      digStr(body, "request", "t_sep", "poli", "tujuan"),
		"diagnosa":  digStr(body, "request", "t_sep", "diagAwal"),
		"catatan":   digStr(body, "request", "t_sep", "catatan"),
		"peserta":   map[string]any{"noKartu": noKartu, "nama": "PESERTA SIMULASI", "tglLahir": "1990-01-01", "kelamin": "L"},
		"provUmum":  map[string]string{"kdProvider": "0301R001", "nmProvider": "RS SIMULASI"},
		"informasi": map[string]any{"dinsos": nil, "prolanisPRB": nil, "noSKTM": nil},
	}
}

func (m *mockState) getSep(noSep string) (map[string]any, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.seps[noSep]
	return rec, ok
}

func (m *mockState) putSep(rec map[string]any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seps[fmt.Sprint(rec["noSep"])] = rec
}

func (m *mockState) delSep(noSep string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.seps, noSep)
}

func (m *mockState) takeAntrean(poli, noKartu string) *antreanItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := len(m.order) + 1
	it := &antreanItem{KodeBooking: fmt.Sprintf("220502%04d", n), Poli: poli, Nomor: n, Status: "menunggu", NoKartu: noKartu, Tgl: today()}
	m.antrean[it.KodeBooking] = it
	m.order = append(m.order, it.KodeBooking)
	return it
}

// findAntreanByCard mencari antrean aktif peserta pada tanggal tertentu.
func (m *mockState) findAntreanByCard(noKartu, tgl string) *antreanItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, kb := range m.order {
		it := m.antrean[kb]
		if it.NoKartu == noKartu && it.Tgl == tgl && it.Status != "batal" {
			cp := *it
			return &cp
		}
	}
	return nil
}

// latestByCard mengambil antrean terakhir peserta yang belum dibatalkan.
func (m *mockState) latestByCard(noKartu string) (*antreanItem, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var last *antreanItem
	for _, kb := range m.order {
		it := m.antrean[kb]
		if it.NoKartu == noKartu && it.Status != "batal" {
			last = it
		}
	}
	if last == nil {
		return nil, false
	}
	cp := *last
	return &cp, true
}

// cancelFKTP membatalkan antrean dengan aturan yang diharapkan dokumen UAT.
func (m *mockState) cancelFKTP(kb string) *mockError {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.antrean[kb]
	if !ok {
		return fail(201, "Antrean Tidak Ditemukan")
	}
	if it.Status == "batal" {
		return fail(201, "Antrean Tidak Ditemukan atau Sudah Dibatalkan")
	}
	if m.maxTaskLocked(kb) >= 5 {
		return fail(201, "Pasien Sudah Dilayani, Antrean Tidak Dapat Dibatalkan")
	}
	it.Status = "batal"
	return nil
}

func (m *mockState) antreanStats() (total, sisa int, panggil string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	total = len(m.order)
	for _, kb := range m.order {
		if m.antrean[kb].Status == "menunggu" {
			sisa++
		}
	}
	panggil = fmt.Sprintf("A%03d", m.called)
	return
}

func (m *mockState) callAntrean() (int, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, kb := range m.order {
		it := m.antrean[kb]
		if it.Status == "menunggu" {
			it.Status = "dipanggil"
			m.called = it.Nomor
			return it.Nomor, true
		}
	}
	return 0, false
}

func (m *mockState) setStatus(kodebooking, status string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.antrean[kodebooking]
	if ok {
		it.Status = status
	}
	return ok
}

func (m *mockState) maxTaskLocked(kodebooking string) int {
	max := 0
	for k := range m.tasks[kodebooking] {
		if n, err := strconv.Atoi(k); err == nil && n > max {
			max = n
		}
	}
	return max
}

func (m *mockState) maxTask(kodebooking string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maxTaskLocked(kodebooking)
}

func (m *mockState) cancelAntrean(kodebooking string) *mockError {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.antrean[kodebooking]
	if !ok {
		return fail(201, "Antrean tidak ditemukan.")
	}
	if m.maxTask(kodebooking) >= 5 {
		return fail(409, "Antrean selesai tidak dapat dibatalkan.")
	}
	it.Status = "batal"
	return nil
}

func (m *mockState) checkinAntrean(kodebooking string) *mockError {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.antrean[kodebooking]
	if !ok {
		return fail(201, "Antrean tidak ditemukan.")
	}
	it.Status = "checkin"
	return nil
}

func (m *mockState) taskID(kodebooking, task, waktu string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.tasks[kodebooking] == nil {
		m.tasks[kodebooking] = map[string]string{}
	}
	m.tasks[kodebooking][task] = waktu
}

func (m *mockState) tasksOf(kodebooking string) map[string]string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.tasks[kodebooking]
}

func (m *mockState) bedList() []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := []map[string]any{}
	for _, b := range m.beds {
		list = append(list, b)
	}
	return list
}

func (m *mockState) bedUpdate(body any) map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	kode := digStr(body, "koderuang")
	if kode == "" {
		kode = digStr(body, "kodeRuang")
	}
	if kode == "" {
		return map[string]any{"message": "koderuang wajib diisi"}
	}
	b := m.beds[kode]
	if b == nil {
		b = map[string]any{"koderuang": kode, "namaruang": digStr(body, "namaruang"), "kodekelas": digStr(body, "kodekelas")}
		m.beds[kode] = b
	}
	for _, f := range []string{"namaruang", "kodekelas", "kapasitas", "tersedia", "tersediapria", "tersediawanita", "tersediapriawanita"} {
		if v := dig(body, f); v != nil {
			b[f] = v
		}
	}
	return map[string]any{"message": "Data ketersediaan berhasil diupdate", "koderuang": kode}
}

func (m *mockState) bedDelete(kode string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.beds, kode)
}

func (m *mockState) hasPendaftaran(key string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pendaftaran[key]
}

func (m *mockState) addPendaftaran(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pendaftaran[key] = true
}

// dynamicResponse menangani endpoint yang butuh state/body.
func dynamicResponse(service string, ep Endpoint, rest string, q url.Values, body any) (any, bool) {
	p := strings.ToLower(ep.Path)
	switch service {
	case "vclaim":
		switch {
		case strings.Contains(p, "/peserta/") && ep.Method == "GET":
			if ps, found := findPasien(seg(rest, 2)); found {
				return map[string]any{"peserta": pesertaFromMaster(ps)}, true
			}
		case strings.Contains(p, "/sep/2.0/insert"):
			noKartu := digStr(body, "request", "t_sep", "noKartu")
			if noKartu == "" || len(noKartu) != 13 || !isDigits(noKartu) {
				return fail(400, "No Kartu (noKartu) wajib diisi 13 digit."), true
			}
			tglSep := digStr(body, "request", "t_sep", "tglSep")
			if tglSep == "" {
				return fail(400, "Tanggal SEP (tglSep) wajib diisi."), true
			}
			if _, err := time.Parse("2006-01-02", tglSep); err != nil {
				return fail(400, "Format tglSep harus YYYY-MM-DD."), true
			}
			if tglSep > time.Now().Format("2006-01-02") {
				return fail(400, "Tanggal SEP tidak boleh melebihi hari ini."), true
			}
			jns := digStr(body, "request", "t_sep", "jnsPelayanan")
			if jns != "1" && jns != "2" {
				return fail(400, "Jenis Pelayanan (jnsPelayanan) harus 1 (Rawat Inap) atau 2 (Rawat Jalan)."), true
			}
			if digStr(body, "request", "t_sep", "poli", "tujuan") == "" {
				return fail(400, "Poli tujuan wajib diisi."), true
			}
			if active, ok := knownCards[noKartu]; !ok {
				return fail(201, "Peserta simulasi tidak ditemukan."), true
			} else if !active {
				return fail(422, "Status peserta tidak aktif."), true
			}
			if noRuj := digStr(body, "request", "t_sep", "rujukan", "noRujukan"); noRuj != "" {
				if strings.HasPrefix(strings.ToUpper(noRuj), "RJK-SIM-") {
					// rujukan sintetis khusus pengujian
				} else if rj, ok := findRujukan(noRuj); !ok {
					return fail(201, "Rujukan simulasi tidak ditemukan."), true
				} else if t, err := time.Parse("2006-01-02", rj.TglKunjungan); err == nil && time.Now().After(t.AddDate(0, 0, 90)) {
					// masa berlaku rujukan FKTP 90 hari (terbukti dari sumber publik)
					return fail(422, "Rujukan sudah tidak berlaku."), true
				}
			}
			rec := sepFromBody(body)
			state.putSep(rec)
			return map[string]any{"sep": rec}, true
		case strings.Contains(p, "/sep/2.0/update"):
			noSep := digStr(body, "request", "t_sep", "noSep")
			rec, ok := state.getSep(noSep)
			if !ok {
				return fail(201, "Data SEP tidak ditemukan."), true
			}
			if v := digStr(body, "request", "t_sep", "catatan"); v != "" {
				rec["catatan"] = v
			}
			if v := digStr(body, "request", "t_sep", "diagAwal"); v != "" {
				rec["diagnosa"] = v
			}
			state.putSep(rec)
			return map[string]any{"sep": rec}, true
		case strings.Contains(p, "/sep/2.0/delete"):
			noSep := digStr(body, "request", "t_sep", "noSep")
			if _, ok := state.getSep(noSep); !ok {
				return fail(201, "Data SEP tidak ditemukan."), true
			}
			state.delSep(noSep)
			return map[string]any{"sep": map[string]any{"noSep": noSep}}, true
		case strings.HasPrefix(p, "/sep/") && ep.Method == "GET":
			if rec, ok := state.getSep(lastSeg(rest)); ok {
				return rec, true
			}
		}

	case "antrean_rs":
		switch {
		case strings.HasSuffix(p, "/rs/token"):
			return map[string]any{"token": credentials.issueToken()}, true
		case strings.HasSuffix(p, "/rs/antrean"):
			poli := queryVal(q, "kodepoli", "UMUM")
			it := state.takeAntrean(poli, "")
			return map[string]any{
				"nomorantrean": fmt.Sprintf("A%03d", it.Nomor), "kodebooking": it.KodeBooking,
				"jenisantrean": 2, "estimasidilayani": 0, "namapoli": "Poli Umum",
				"namadokter": "dr. Simulasi", "perkiraanwaktu": 15,
			}, true
		case strings.HasSuffix(p, "/rs/status"):
			total, sisa, panggil := state.antreanStats()
			return map[string]any{"namapoli": "Poli Umum", "totalantrean": total, "sisaantrean": sisa, "antreanpanggil": panggil, "keterangan": ""}, true
		case strings.HasSuffix(p, "/rs/sisaantrean"):
			_, sisa, panggil := state.antreanStats()
			return map[string]any{"antreanpanggil": panggil, "sisaantrean": sisa, "waktutunggu": sisa * 10}, true
		case strings.HasSuffix(p, "/rs/batal"):
			kb := digStr(body, "kodebooking")
			if err := state.cancelAntrean(kb); err != nil {
				return err, true
			}
			return map[string]any{"kodebooking": kb, "keterangan": "dibatalkan"}, true
		case strings.HasSuffix(p, "/rs/checkin"):
			kb := digStr(body, "kodebooking")
			if err := state.checkinAntrean(kb); err != nil {
				return err, true
			}
			return map[string]any{"status": true, "kodebooking": kb}, true
		case strings.Contains(p, "/antrean/panggil"):
			if n, ok := state.callAntrean(); ok {
				return map[string]any{"message": "Antrean dipanggil", "nomorantrean": fmt.Sprintf("A%03d", n)}, true
			}
			return map[string]any{"message": "Tidak ada antrean menunggu"}, true
		case strings.Contains(p, "/antrean/updatewaktu"):
			kb := digStr(body, "kodebooking")
			task := digStr(body, "taskid")
			waktu := digStr(body, "waktu")
			state.taskID(kb, task, waktu)
			return map[string]any{"message": "Waktu antrean diperbarui", "kodebooking": kb, "taskid": task, "waktu": waktu}, true
		case strings.Contains(p, "/getlisttaskid") || strings.Contains(p, "/listtaskid"):
			kb := digStr(body, "kodebooking")
			return map[string]any{"kodebooking": kb, "listtaskid": state.tasksOf(kb)}, true
		case strings.Contains(p, "/antrean/add") && !strings.Contains(p, "/farmasi"):
			kb := digStr(body, "kodebooking")
			if kb == "" {
				kb = fmt.Sprintf("220502%04d", len(state.order)+1)
			}
			return map[string]any{"message": "Antrean ditambahkan", "kodebooking": kb}, true
		}

	case "antrean_fktp":
		switch {
		case strings.HasSuffix(p, "/auth"):
			return map[string]any{"token": credentials.issueToken()}, true
		case strings.HasPrefix(p, "/antrean/status/"):
			if _, ok := findPoli(seg(rest, 2)); !ok {
				return fail(201, "Poli Tidak Ditemukan"), true
			}
			tgl := seg(rest, 3)
			if _, err := time.Parse("2006-01-02", tgl); err != nil {
				return fail(201, "Format Tanggal Tidak Sesuai, format yang benar adalah yyyy-mm-dd"), true
			}
			if tgl != today() {
				return fail(201, "Tanggal Periksa Tidak Berlaku"), true
			}
		case strings.HasPrefix(p, "/antrean/sisapeserta/"):
			if _, ok := state.latestByCard(seg(rest, 2)); !ok {
				return fail(201, "Antrean Tidak Ditemukan"), true
			}
		case strings.Contains(p, "/antrean/batal"):
			if err := state.cancelFKTP(digStr(body, "kodebooking")); err != nil {
				return err, true
			}
			return map[string]any{"message": "Ok"}, true
		case p == "/antrean" && ep.Method == "POST":
			poli := digStr(body, "kodepoli")
			if _, ok := findPoli(poli); !ok {
				return fail(201, "Poli Tidak Ditemukan"), true
			}
			tgl := digStr(body, "tanggalperiksa")
			if tgl == "" {
				tgl = today()
			}
			if tgl != today() {
				return fail(201, "Tanggal Periksa Tidak Berlaku"), true
			}
			noKartu := digStr(body, "nomorkartu")
			if state.findAntreanByCard(noKartu, tgl) != nil {
				return fail(201, "Nomor Antrean Hanya Dapat Diambil 1 Kali Pada Tanggal Yang Sama"), true
			}
			if noKartu != "" {
				if _, ok := findPasien(noKartu); !ok {
					return fail(202, "Data pasien ini tidak ditemukan, silahkan Melakukan Registrasi Pasien Baru"), true
				}
			}
			it := state.takeAntrean(poli, noKartu)
			return map[string]any{
				"nomorantrean": fmt.Sprintf("A%03d", it.Nomor), "kodebooking": it.KodeBooking,
				"jenisantrean": 2, "estimasidilayani": 0, "namapoli": "Poli Umum",
				"namadokter": "dr. Simulasi", "perkiraanwaktu": 15,
			}, true
		case strings.Contains(p, "/antrean/panggil"):
			if n, ok := state.callAntrean(); ok {
				return map[string]any{"message": "Antrean dipanggil", "nomorantrean": fmt.Sprintf("A%03d", n)}, true
			}
			return map[string]any{"message": "Tidak ada antrean menunggu"}, true
		}

	case "pcare":
		switch {
		case strings.HasPrefix(p, "/peserta/"):
			no := seg(rest, 1)
			if len(no) != 13 || !isDigits(no) {
				return fail(201, "tidak valid, Panjang karakter harus 13"), true
			}
			if _, ok := findPasien(no); !ok {
				return fail(201, "Data tidak ditemukan, silakan periksa kembali."), true
			}
		case p == "/pendaftaran" && ep.Method == "POST":
			key := digStr(body, "noKartu") + "|" + digStr(body, "kdPoli") + "|" + today()
			if state.hasPendaftaran(key) {
				return fail(201, "Peserta sudah di-entri di poli yang sama pada hari yang sama"), true
			}
			state.addPendaftaran(key)
			n := nextAntrean("PCARE")
			return map[string]any{"noUrut": fmt.Sprintf("%03d", n), "noKunjungan": fmt.Sprintf("0114U1631226V%06d", n), "kdPoli": digStr(body, "kdPoli"), "nmPoli": "Poli Umum"}, true
		case p == "/kunjungan" && ep.Method == "POST":
			key := digStr(body, "noKartu") + "|" + digStr(body, "kdPoli") + "|" + today()
			if state.hasPendaftaran(key) {
				return fail(201, "Peserta sudah di-entri di poli yang sama pada hari yang sama"), true
			}
			state.addPendaftaran(key)
			return map[string]any{"message": "Data Berhasil Ditambahkan Ke Data Kunjungan P-Care"}, true
		}

	case "aplicares":
		switch {
		case strings.Contains(p, "/bed/read"):
			return map[string]any{"list": state.bedList()}, true
		case strings.Contains(p, "/bed/update") || strings.Contains(p, "/bed/create"):
			return state.bedUpdate(body), true
		case strings.Contains(p, "/bed/delete"):
			kode := lastSeg(rest)
			state.bedDelete(kode)
			return map[string]any{"message": "Ruangan dihapus", "koderuang": kode}, true
		}

	case "apotek":
		switch {
		case strings.Contains(p, "resep") && (ep.Method == "POST" || ep.Method == "DELETE"):
			noResep := digStr(body, "noResep")
			if noResep == "" {
				noResep = "12345"
			}
			if ep.Method == "DELETE" {
				delete(state.resep, noResep)
				return map[string]any{"message": "Resep dihapus", "noResep": noResep}, true
			}
			// Masa berlaku resep maksimal 15 hari kalender sejak SEP (UAT Apotek 2.0).
			noSep := digStr(body, "noSep")
			if noSep == "" {
				noSep = digStr(body, "nosep")
			}
			if rec, ok := state.getSep(noSep); ok {
				if tgl, err := time.Parse("2006-01-02", digStr(rec, "tglSep")); err == nil && time.Now().After(tgl.AddDate(0, 0, 15)) {
					return fail(201, "Resep sudah melebihi 15 hari dari tanggal SEP."), true
				}
			}
			state.mu.Lock()
			state.resep[noResep] = map[string]any{"noResep": noResep, "tglResep": today(), "status": "tersimpan"}
			state.mu.Unlock()
			return map[string]any{"noResep": noResep, "message": "Resep tersimpan"}, true
		}
	}
	return nil, false
}
