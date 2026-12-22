package main

// Simulasi response Apotek Online.

import (
	"net/url"
	"strings"
)

func sampleApotek(ep Endpoint, rest string, q url.Values) map[string]any {
	p := strings.ToLower(ep.Path)
	switch {
	case strings.Contains(p, "settingppk"):
		return map[string]any{
			"kode": "0112A017", "namaapoteker": "apt. Simulasi", "namakepala": "Kepala Apotek",
			"jabatankepala": "Kepala Apotek", "nipkepala": "34567", "siup": "1112233",
			"alamat": "Jl. Simulasi No. 1", "kota": "JAKARTA SELATAN",
			"namaverifikator": "verifikator", "nppverifikator": "12345",
			"namapetugasapotek": "petugas", "nippetugasapotek": "23456", "checkstock": "False",
		}
	case strings.Contains(p, "referensi/ppk"):
		return map[string]any{"faskes": []map[string]string{{"kode": "00161001", "nama": "PUSKESMAS SIMULASI - KAB. SIMEULUE"}}}
	case strings.Contains(p, "referensi/dpho"):
		return map[string]any{"list": []map[string]any{{
			"kodeobat": "11250805294", "namaobat": "Levotiroksin 150 tab 150 mcg", "prb": "False",
			"kronis": "True", "kemo": "False", "harga": "1550", "restriksi": nil, "generik": "Levotiroksin",
			"aktif": nil, "sedia": "150", "stok": "100",
		}}}
	case strings.Contains(p, "referensi/obat"):
		return map[string]any{"list": []map[string]string{{"kode": "13210404174", "nama": "Amlodipin 5 tab 5 mg", "harga": "75"}}}
	case strings.Contains(p, "referensi/poli"):
		return map[string]any{"poli": []map[string]string{{"kode": "INT", "nama": "Poli Penyakit Dalam"}}}
	case strings.Contains(p, "referensi/spesialistik"):
		return map[string]any{"list": []map[string]string{{"kode": "11", "nama": "Spesialis Anestesiologi"}, {"kode": "27", "nama": "Spesialis Forensik"}}}
	case strings.HasPrefix(strings.Trim(p, "/"), "sep/"):
		return map[string]any{
			"noSep": "1202R0010318V000092", "faskesasalresep": "1202R001", "nmfaskesasalresep": "RSUP SIMULASI",
			"nokartu": "0000648450639", "namapeserta": "PESERTA SIMULASI", "jnskelamin": "P",
			"tgllhr": "1990-10-01", "pisat": "4", "kdjenispeserta": "21", "nmjenispeserta": "PBI (APBN)",
			"kodebu": "00000021", "namabu": "PBI (APBN)", "tglsep": today(), "tglplgsep": today(),
			"jnspelayanan": "RJTL", "nmdiag": "Supervision of normal first pregnancy", "poli": "OBGYN",
			"flagprb": "0", "namaprb": "", "kodedokter": "", "namadokter": nil,
		}
	case strings.Contains(p, "pelayanan/obat/hapus") || strings.Contains(p, "obat/") && ep.Method == "DELETE":
		return map[string]any{"message": "Data berhasil dihapus."}
	case strings.Contains(p, "obat/daftar"):
		return map[string]any{
			"detailsep": map[string]any{
				"noSepApotek": "1801A00104190000001", "noSepAsal": "1801R0010419V000001",
				"noresep": "12345", "nokartu": "0000000000044", "nmpst": "PESERTA SIMULASI",
				"kdjnsobat": "1", "nmjnsobat": "Obat PRB", "tglpelayanan": today(),
				"listobat": map[string]string{
					"kodeobat": "25180404057", "namaobat": "Amlodipin 10 tab 10 mg", "tipeobat": "N",
					"signa1": "1.00", "signa2": "1.00", "hari": "23.00", "permintaan": "",
					"jumlah": "23.00", "harga": "2797",
				},
			},
		}
	case strings.Contains(p, "riwayatobat"):
		return map[string]any{"list": map[string]any{
			"nokartu": "0000000000044", "namapeserta": "PESERTA SIMULASI", "tgllhr": "1973-11-03",
			"history": []map[string]string{
				{"nosjp": "1101A00309180000002", "tglpelayanan": today(), "noresep": "00001", "kodeobat": "12180400002", "namaobat": "Akarbose 50 tab 50 mg", "jmlobat": "46.00"},
				{"nosjp": "1101A00309180000003", "tglpelayanan": today(), "noresep": "00002", "kodeobat": "12180401313", "namaobat": "Triheksilfenidil 2 tab 2 mg", "jmlobat": "60.00"},
			},
		}}
	case strings.Contains(p, "monitoring/klaim"):
		return map[string]any{"rekap": map[string]any{
			"jumlahdata": "2", "totalbiayapengajuan": "35646930", "totalbiayasetuju": "0",
			"listsep": []map[string]string{
				{"nosepapotek": "1801A00104190000002", "nosepaasal": "1801R0010419V000001", "nokartu": "0000000000044", "namapeserta": "PESERTA SIMULASI", "noresep": "00001", "jnsobat": "Obat Kemoterapi", "tglpelayanan": today(), "biayapengajuan": "35646930", "biayasetuju": "0"},
			},
		}}
	case strings.Contains(p, "prb"):
		return map[string]any{"list": []map[string]any{{
			"nokartu": "0000000000044", "namapeserta": "PESERTA SIMULASI", "nosep": "1801R0010419V000001",
			"tglsep": today(), "programprb": "Hipertensi",
		}}}
	case strings.Contains(p, "resep"):
		return map[string]any{"noResep": "12345", "message": "Resep tersimpan"}
	case strings.Contains(p, "obat"):
		return map[string]any{"message": "Obat tersimpan", "kodeobat": "25180404057"}
	}
	return map[string]any{"message": "Simulasi Apotek OK", "endpoint": ep.Label, "path": ep.Path}
}
