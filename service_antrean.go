package main

// Simulasi response Antrean RS: sisi RS (/rs/*) dan sisi BPJS.

import (
	"fmt"
	"net/url"
	"strings"
)

func sampleAntreanRS(ep Endpoint, rest string, q url.Values) map[string]any {
	p := strings.ToLower(ep.Path)
	poli := queryVal(q, "kodepoli", "UMUM")

	switch {
	// ===== Sisi RS (dipanggil BPJS) =====
	case strings.HasSuffix(p, "/rs/token"):
		return map[string]any{"token": "mock-token-" + fmt.Sprint(len(poli))}
	case strings.HasSuffix(p, "/rs/status"):
		return map[string]any{"namapoli": "Poli Umum", "totalantrean": 25, "sisaantrean": 4, "antreanpanggil": "A21", "keterangan": ""}
	case strings.HasSuffix(p, "/rs/antrean"):
		n := nextAntrean(poli)
		return map[string]any{
			"nomorantrean":     fmt.Sprintf("A%03d", n),
			"kodebooking":      fmt.Sprintf("220502%04d", n),
			"jenisantrean":     2,
			"estimasidilayani": 0,
			"namapoli":         "Poli Umum",
			"namadokter":       "dr. Simulasi",
			"perkiraanwaktu":   15,
		}
	case strings.HasSuffix(p, "/rs/sisaantrean"):
		return map[string]any{"antreanpanggil": "A20", "sisaantrean": 3, "waktutunggu": 10}
	case strings.HasSuffix(p, "/rs/batal"):
		return map[string]any{"kodebooking": "2205020001", "keterangan": "dibatalkan oleh simulasi"}
	case strings.HasSuffix(p, "/rs/checkin") || strings.HasSuffix(p, "/rs/pasienbaru"):
		return map[string]any{"status": true, "message": "Simulasi berhasil"}
	case strings.Contains(p, "/rs/jadwaloperasi"):
		return map[string]any{"list": []map[string]any{{
			"kodebooking": "2205020001", "tanggaloperasi": today(), "jenistindakan": "Operasi Besar",
			"kodepoli": "001", "namapoli": "Bedah", "terlaksana": 0,
		}}}
	case strings.Contains(p, "/rs/farmasi/ambil"):
		return map[string]any{"nomorantrean": fmt.Sprintf("F%03d", nextFarmasi()), "kodebooking": "2205020001", "jenisresep": "non racikan"}
	case strings.Contains(p, "/rs/farmasi/status"):
		return map[string]any{"kodebooking": "2205020001", "status": "Sedang disiapkan", "keterangan": "Peserta harap menunggu"}

	// ===== Sisi BPJS (dipanggil RS) =====
	case strings.Contains(p, "/ref/poli"):
		return map[string]any{"poli": []map[string]string{{"kode": "001", "nama": "Poli Umum"}, {"kode": "002", "nama": "Poli Gigi"}}}
	case strings.Contains(p, "/ref/dokter"):
		return map[string]any{"list": []map[string]string{{"kode": "12345", "nama": "dr. Simulasi"}, {"kode": "54321", "nama": "drg. Simulasi"}}}
	case strings.Contains(p, "/ref/jadwal"):
		return map[string]any{"list": []map[string]any{{"kode": "12345", "nama": "dr. Simulasi", "hari": "Senin", "buka": "08:00", "tutup": "14:00"}}}
	case strings.Contains(p, "/dashboard"):
		return map[string]any{"tanggal": today(), "antrean": map[string]int{"jumlah": 10, "terlayani": 6, "belum": 4}}
	case strings.Contains(p, "/jadwaloperasi/rs"):
		return map[string]any{"list": []map[string]any{{"tanggaloperasi": today(), "kodebooking": "2205020001", "jenistindakan": "Operasi Besar", "kodepoli": "001", "namapoli": "Bedah", "jumlah": 2}}}
	case strings.Contains(p, "/jadwaloperasi/pasien"):
		return map[string]any{"list": []map[string]any{{"kodebooking": "2205020001", "nomorkartu": "0001234567890", "nama": "PESERTA SIMULASI", "tanggaloperasi": today(), "namapoli": "Bedah"}}}
	case strings.Contains(p, "/antrean/add"):
		return map[string]any{"message": "Antrean ditambahkan", "kodebooking": "2205020001"}
	case strings.Contains(p, "/antrean/panggil"):
		return map[string]any{"message": "Antrean dipanggil", "nomorantrean": "A22", "loket": "1"}
	case strings.Contains(p, "/antrean/batal"):
		return map[string]any{"message": "Antrean dibatalkan", "kodebooking": "2205020001"}
	case strings.Contains(p, "/antrean/updatewaktu"):
		return map[string]any{"message": "Waktu antrean diperbarui", "taskid": 5}
	case strings.Contains(p, "/antrean/farmasi/add"):
		return map[string]any{"message": "Antrean farmasi ditambahkan", "nomorantrean": "F001"}
	}
	return map[string]any{"message": "Simulasi Antrean RS OK", "endpoint": ep.Label, "path": ep.Path}
}

func sampleAntreanFKTP(ep Endpoint, rest string, q url.Values) map[string]any {
	p := strings.ToLower(ep.Path)
	switch {
	case strings.HasSuffix(p, "/auth"):
		return map[string]any{"token": "mock-token-fktp"}
	case strings.Contains(p, "/antrean/status"):
		return map[string]any{"namapoli": "Poli Umum", "totalantrean": 25, "sisaantrean": 4, "antreanpanggil": "A21", "keterangan": ""}
	case strings.Contains(p, "/antrean/sisapeserta"):
		return map[string]any{"antreanpanggil": "A20", "sisaantrean": 3, "waktutunggu": 10}
	case strings.Contains(p, "/antrean/add"):
		return map[string]any{"message": "Antrean ditambahkan", "nomorantrean": "A22"}
	case strings.Contains(p, "/antrean/panggil"):
		return map[string]any{"message": "Antrean dipanggil", "nomorantrean": "A22"}
	case strings.Contains(p, "/antrean/batal"):
		return map[string]any{"message": "Antrean dibatalkan", "kodebooking": "2205020001"}
	case strings.Contains(p, "/antrean"):
		n := nextAntrean("FKTP")
		return map[string]any{"nomorantrean": fmt.Sprintf("A%03d", n), "kodebooking": fmt.Sprintf("FKTP%04d", n), "jenisantrean": 2, "estimasidilayani": 0, "namapoli": "Poli Umum", "namadokter": "dr. Simulasi", "perkiraanwaktu": 15}
	case strings.Contains(p, "/peserta"):
		return map[string]any{"status": true, "message": "Peserta baru ditambahkan"}
	case strings.Contains(p, "/ref/poli"):
		return map[string]any{"poli": []map[string]string{{"kode": "001", "nama": "Poli Umum"}, {"kode": "002", "nama": "Poli Gigi"}}}
	case strings.Contains(p, "/ref/dokter"):
		return map[string]any{"list": []map[string]string{{"kode": "12345", "nama": "dr. Simulasi"}}}
	}
	return map[string]any{"message": "Simulasi Antrean FKTP OK", "endpoint": ep.Label, "path": ep.Path}
}
