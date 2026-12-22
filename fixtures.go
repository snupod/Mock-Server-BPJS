package main

// Fixture response asli BPJS hasil ekstraksi docs/*.txt.
// Dipakai mock server agar respons lebih mirip server BPJS sebenarnya.

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/url"
	"strings"
)

//go:embed fixtures
var fixtureFS embed.FS

func loadFixtures() map[string]any {
	m := map[string]any{}
	err := fs.WalkDir(fixtureFS, "fixtures", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".json") {
			return nil
		}
		rel := strings.TrimPrefix(p, "fixtures/")
		parts := strings.SplitN(rel, "/", 2)
		if len(parts) != 2 {
			return nil
		}
		b, err := fixtureFS.ReadFile(p)
		if err != nil {
			return err
		}
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		m[parts[0]+"/"+strings.TrimSuffix(parts[1], ".json")] = v
		return nil
	})
	if err != nil {
		log.Printf("gagal memuat fixture: %v", err)
	}
	return m
}

// responseFor memilih fixture asli bila ada, jika tidak data simulasi.
func (s *server) responseFor(service string, ep Endpoint, rest string, q url.Values) any {
	if v, ok := s.fixtures[service+"/"+ep.Key]; ok {
		return v
	}
	return sampleFor(service, ep, rest, q)
}
