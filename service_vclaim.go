package main

// Simulasi response VClaim.

import (
	"net/url"
	"strings"
)

func pesertaData(noKartu, nik string) map[string]any {
	if noKartu == "" {
		noKartu = "0001234567890"
	}
	if nik == "" {
		nik = "3171234567890001"
	}
	return map[string]any{
		"noKartu": noKartu, "nik": nik, "norm": "123456",
		"nama": "PESERTA SIMULASI", "pisa": "1", "sex": "L",
		"tglLahir": "1990-01-01", "tglCetakKartu": "2019-01-01",
		"kdProvider": "0301R001", "nmProvider": "RS SIMULASI",
		"kdCabang": "0301", "nmCabang": "JAKARTA PUSAT",
		"kdJenisPeserta": "1", "nmJenisPeserta": "PESERTA PBI",
		"kdKelas": "3", "nmKelas": "Kelas 3",
		"tglTAT": "2026-12-31", "tglTMT": "2023-01-01",
		"umurSaatPelayanan": "35", "umurSekarang": "35",
		"dinsos": nil, "iuran": nil, "noSKTM": nil,
		"prolanisPRB": "0", "kdStatusPeserta": "0", "ketStatusPeserta": "AKTIF",
	}
}

func pesertaRingkas() map[string]any {
	return map[string]any{
		"noKartu": "0001234567890", "nama": "PESERTA SIMULASI",
		"tglLahir": "1990-01-01", "sex": "L", "kelamin": "L",
	}
}

func sepData() map[string]any {
	return map[string]any{
		"noSep": nextSEP(), "tglSep": today(), "jnsPelayanan": "2",
		"klsRawat": map[string]any{"klsRawatHak": "3", "klsRawatNaik": "", "pembiayaan": "", "penanggungJawab": ""},
		"poli":     "Poli Umum", "diagnosa": "A09 - Diarrhoea",
		"peserta":     pesertaRingkas(),
		"provUmum":    map[string]string{"kdProvider": "0301R001", "nmProvider": "RS SIMULASI"},
		"provPerujuk": map[string]string{"kdProviderPerujuk": "0114U163", "nmProviderPerujuk": "PKM SIMULASI", "asalRujukan": "2", "noRujukan": "RJK0123456789", "tglRujukan": today()},
		"informasi":   map[string]any{"dinsos": nil, "prolanisPRB": nil, "noSKTM": nil},
	}
}

func rujukanData() map[string]any {
	return map[string]any{
		"noRujukan": "RJK0123456789", "tglRujukan": today(), "tglRujukanKeluar": today(),
		"ppkDirujuk": "0301R001", "nmPpkDirujuk": "RS SIMULASI",
		"jnsPelayanan": "2", "diagnosa": "A09", "nmDiagnosa": "Diarrhoea",
		"poli": "INT", "nmPoli": "Poli Penyakit Dalam",
		"peserta":    pesertaRingkas(),
		"ppkPerujuk": map[string]string{"kdProvider": "0114U163", "nmProvider": "PKM SIMULASI"},
	}
}

func rencanaKontrolData() map[string]any {
	return map[string]any{
		"noSuratKontrol": "0126R0011226K000001", "tglRencanaKontrol": today(),
		"kodeDokter": "12345", "namaDokter": "dr. Simulasi, Sp.PD",
		"poliKontrol": "INT", "namaPoli": "Poli Penyakit Dalam",
		"jnsKontrol": "2", "namaJnsKontrol": "Kontrol Rawat Jalan",
		"noSep": "0301R0011226V000001", "tglSEP": today(),
		"peserta": pesertaRingkas(),
	}
}

func prbData() map[string]any {
	return map[string]any{
		"noSRB": "SRB0123456789", "tglSRB": today(), "noSep": "0301R0011226V000001",
		"DPJP":       map[string]string{"kode": "12345", "nama": "dr. Simulasi, Sp.PD"},
		"programPRB": map[string]string{"kode": "01", "nama": "Hipertensi"},
		"keterangan": "Simulasi PRB",
		"saran":      "Kontrol 1 bulan",
		"peserta":    pesertaRingkas(),
		"obat": map[string]any{"list": []map[string]string{
			{"kdObat": "12345", "nmObat": "Amlodipin 10 mg", "jmlObat": "30", "signa": "1x1"},
		}},
	}
}

