# BPJS Mock Server (Go)

Server simulasi Web Service BPJS Kesehatan. Meniru mekanisme BPJS yang sebenarnya:

- Routing semua service dari katalog: VClaim, Antrean RS, Antrean FKTP, Apotek, PCare, i-Care, Rekam Medis, Aplicares, Tools (9 service, 175 endpoint).
- Prefix produksi maupun development (`/vclaim-rest`, `/vclaim-rest-dev`, `/wsihs`, `/ihs_dev`, dst).
- Validasi header `x-cons-id`, `x-timestamp`, `x-signature` (HMAC-SHA256), dan `user_key` aktif secara default seperti server asli; longgarkan dengan `-strict=false`.
- Parameter path yang kosong ditolak (`metaData code 201`, guard simulasi).
- Pemetaan aturan validasi yang terbukti vs simulasi: `docs/VALIDASI_TERBUKTI.md`.
- Envelope response BPJS: `{"metaData":{"code":"200","message":"OK"},"response":"<terenkripsi>"}`.
- Enkripsi response identik dengan BPJS: kompresi LZString lalu AES-256-CBC, key `sha256(consId+secretKey+timestamp)`, IV = 16 byte pertama key hash.
- Endpoint sisi RS (`/rs/*`) dibalas JSON biasa seperti server RS nyata.
- **116 response memakai contoh asli BPJS** yang diekstrak dari `docs/*.txt`; sisanya data simulasi.
- Skenario error bisa dipaksa dengan query `?scenario=error` (metaData code 201).
- Perilaku stateful: SEP (insert → bisa dicari/diubah/dihapus), antrean (ambil/panggil/batal/check-in + Task ID 1-7), ketersediaan bed Aplicares, dan resep Apotek.
- Validasi meniru simulator BPJS: noKartu 13 digit, tglSep ≤ hari ini, jnsPelayanan 1/2, poli tujuan wajib, status peserta aktif, rujukan valid, antrean selesai tidak bisa dibatalkan. Kode error dirangkum di `docs/KODE_ERROR_BPJS.md`.
- Validasi body: JSON tidak valid dibalas `metaData code 201`.
- Data simulasi per service dengan state sederhana (nomor SEP/antrean bertambah selama server hidup).

## Menjalankan

```powershell
cd mock-server
go run . -port 8080
```

Atau build:

```powershell
go build -o bpjs-mock.exe .
.\bpjs-mock.exe -port 8080
```

Buka `http://127.0.0.1:8080/` untuk UI tester (sidebar semua service & endpoint, form request, response otomatis didekripsi), atau `http://127.0.0.1:8080/health` untuk health check.

## UI Tester

Halaman `/` meniru UI katalog PHP (`public/catalog.php`): header putih dengan logo, toggle Mode DEV/PROD, pilihan API Version, sidebar accordion semua service, daftar endpoint, form request, dan panel response.

- Kredensial **diterbitkan server** (lihat bagian Kredensial), bukan diisi sebagai client.
- Signature HMAC-SHA256 dibuat otomatis di browser dari kredensial client terpilih.
- Response envelope ditampilkan mentah lalu didekripsi di browser (AES-256-CBC + LZString via WebCrypto).
- Header otomatis per service: `X-authorization` (PCare), `x-username`/`x-password` lalu `x-token` (Antrean FKTP), kredensial WS RS (Antrean RS).
- Skenario error/empty/html/maintenance, delay, monitoring state, dan reset state.

Data untuk UI disediakan lewat `GET /__spec`.

## Kredensial (server sebagai BPJS)

Server memegang kredensial dan menerbitkannya, bukan client yang mengisinya:

- Kredensial awal dari flag `-cons-id`, `-secret-key`, `-user-key`, `-pcare-user`, `-pcare-pass`, `-pcare-app`.
- `GET /__admin/clients` melihat semua kredensial; `POST /__admin/clients {"name":"..."}` menerbitkan yang baru.
- `GET /antreanfktp/auth` (dengan `x-username`/`x-password`) menerbitkan token; endpoint FKTP lain wajib `x-token` dari token itu.
- PCare wajib header `X-authorization: base64(user:pass:app)` sesuai kredensial terbitan.

## Mode dump data (fixture)

Menulis data simulasi semua endpoint ke file JSON per service, lalu keluar:

```powershell
.\bpjs-mock.exe -dump dump
```

Hasil: `dump/<service>/<nomor>_<key>.json` (175 file, 9 folder). Cocok dipakai sebagai fixture UAT, seeding database, atau bahan server bayangan.

## Skenario gangguan & kontrol state

Query parameter untuk menguji penanganan error di aplikasi:

| Query | Efek |
|---|---|
| `?scenario=error` | Envelope error, metaData code 201 |
| `?scenario=empty` | Envelope sukses dengan `"response": ""` |
| `?scenario=html` | Halaman HTML error (HTTP 500), seperti kejadian nyata di BPJS |
| `?scenario=maintenance` | Halaman HTML maintenance (HTTP 503) |
| `?delay=500` | Menunda response N milidetik (maks 10 detik) |

