package main

// Dump data simulasi semua endpoint ke folder (untuk fixture uji coba).

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func dumpAll(s *server, dir string) error {
	count := 0
	for service, svc := range s.spec.Services {
		sdir := filepath.Join(dir, service)
		if err := os.MkdirAll(sdir, 0o755); err != nil {
			return err
		}
		for i, ep := range svc.Endpoints {
			payload := map[string]any{
				"service":  service,
				"method":   ep.Method,
				"path":     ep.Path,
				"label":    ep.Label,
				"key":      ep.Key,
				"response": s.responseFor(service, ep, ep.Path, url.Values{}),
			}
			b, err := json.MarshalIndent(payload, "", "  ")
			if err != nil {
				return err
			}
			name := fmt.Sprintf("%03d_%s.json", i+1, sanitizeName(ep.Key))
			if err := os.WriteFile(filepath.Join(sdir, name), b, 0o644); err != nil {
				return err
			}
			count++
		}
	}
	log.Printf("Dump %d endpoint ke %s", count, dir)
	return nil
}

func sanitizeName(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		}
		return r
	}, s)
}