func vClaimReferensi(p string) map[string]any {
	switch {
	case strings.Contains(p, "diagnosaprb"):
		return map[string]any{"list": []map[string]string{{"kode": "A91", "nama": "Dengue haemorrhagic fever"}}}
	case strings.Contains(p, "diagnosa"):
		return map[string]any{"diagnosa": []map[string]string{{"kode": "A09", "nama": "Diarrhoea and gastroenteritis"}}}
	case strings.Contains(p, "obatprb"):
		return map[string]any{"obat": []map[string]string{{"kode": "12345", "nama": "Amlodipin 10 mg"}}}
	case strings.Contains(p, "procedure"):
		return map[string]any{"procedure": []map[string]string{{"kode": "00.82", "nama": "Procedure simulasi"}}}
	case strings.Contains(p, "faskes"):
		return map[string]any{"faskes": []map[string]string{{"kode": "0114U163", "nama": "PKM SIMULASI"}}}
	case strings.Contains(p, "poli"):
		return map[string]any{"poli": []map[string]string{{"kode": "INT", "nama": "Poli Penyakit Dalam"}}}
	case strings.Contains(p, "propinsi"):
		return map[string]any{"list": []map[string]string{{"kode": "11", "nama": "DKI JAKARTA"}}}
	case strings.Contains(p, "kabupaten"):
		return map[string]any{"list": []map[string]string{{"kode": "0301", "nama": "JAKARTA SELATAN"}}}
	case strings.Contains(p, "kecamatan"):
		return map[string]any{"list": []map[string]string{{"kode": "030101", "nama": "TEBET"}}}
	case strings.Contains(p, "kelasrawat"):
		return map[string]any{"list": []map[string]string{{"kode": "1", "nama": "Kelas 1"}, {"kode": "2", "nama": "Kelas 2"}, {"kode": "3", "nama": "Kelas 3"}}}
	case strings.Contains(p, "spesialistik"):
		return map[string]any{"list": []map[string]string{{"kode": "11", "nama": "Spesialis Anestesiologi"}, {"kode": "27", "nama": "Spesialis Forensik"}}}
	case strings.Contains(p, "ruangrawat"):
		return map[string]any{"list": []map[string]string{{"kode": "R001", "nama": "Bangsal A"}}}
	case strings.Contains(p, "dokter"):
		return map[string]any{"list": []map[string]string{{"kode": "12345", "nama": "dr. Simulasi, Sp.PD"}}}
	}
	return map[string]any{"list": []map[string]string{{"kode": "001", "nama": "REFERENSI SIMULASI"}}}
}