Kontrol state (berguna untuk UAT):

```powershell
# lihat isi state (jumlah SEP, antrean, task, resep, bed)
Invoke-WebRequest http://127.0.0.1:8080/__admin/state -UseBasicParsing

# reset state ke kondisi awal
Invoke-WebRequest -Method POST http://127.0.0.1:8080/__admin/reset -UseBasicParsing
```

## Flag

| Flag | Default | Keterangan |
|---|---|---|
| `-port` | 8080 | Port server |
| `-host` | 127.0.0.1 | Alamat bind |
| `-cons-id` | mock-cons-id | Consumer ID yang diharapkan |
| `-secret-key` | mock-secret-key | Secret untuk validasi signature |
| `-user-key` | mock-user-key | User key yang diharapkan |
| `-strict` | true | Validasi signature/cons-id/user_key seperti server asli (`false` untuk melonggarkan) |
| `-encrypt` | true | Enkripsi response; `-encrypt=false` untuk JSON polos |
| `-dump` | "" | Dump semua data simulasi ke folder lalu keluar |

## Struktur

| File | Isi |
|---|---|
| `main.go` | Server, routing, validasi header, envelope, flag |
| `sample.go` | Dispatcher per service + helper + state |
| `service_vclaim.go` | Data simulasi VClaim (peserta, SEP, rujukan, rencana kontrol, PRB, referensi, monitoring, LPK) |
| `service_antrean.go` | Data simulasi Antrean RS (sisi RS & BPJS) dan Antrean FKTP |
| `service_apotek.go` | Data simulasi Apotek (referensi, SEP, resep, obat, pelayanan, riwayat, klaim, PRB) |
| `service_pcare.go` | Data simulasi PCare (diagnosa, dokter, Prolanis, kunjungan, obat, pendaftaran, peserta, referensi) |
| `service_lainnya.go` | Data simulasi i-Care, Rekam Medis (FHIR), Aplicares |
| `fixtures.go` | Pemuat fixture response asli BPJS |
| `fixtures/<service>/*.json` | 112 response asli hasil ekstraksi `docs/*.txt` |
| `crypto.go` | Signature HMAC-SHA256 + enkripsi AES-256-CBC |
| `lzstring.go` | Port LZString compressToEncodedURIComponent |
| `dump.go` | Generator dump data ke file JSON |
| `ui.html` | UI tester (Tailwind + WebCrypto) |
| `static/lz-string.min.js` | Library LZString untuk dekripsi di browser |
| `spec/endpoints.json` | Daftar 175 endpoint, di-embed lewat `go:embed` |
| `tools/fixturegen/main.go` | Regenerasi fixture response asli dari `docs/*.txt` (Go murni) |

## Regenerasi data

`spec/endpoints.json` adalah sumber kebenaran daftar endpoint (175 endpoint, 9 service) dan di-embed ke binary. Fixture response asli dapat dibuat ulang dari dokumentasi lokal dengan tool Go:

```powershell
go run ./tools/fixturegen -docs ..\docs -spec spec\endpoints.json -out fixtures
```

Tidak ada bagian runtime yang memakai PHP atau JavaScript; seluruh server dan tooling memakai Go.

## Mengarahkan aplikasi katalog ke mock

Aplikasi PHP membangun URL dari domain BPJS di `app/Bootstrap.php` (fungsi `getBaseUrl`). Untuk memakai mock, ganti domain menjadi `127.0.0.1:8080` (atau tambahkan override base URL), lalu isi `.env` dengan kredensial yang sama seperti flag mock (`mock-cons-id` / `mock-secret-key` / `mock-user-key`).

## Verifikasi

Sudah diuji:
- `go build`, `go vet`, dan `go test ./...` bersih (routing, vektor signature resmi BPJS, konvensi envelope per service, charset LZString).
- Roundtrip enkripsi: hasil kompresi LZString Go berhasil didekompresi library lz-string JS (acuan port PHP yang dipakai proyek) dan AES-256-CBC cocok.
- Mode strict: signature benar -> 200, signature salah -> 401; PCare tanpa `X-authorization` -> 401; Antrean FKTP tanpa kredensial/token -> 401.
- Konvensi envelope per service: VClaim/Apotek `metaData` code string; PCare/i-Care `metaData` code angka; Antrean RS/FKTP, Aplicares, Rekam Medis `metadata` code angka.
- VClaim, Aplicares, i-Care (`/wsihs` dan `/ihs_dev`), endpoint plain `/rs/*`, envelope terenkripsi, dan 404 untuk endpoint di luar spec.
- `-dump`: 168 file JSON di 9 folder service.
- Fixture asli BPJS (mis. data peserta lengkap) tersaji dan terdekripsi benar lewat server; `?scenario=error` mengembalikan metaData 201.
- Stateful: SEP hasil insert bisa diambil lewat `GET /SEP/{noSep}`, antrean bertambah saat diambil dan berubah saat dipanggil, Task ID tersimpan, update bed Aplicares langsung terlihat di read, dan body JSON invalid ditolak `metaData 201`.
