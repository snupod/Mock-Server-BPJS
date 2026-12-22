package main

// Master data simulasi: dokter, poliklinik, pasien, rujukan FKTP, SPRI,
// dan kamar. Jumlah tiap kategori dibatasi (maks 50).

import (
	"fmt"
	"strings"
)

type Dokter struct {
	Kode      string `json:"kode"`
	Nama      string `json:"nama"`
	Spesialis string `json:"spesialis"`
	KodePoli  string `json:"kodePoli"`
	NamaPoli  string `json:"namaPoli"`
}

type Poli struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
	Sub  string `json:"sub"`
}

type Pasien struct {
	NoKartu   string `json:"noKartu"`
	NIK       string `json:"nik"`
	Nama      string `json:"nama"`
	Sex       string `json:"sex"`
	TglLahir  string `json:"tglLahir"`
	Kelas     string `json:"kelas"`
	Status    string `json:"status"` // AKTIF, MENUNGGAK, NON AKTIF
	NoRujukan string `json:"noRujukan,omitempty"`
	NoSPRI    string `json:"noSpri,omitempty"`
}

type Rujukan struct {
	NoRujukan     string `json:"noRujukan"`
	TglKunjungan  string `json:"tglKunjungan"`
	NoKartu       string `json:"noKartu"`
	NamaPasien    string `json:"namaPasien"`
	FaskesPerujuk string `json:"faskesPerujuk"`
	PoliTujuan    string `json:"poliTujuan"`
	Diagnosa      string `json:"diagnosa"`
}

type SPRI struct {
	NoSPRI          string `json:"noSpri"`
	TglRencanaRanap string `json:"tglRencanaRanap"`
	NoKartu         string `json:"noKartu"`
	NamaPasien      string `json:"namaPasien"`
	DPJP            string `json:"dpjp"`
	Unit            string `json:"unit"`
}

var poliList = []Poli{
	{"INT", "POLI PENYAKIT DALAM - REGULER", "Penyakit Dalam"},
	{"SAR", "POLI SARAF - REGULER", "Saraf"},
	{"BED", "POLI BEDAH UMUM - REGULER", "Bedah Umum"},
	{"ANA", "POLI ANAK - REGULER", "Anak"},
	{"OBG", "POLI KEBIDANAN & KANDUNGAN", "Obstetri & Ginekologi"},
	{"MAT", "POLI MATA - REGULER", "Mata"},
	{"THT", "POLI THT-KL - REGULER", "Telinga Hidung Tenggorokan"},
	{"JAN", "POLI JANTUNG & PEMBULUH DARAH", "Kardiologi"},
	{"PAR", "POLI PARU - REGULER", "Pulmonologi"},
	{"GIG", "POLI GIGI & MULUT", "Gigi"},
}

var dokterList = []Dokter{
	{"348902", "dr. Budi Santoso, Sp.PD", "Penyakit Dalam", "INT", "POLI PENYAKIT DALAM - REGULER"},
	{"7431", "dr. Ahmad Kurniawan, Sp.PD", "Penyakit Dalam", "INT", "POLI PENYAKIT DALAM - REGULER"},
	{"20572", "dr. Dimas Pratama, Sp.PD", "Penyakit Dalam", "INT", "POLI PENYAKIT DALAM - REGULER"},
	{"233368", "dr. Eko Prasetyo, Sp.PD", "Penyakit Dalam", "INT", "POLI PENYAKIT DALAM - REGULER"},
	{"233478", "dr. Rizky Hidayat, Sp.N", "Saraf", "SAR", "POLI SARAF - REGULER"},
	{"112233", "dr. Bambang Wijaya, Sp.B", "Bedah Umum", "BED", "POLI BEDAH UMUM - REGULER"},
	{"114455", "dr. Anisa Permata, Sp.A", "Anak", "ANA", "POLI ANAK - REGULER"},
	{"116677", "dr. Siti Rahmawati, Sp.OG", "Obstetri & Ginekologi", "OBG", "POLI KEBIDANAN & KANDUNGAN"},
	{"118899", "dr. Hendra Gunawan, Sp.M", "Mata", "MAT", "POLI MATA - REGULER"},
	{"120011", "dr. Arya Perkasa, Sp.JP", "Kardiologi", "JAN", "POLI JANTUNG & PEMBULUH DARAH"},
	{"12348", "dr. Cindy Lestari, Sp.M", "Mata", "MAT", "POLI MATA - REGULER"},
}

var pasienList = buildPasien()
var rujukanList = buildRujukan()
var spriList = buildSPRI()