func sampleVClaim(ep Endpoint, rest string, q url.Values) map[string]any {
	p := strings.ToLower(ep.Path)
	switch {
	case strings.Contains(p, "/peserta/nik/"):
		return map[string]any{"peserta": pesertaData("0001234567890", seg(rest, 2))}
	case strings.Contains(p, "/peserta/"):
		return map[string]any{"peserta": pesertaData(seg(rest, 2), "")}

	case strings.Contains(p, "monitoring/kunjungan"):
		return map[string]any{"kunjungan": []map[string]any{{
			"sep": "0301R0011226V000001", "tglSep": today(), "tglPlgSep": today(),
			"jnsPelayanan": "Rawat Jalan", "poli": "INT", "kdPoli": "INT",
			"diagnosa": "A09", "peserta": pesertaRingkas(),
			"tujuanKunj": "0", "flagProcedure": "-", "kdPenunjang": "-", "assesmentPel": "-",
			"dpjpLayan": "12345", "nmDokter": "dr. Simulasi",
		}}}
	case strings.Contains(p, "monitoring/klaim"):
		return map[string]any{"klaim": []map[string]any{{
			"noSep": "0301R0011226V000001", "tglSep": today(), "tglPulang": today(),
			"jnsPelayanan": "Rawat Jalan", "diagnosa": "A09",
			"status": "Proses", "biaya": "150000", "peserta": pesertaRingkas(),
		}}}
	case strings.Contains(p, "historipelayanan"):
		return map[string]any{"histori": []map[string]any{{
			"noSep": "0301R0011226V000001", "tglSep": today(), "jnsPelayanan": "Rawat Jalan",
			"poli": "Poli Umum", "diagnosa": "A09", "nmDiagnosa": "Diarrhoea",
			"ppkPelayanan": "RS SIMULASI",
		}}}
	case strings.Contains(p, "jasaraharja"):
		return map[string]any{"sep": map[string]any{
			"noSep": "0301R0011226V000001", "tglKejadian": today(), "kdPropinsi": "11",
			"kdKabupaten": "0301", "kdKecamatan": "030101", "biayaSuplesi": "250000",
			"peserta": pesertaRingkas(),
		}}

	case strings.Contains(p, "prbpotensi"):
		return map[string]any{"list": []map[string]any{{
			"NamaPeserta": "PESERTA SIMULASI", "NomorKartu": "0001234567890",
			"NOSEP": "0301R0011226V000001", "TanggalPelayanan": today(),
			"DiagnosaPotensiPRB": "I10", "KategoriPenyakitPRB": "Hipertensi",
		}}}
	case strings.Contains(p, "prb"):
		return map[string]any{"prb": prbData()}

	case strings.Contains(p, "rencanakontrol"):
		if strings.Contains(p, "lists") || strings.Contains(p, "list") || strings.Contains(p, "jadwal") || strings.Contains(p, "spesialistik") {
			return map[string]any{"list": []map[string]any{rencanaKontrolData()}}
		}
		return map[string]any{"data": rencanaKontrolData()}

	case strings.Contains(p, "persetujuansep"):
		return map[string]any{"list": []map[string]any{{
			"noSep": "0301R0011226V000001", "tglSep": today(), "peserta": pesertaRingkas(),
			"status": "Persetujuan", "noSurat": "0126R0011226K000001",
		}}}

	case strings.Contains(p, "sep/internal"):
		return map[string]any{"list": []map[string]any{{
			"noSep": "0301R0011226V000001", "jnsPelayanan": "RJTL", "tglSep": today(),
			"noRujukan": "RJK0123456789", "asalRujukan": "2", "ppkRujukan": "0114U163",
		}}}
	case strings.Contains(p, "kllinduk"):
		return map[string]any{"sep": sepData()}
	case strings.Contains(p, "sep/") && ep.Method != "GET":
		return map[string]any{"sep": sepData()}
	case strings.HasPrefix(p, "/sep/") && ep.Method == "GET":
		return sepData()

	case strings.Contains(p, "rujukan") && ep.Method == "GET" && (strings.Contains(p, "keluar") || strings.Contains(p, "list")):
		return map[string]any{"list": []map[string]any{{
			"noRujukan": "RJK0123456789", "tglRujukan": today(), "ppkDirujuk": "0301R001",
			"nmPpkDirujuk": "RS SIMULASI", "jnsPelayanan": "2", "diagnosa": "A09",
		}}}
	case strings.Contains(p, "rujukan") && ep.Method == "GET":
		return map[string]any{"rujukan": rujukanData()}
	case strings.Contains(p, "rujukan") && ep.Method != "GET":
		return map[string]any{"rujukan": rujukanData()}

	case strings.Contains(p, "referensi"):
		return vClaimReferensi(p)

	case strings.Contains(p, "lpk"):
		return map[string]any{"message": "Data LPK tersimpan (simulasi)", "noLPK": "LPK0123456789"}

	case strings.Contains(p, "potensi sep") || strings.Contains(p, "suplesi"):
		return map[string]any{"sep": sepData()}
	}
	return map[string]any{"message": "Simulasi VClaim OK", "endpoint": ep.Label, "path": ep.Path}
}
