package main

// Dispatcher response simulasi per service + helper umum.

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

// State sederhana agar respons konsisten (nomor SEP/antrean bertambah)
// selama server berjalan.
var (
	stateMu    sync.Mutex
	sepSeq     int
	farmasiSeq int
	antreanSeq = map[string]int{}
)

func nextSEP() string {
	stateMu.Lock()
	defer stateMu.Unlock()
	sepSeq++
	return fmt.Sprintf("0301R001%sV%06d", time.Now().Format("0102"), sepSeq)
}

func nextAntrean(poli string) int {
	stateMu.Lock()
	defer stateMu.Unlock()
	antreanSeq[poli]++
	return antreanSeq[poli]
}

func nextFarmasi() int {
	stateMu.Lock()
	defer stateMu.Unlock()
	farmasiSeq++
	return farmasiSeq
}

func pathSegments(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

// seg mengambil segmen ke-i (mendukung indeks negatif).
func seg(p string, i int) string {
	s := pathSegments(p)
	if i < 0 {
		i = len(s) + i
	}
	if i < 0 || i >= len(s) {
		return ""
	}
	return s[i]
}

func lastSeg(p string) string { return seg(p, -1) }

func today() string { return time.Now().Format("2006-01-02") }

func sampleFor(service string, ep Endpoint, rest string, q url.Values) any {
	switch service {
	case "vclaim":
		return sampleVClaim(ep, rest, q)
	case "antrean_rs":
		return sampleAntreanRS(ep, rest, q)
	case "antrean_fktp":
		return sampleAntreanFKTP(ep, rest, q)
	case "apotek":
		return sampleApotek(ep, rest, q)
	case "pcare":
		return samplePCare(ep, rest, q)
	case "icare":
		return sampleICare(ep, rest, q)
	case "ws_rekam_medis":
		return sampleRekamMedis(ep, rest, q)
	case "aplicares":
		return sampleAplicares(ep, rest, q)
	case "tools":
		return map[string]any{"message": "Simulasi batal kode booking batch OK", "total": 0, "results": []any{}}
	}
	return map[string]any{"message": "Simulasi OK", "service": service, "endpoint": ep.Label, "path": ep.Path}
}
