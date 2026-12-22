package main

// Simulasi response PCare.

import (
	"fmt"
	"net/url"
	"strings"
)

func pcarePeserta() map[string]any {
	return map[string]any{
		"noKartu": "0001234567890", "nik": "3171234567890001", "nama": "PESERTA SIMULASI",
		"pisa": "1", "sex": "L", "tglLahir": "1990-01-01",
		"kdProviderPst":  map[string]string{"kdProvider": "0114U163", "nmProvider": "PKM SIMULASI"},
		"kdProviderGigi": map[string]any{"kdProvider": nil, "nmProvider": nil},
		"jnsPeserta":     "PBI",
		"aktif":          true,
	}
}

func samplePCare(ep Endpoint, rest string, q url.Values) map[string]any {
	p := strings.ToLower(ep.Path)
	switch {
	case strings.Contains(p, "diagnosa"):
		return map[string]any{"diagnosa": []map[string]string{{"kdDiagnosa": "A09", "nmDiagnosa": "Diarrhoea and gastroenteritis"}}}
	case strings.Contains(p, "dokter"):
		return map[string]any{"dokter": []map[string]string{{"kdDokter": "12345", "nmDokter": "dr. Simulasi"}}}
	case strings.Contains(p, "kelompok/club"):
		return map[string]any{
			"jnsKelompok": map[string]string{"kdJnsKelompok": "01", "nmJnsKelompok": "Diabetes Melitus"},
			"kelompok":    map[string]string{"kdKelompok": "001", "nmKelompok": "Prolanis DM"},
		}
	case strings.Contains(p, "kelompok/kegiatan"):
		return map[string]any{"kegiatan": map[string]any{"kdKegiatan": "01", "nmKegiatan": "Senam Prolanis", "tglKegiatan": today()}}
	case strings.Contains(p, "kelompok/peserta"):
		return map[string]any{"peserta": []map[string]any{pcarePeserta()}}
	case strings.Contains(p, "kunjungan"):
		return map[string]any{"noKunjungan": "0114U1631226V000001", "message": "Kunjungan tersimpan (simulasi)"}
	case strings.Contains(p, "mcu"):
		return map[string]any{"noMcu": "MCU0123456789", "message": "MCU tersimpan (simulasi)"}
	case strings.Contains(p, "obat/dpho"):
		return map[string]any{"list": []map[string]any{{"kdObat": "12345", "nmObat": "Amlodipin 10 mg", "harga": "2797", "sedia": "10 mg"}}}
	case strings.Contains(p, "obat"):
		return map[string]any{"obat": []map[string]any{{"kdObat": "12345", "nmObat": "Amlodipin 10 mg", "jml": "10", "signa1": "1", "signa2": "1"}}}
	case strings.Contains(p, "pendaftaran"):
		n := nextAntrean("PCARE")
		return map[string]any{"noUrut": fmt.Sprintf("%03d", n), "noKunjungan": fmt.Sprintf("0114U1631226V%06d", n), "kdPoli": "001", "nmPoli": "Poli Umum"}
	case strings.Contains(p, "peserta"):
		return map[string]any{"peserta": pcarePeserta()}
	case strings.Contains(p, "poli/fktp"):
		return map[string]any{"list": []map[string]string{{"kdPoli": "001", "nmPoli": "Poli Umum"}, {"kdPoli": "002", "nmPoli": "Poli Gigi"}}}
	case strings.Contains(p, "provider"):
		return map[string]any{"list": []map[string]string{{"kdProvider": "0114U163", "nmProvider": "PKM SIMULASI"}}}
	case strings.Contains(p, "spesialis"):
		return map[string]any{"list": []map[string]string{{"kdSpesialis": "01", "nmSpesialis": "Spesialis Anak"}}}
	case strings.Contains(p, "faskes"):
		return map[string]any{"list": []map[string]string{{"kdFaskes": "0114U163", "nmFaskes": "PKM SIMULASI"}}}
	}
	return map[string]any{"message": "Simulasi PCare OK", "endpoint": ep.Label, "path": ep.Path}
}
