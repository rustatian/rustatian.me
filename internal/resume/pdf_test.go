package resume

import (
	"bytes"
	"regexp"
	"strconv"
	"sync"
	"testing"

	"github.com/rustatian/rustatian.me/internal/profile"
)

func TestDefaultData(t *testing.T) {
	d := DefaultData()

	if d.Profile != profile.Profile {
		t.Errorf("Profile = %+v, want %+v", d.Profile, profile.Profile)
	}
	if len(d.Enterprise) != 5 {
		t.Errorf("len(Enterprise) = %d, want 5", len(d.Enterprise))
	}
	if len(d.OSS) != 2 {
		t.Fatalf("len(OSS) = %d, want 2", len(d.OSS))
	}
	if d.OSS[0].Org != "RoadRunner" || d.OSS[1].Org != "Rapira" {
		t.Errorf("OSS orgs = [%q, %q], want [RoadRunner, Rapira]", d.OSS[0].Org, d.OSS[1].Org)
	}
	for _, entry := range append(d.Enterprise, d.OSS...) {
		if entry.OmitFromPrint {
			t.Errorf("DefaultData included OmitFromPrint entry %q", entry.Org)
		}
	}
	if len(d.SkillGroups) != len(profile.SkillGroups) {
		t.Errorf("len(SkillGroups) = %d, want %d", len(d.SkillGroups), len(profile.SkillGroups))
	}
	if len(d.Certifications) != 2 {
		t.Errorf("len(Certifications) = %d, want 2", len(d.Certifications))
	}
}

func TestGeneratePDF(t *testing.T) {
	defaultBytes, err := GeneratePDF(DefaultData())
	if err != nil {
		t.Fatalf("GeneratePDF(DefaultData()) err = %v", err)
	}
	if !bytes.HasPrefix(defaultBytes, []byte("%PDF-")) {
		t.Fatalf("PDF missing %%PDF- header")
	}
	if !bytes.HasSuffix(bytes.TrimSpace(defaultBytes), []byte("%%EOF")) {
		t.Fatalf("PDF missing %%%%EOF trailer")
	}
	if !bytes.Contains(bytes.ToLower(defaultBytes), []byte("openmono")) {
		t.Errorf("PDF missing embedded OpenMono font marker")
	}
	if !bytes.Contains(defaultBytes, []byte("/ToUnicode")) {
		t.Errorf("PDF missing /ToUnicode cmap required for ATS text extraction")
	}

	wantURIs := []string{
		"mailto:piashchynski.valery@gmail.com",
		"https://github.com/rustatian",
		"https://www.linkedin.com/in/rustatian/",
		"https://rustatian.me",
		"https://roadrunner.dev",
		"https://rapira.rs",
	}
	for _, uri := range wantURIs {
		if !bytes.Contains(defaultBytes, []byte(uri)) {
			t.Errorf("PDF missing clickable URI annotation %q", uri)
		}
	}

	pages := parsePageCount(t, defaultBytes)
	if pages != 2 {
		t.Errorf("PDF page count = %d, want 2", pages)
	}

	t.Run("deterministic across sequential and concurrent calls", func(t *testing.T) {
		second, err := GeneratePDF(DefaultData())
		if err != nil {
			t.Fatalf("second GeneratePDF err = %v", err)
		}
		if !bytes.Equal(defaultBytes, second) {
			t.Errorf("sequential GeneratePDF calls produced different bytes (%d vs %d)", len(defaultBytes), len(second))
		}

		const workers = 4
		results := make([][]byte, workers)
		errs := make([]error, workers)
		var wg sync.WaitGroup
		for i := range workers {
			wg.Go(func() {
				results[i], errs[i] = GeneratePDF(DefaultData())
			})
		}
		wg.Wait()

		for i := range workers {
			if errs[i] != nil {
				t.Fatalf("worker %d err = %v", i, errs[i])
			}
			if !bytes.Equal(defaultBytes, results[i]) {
				t.Errorf("worker %d produced different PDF bytes", i)
			}
		}
	})

	cases := []struct {
		name string
		data Data
	}{
		{
			name: "minimal empty sections",
			data: Data{
				Profile: profile.Info{Name: "Minimal Engineer"},
			},
		},
		{
			name: "long org and stack wrap to separate line",
			data: Data{
				Profile: profile.Info{
					Name:     "Long Stack Test",
					Location: "Wrocław, Poland",
					Email:    "test@example.com",
					Bio:      "Summary line.",
				},
				Enterprise: []profile.TimelineEntry{
					{
						Date:  "01/2020 - Present",
						Role:  "Principal Systems Engineer",
						Org:   "Very Long Enterprise Organization Name With Multiple Subsidiaries",
						Stack: "Rust, Go, Python, Kubernetes, PostgreSQL, Redis, Kafka, Temporal, Prometheus, Grafana, Datadog, OpenTelemetry",
						Bullets: []string{
							"Built a high-throughput distributed orchestration engine across many regions.",
						},
					},
				},
				OSS: []profile.TimelineEntry{
					{
						Date:        "01/2021 - Present",
						Role:        "Creator and lead maintainer of a very long open source runtime name",
						Org:         "SuperLongOSSProject",
						Website:     "https://example.com",
						WebsiteText: "example.com",
						Href:        "https://github.com/example/very-long-repository-name",
						HrefText:    "github.com/example/very-long-repository-name",
						Stack:       "Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, LLVM PGO",
						Bullets: []string{
							"Delivered measurable latency improvements across production workloads.",
						},
					},
				},
				SkillGroups: []profile.SkillGroup{
					{Key: "Languages", Value: "Go, Rust, Python, C, SQL"},
				},
			},
		},
		{
			name: "Polish UTF-8 characters",
			data: Data{
				Profile: profile.Info{
					Name:     "Valery Piashchynski",
					Location: "Wrocław, Poland",
					Email:    "piashchynski.valery@gmail.com",
					Bio:      "Diacritics check: ą ć ę ł ń ó ś ź ż Ą Ć Ę Ł Ń Ó Ś Ź Ż",
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := GeneratePDF(tc.data)
			if err != nil {
				t.Fatalf("GeneratePDF err = %v", err)
			}
			if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(out), []byte("%%EOF")) {
				t.Fatalf("invalid PDF framing for case %q", tc.name)
			}
			if n := parsePageCount(t, out); n < 1 {
				t.Errorf("page count = %d, want >= 1", n)
			}
		})
	}
}

var pageCountRe = regexp.MustCompile(`/Type\s*/Pages\b[^>]*?/Count\s+(\d+)`)

func parsePageCount(t *testing.T, pdf []byte) int {
	t.Helper()
	m := pageCountRe.FindSubmatch(pdf)
	if len(m) < 2 {
		t.Fatalf("could not locate /Type /Pages /Count in generated PDF")
	}
	n, err := strconv.Atoi(string(m[1]))
	if err != nil {
		t.Fatalf("parse page count %q: %v", m[1], err)
	}
	return n
}