// buildPasien membuat 50 pasien dengan skenario lengkap.
func buildPasien() []Pasien {
	depan := []string{"Ahmad", "Dewi", "Chandra", "Nurul", "Eko", "Anisa", "Guruh", "Endang", "Irfan", "Gita"}
	belakang := []string{"Fauzi", "Lestari", "Wijaya", "Hidayati", "Prasetyo", "Rahma", "Soekarno", "Susilowati", "Hakim", "Gutawa"}
	list := make([]Pasien, 0, 50)
	for i := 0; i < 50; i++ {
		kelas := fmt.Sprint(i%3 + 1)
		status := "AKTIF"
		noRujukan := ""
		noSPRI := ""
		switch {
		case i >= 40 && i < 45:
			status = "MENUNGGAK"
		case i >= 45:
			status = "NON AKTIF"
		}
		if i >= 30 && i < 40 {
			noRujukan = fmt.Sprintf("230707011026P%06d", 153+i)
		}
		if i >= 25 && i < 30 {
			noSPRI = fmt.Sprintf("0240R0171026K%06d", 188+i-25)
		}
		list = append(list, Pasien{
			NoKartu:   fmt.Sprintf("0002050000%03d", 48+i),
			NIK:       fmt.Sprintf("3517000000000%03d", 48+i),
			Nama:      fmt.Sprintf("%s %s (%02d)", depan[i%10], belakang[(i/10)%10], i+1),
			Sex:       []string{"L", "P"}[i%2],
			TglLahir:  fmt.Sprintf("19%02d-%02d-%02d", 70+i%25, i%12+1, i%28+1),
			Kelas:     kelas,
			Status:    status,
			NoRujukan: noRujukan,
			NoSPRI:    noSPRI,
		})
	}
	return list
}

// buildRujukan membuat 50 surat rujukan FKTP.
func buildRujukan() []Rujukan {
	faskes := []string{
		"PUSKESMAS SELAPARANG", "PUSKESMAS MATARAM", "PUSKESMAS CAKRANEGARA",
		"PUSKESMAS AMPENAN", "PUSKESMAS TANJUNG KARANG", "KLINIK SITI HAJAR",
		"RS ISLAM SITI HAJAR MATARAM",
	}
	diagnosa := []string{
		"Essential (primary) hypertension", "Acute nasopharyngitis [common cold]",
		"Type 2 diabetes mellitus without complications", "Gastritis, unspecified",
		"Low back pain", "Fever, unspecified",
	}
	list := make([]Rujukan, 0, 50)
	for i := 0; i < 50; i++ {
		p := pasienList[i%len(pasienList)]
		list = append(list, Rujukan{
			NoRujukan:     fmt.Sprintf("230707011026P%06d", 153+i),
			TglKunjungan:  fmt.Sprintf("2026-%02d-%02d", 9+i%3, 1+i%28),
			NoKartu:       p.NoKartu,
			NamaPasien:    p.Nama,
			FaskesPerujuk: faskes[i%len(faskes)],
			PoliTujuan:    poliList[i%len(poliList)].Nama,
			Diagnosa:      diagnosa[i%len(diagnosa)],
		})
	}
	return list
}

// buildSPRI membuat 36 Surat Perintah Rawat Inap.
func buildSPRI() []SPRI {
	list := make([]SPRI, 0, 36)
	for i := 0; i < 36; i++ {
		p := pasienList[i%len(pasienList)]
		d := dokterList[i%len(dokterList)]
		list = append(list, SPRI{
			NoSPRI:          fmt.Sprintf("0240R0171026K%06d", 188+i),
			TglRencanaRanap: fmt.Sprintf("2026-11-%02d", 1+i%28),
			NoKartu:         p.NoKartu,
			NamaPasien:      p.Nama,
			DPJP:            d.Nama + " (" + d.Kode + ")",
			Unit:            d.KodePoli,
		})
	}
	return list
}

func findPasien(noKartu string) (Pasien, bool) {
	for _, p := range pasienList {
		if p.NoKartu == noKartu || p.NIK == noKartu {
			return p, true
		}
	}
	return Pasien{}, false
}

func findDokter(kode string) (Dokter, bool) {
	for _, d := range dokterList {
		if d.Kode == kode {
			return d, true
		}
	}
	return Dokter{}, false
}

func findRujukan(no string) (Rujukan, bool) {
	for _, r := range rujukanList {
		if r.NoRujukan == no {
			return r, true
		}
	}
	return Rujukan{}, false
}

func findPoli(kode string) (Poli, bool) {
	for _, p := range poliList {
		if strings.EqualFold(p.Kode, kode) {
			return p, true
		}
	}
	return Poli{}, false
}

func statusKode(status string) string {
	switch status {
	case "AKTIF":
		return "0"
	case "MENUNGGAK":
		return "1"
	default:
		return "2"
	}
}

// pesertaFromMaster membentuk response peserta dari master data.
func pesertaFromMaster(p Pasien) map[string]any {
	return map[string]any{
		"noKartu": p.NoKartu, "nik": p.NIK, "nama": p.Nama, "sex": p.Sex, "tglLahir": p.TglLahir,
		"hakKelas":      map[string]string{"kode": p.Kelas, "keterangan": "KELAS " + p.Kelas},
		"statusPeserta": map[string]string{"kode": statusKode(p.Status), "keterangan": p.Status},
		"jenisPeserta":  map[string]string{"kode": "13", "keterangan": "PESERTA SIMULASI"},
		"provUmum":      map[string]string{"kdProvider": "0114U163", "nmProvider": "PKM SIMULASI"},
		"mr":            map[string]any{"noMR": "SIM-0001", "noTelepon": "080000000001"},
	}
}
