package main

// Pencatatan riwayat panggilan API (untuk halaman Monitoring Bridging).

import (
	"net/http"
	"sync"
	"time"
)

type logEntry struct {
	Time    string `json:"time"`
	Service string `json:"service"`
	Method  string `json:"method"`
	Path    string `json:"path"`
	Status  int    `json:"status"`
}

type logStore struct {
	mu    sync.Mutex
	items []logEntry
}

var reqLogs = &logStore{}

// add menyimpan log terbaru di depan, maksimal 200 entri.
func (l *logStore) add(e logEntry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items = append([]logEntry{e}, l.items...)
	if len(l.items) > 200 {
		l.items = l.items[:200]
	}
}

func (l *logStore) list() []logEntry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]logEntry, len(l.items))
	copy(out, l.items)
	return out
}

// statusRecorder menangkap status HTTP untuk log.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

func loggablePath(p string) bool {
	return !(p == "/" || p == "/ui" || p == "/index.html" || p == "/health" ||
		p == "/__spec" || p == "/__admin/state" || p == "/__admin/state/detail" ||
		p == "/__admin/logs" || p == "/__admin/master" || p == "/__admin/clients" ||
		p == "/__admin/reset" || len(p) >= 8 && p[:8] == "/static/")
}

func nowLogTime() string { return time.Now().Format("2006-01-02 15:04:05") }
