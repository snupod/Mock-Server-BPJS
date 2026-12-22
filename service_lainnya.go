package main

// Simulasi response i-Care, Rekam Medis, dan Aplicares.

import (
	"net/url"
	"strconv"
	"strings"
	"time"
)

func sampleICare(ep Endpoint, rest string, q url.Values) map[string]any {
	return map[string]any{
		"url": "http://localhost:8080/webview/history?token=mock-" + strconv.FormatInt(time.Now().Unix(), 10),
	}
}

func sampleRekamMedis(ep Endpoint, rest string, q url.Values) map[string]any {
	return map[string]any{
		"message":  "Rekam medis FHIR diterima (simulasi)",
		"status":   "sukses",
		"id":       "RME-" + strconv.FormatInt(time.Now().Unix(), 10),
		"resource": []string{"Patient", "Encounter", "Condition", "Composition"},
	}
}

func sampleAplicares(ep Endpoint, rest string, q url.Values) map[string]any {
	p := strings.ToLower(ep.Path)
	switch {
	case strings.Contains(p, "/ref/kelas"):
		return map[string]any{"list": []map[string]string{
			{"kodekelas": "3", "namakelas": "Kelas 3"},
			{"kodekelas": "2", "namakelas": "Kelas 2"},
			{"kodekelas": "1", "namakelas": "Kelas 1"},
			{"kodekelas": "VIP", "namakelas": "VIP"},
		}}
	case strings.Contains(p, "/bed/read"):
		return map[string]any{"list": []map[string]any{
			{"koderuang": "R001", "namaruang": "Bangsal A", "kodekelas": "3", "kapasitas": 10, "tersedia": 4, "tersediapria": 2, "tersediawanita": 2, "tersediapriawanita": 0},
			{"koderuang": "R002", "namaruang": "Bangsal B", "kodekelas": "2", "kapasitas": 8, "tersedia": 3, "tersediapria": 1, "tersediawanita": 1, "tersediapriawanita": 1},
		}}
	case strings.Contains(p, "/bed/update"):
		return map[string]any{"message": "Ketersediaan tempat tidur diperbarui (simulasi)"}
	case strings.Contains(p, "/bed/create"):
		return map[string]any{"message": "Ruangan baru ditambahkan (simulasi)"}
	case strings.Contains(p, "/bed/delete"):
		return map[string]any{"message": "Ruangan dihapus (simulasi)"}
	}
	return map[string]any{"message": "Simulasi Aplicares OK", "endpoint": ep.Label, "path": ep.Path}
}
