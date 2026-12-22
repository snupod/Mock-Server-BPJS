// fixturegen mengekstrak contoh response JSON asli BPJS dari docs/*.txt
// menjadi fixture yang dipakai mock server (Go murni).
//
// Usage:
//
//	go run ./tools/fixturegen -docs ../docs -spec spec/endpoints.json -out fixtures
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Endpoint struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Method string `json:"method"`
	Path   string `json:"path"`
}

type Service struct {
	Label     string     `json:"label"`
	Prefixes  []string   `json:"prefixes"`
	Endpoints []Endpoint `json:"endpoints"`
}

type Spec struct {
	Services map[string]Service `json:"services"`
}

// docMap: service -> file dokumentasi lokal.
var docMap = map[string]string{
	"vclaim":         "vclaim.txt",
	"antrean_rs":     "antreanrs.txt",
	"antrean_fktp":   "antreanfktp.txt",
	"apotek":         "apotek.txt",
	"pcare":          "pcare.txt",
	"icare":          "icare.txt",
	"ws_rekam_medis": "rekammedis.txt",
	"aplicares":      "aplicares.txt",
	"tools":          "batalkodebooking.txt",
}

func norm(p string) string {
	p = strings.ToLower(p)
	for _, v := range []string{"{service name}", "{service_name}"} {
		p = strings.ReplaceAll(p, v, "")
	}
	var b strings.Builder
	in := false
	for _, r := range p {
		if r == '{' {
			in = true
			b.WriteRune('{')
			continue
		}
		if in {
			if r == '}' {
				in = false
				b.WriteRune('}')
			}
			continue
		}
		b.WriteRune(r)
	}
	p = b.String()
	if i := strings.Index(p, "?"); i >= 0 {
		p = p[:i]
	}
	p = strings.TrimRight(p, "\"' )]")
	p = strings.TrimRight(p, "/")
	return p
}

func segments(p string) []string {
	return strings.FieldsFunc(norm(p), func(r rune) bool { return r == '/' })
}

func sameShape(a, b string) bool {
	sa, sb := segments(a), segments(b)
	if len(sa) != len(sb) {
		return false
	}
	for i := range sa {
		if sa[i] == sb[i] {
			continue
		}
		if sa[i] == "{}" && sb[i] == "{}" {
			continue
		}
		return false
	}
	return true
}

type block struct {
	line int
	json any
}

// parseJSONBlocks mencari blok JSON yang valid di rentang baris.
func parseJSONBlocks(lines []string, start, end int) []block {
	var blocks []block
	for i := start; i < end; i++ {
		t := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(t, "{") && !strings.HasPrefix(t, "[") {
			continue
		}
		depth := 0
		started := false
		j := i
		for ; j < end; j++ {
			for _, r := range lines[j] {
				switch r {
				case '{', '[':
					depth++
					started = true
				case '}', ']':
					depth--
				}
			}
			if started && depth <= 0 {
				break
			}
		}
		var v any
		if err := json.Unmarshal([]byte(strings.Join(lines[i:j+1], "\n")), &v); err == nil {
			blocks = append(blocks, block{line: i, json: v})
		}
		i = j
	}
	return blocks
}

func classify(b block) string {
	m, ok := b.json.(map[string]any)
	if !ok {
		return "unknown"
	}
	if _, has := m["response"]; has {
		return "response"
	}
	if _, has := m["metaData"]; has {
		return "response"
	}
	if _, has := m["metadata"]; has {
		return "response"
	}
	if _, has := m["request"]; has {
		return "request"
	}
	return "unknown"
}

func main() {
	docsDir := flag.String("docs", "../docs", "folder docs/*.txt")
	specPath := flag.String("spec", "spec/endpoints.json", "file spec endpoint")
	outDir := flag.String("out", "fixtures", "folder output fixture")
	flag.Parse()

	raw, err := os.ReadFile(*specPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gagal baca spec:", err)
		os.Exit(1)
	}
	var spec Spec
	if err := json.Unmarshal(raw, &spec); err != nil {
		fmt.Fprintln(os.Stderr, "spec tidak valid:", err)
		os.Exit(1)
	}

	total := 0
	for service, file := range docMap {
		svc, ok := spec.Services[service]
		if !ok {
			continue
		}
		fp := filepath.Join(*docsDir, file)
		data, err := os.ReadFile(fp)
		if err != nil {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")

		var marks []struct {
			line int
			p    string
		}
		for i, line := range lines {
			lower := strings.ToLower(line)
			idx := strings.Index(lower, "{base")
			if idx < 0 {
				continue
			}
			rest := line[idx:]
			if k := strings.Index(rest, "}"); k >= 0 {
				marks = append(marks, struct {
					line int
					p    string
				}{i, strings.TrimSpace(rest[k+1:])})
			}
		}

		fixtures := map[string]any{}
		for k, mark := range marks {
			end := len(lines)
			if k+1 < len(marks) {
				end = marks[k+1].line
			}
			var ep *Endpoint
			for idx := range svc.Endpoints {
				if sameShape(svc.Endpoints[idx].Path, mark.p) {
					ep = &svc.Endpoints[idx]
					break
				}
			}
			if ep == nil {
				continue
			}
			blocks := parseJSONBlocks(lines, mark.line, end)
			var chosen *block
			var lastResponse, lastOther *block
			for bi := range blocks {
				switch classify(blocks[bi]) {
				case "response":
					lastResponse = &blocks[bi]
				case "request":
				default:
					lastOther = &blocks[bi]
				}
			}
			chosen = lastResponse
			if chosen == nil {
				chosen = lastOther
			}
			if chosen == nil {
				continue
			}
			val := chosen.json
			if m, ok := val.(map[string]any); ok {
				if inner, has := m["response"]; has {
					val = inner
				}
			}
			if val == nil || val == "" {
				continue
			}
			if _, exists := fixtures[ep.Key]; !exists {
				fixtures[ep.Key] = val
			}
		}

		if len(fixtures) == 0 {
			continue
		}
		dir := filepath.Join(*outDir, service)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for key, val := range fixtures {
			b, err := json.MarshalIndent(val, "", "  ")
			if err != nil {
				continue
			}
			if err := os.WriteFile(filepath.Join(dir, key+".json"), b, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			total++
		}
		fmt.Printf("%s: %d fixture\n", service, len(fixtures))
	}
	fmt.Println("Total fixture:", total)
}
