package site

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rustatian/rustatian.me/internal/ghdata"
)

func TestBuild(t *testing.T) {
	login := "rustatian"
	repos := 70
	followers := 209
	snap := &ghdata.Snapshot{
		User: ghdata.User{Login: &login, PublicRepos: &repos, Followers: &followers},
		Contributions: ghdata.Contributions{
			TotalContributions: 9640,
			Days: []ghdata.Day{
				{Date: "2026-11-28", Count: 5, Level: 3},
				{Date: "2026-11-29", Count: 12, Level: 4},
			},
		},
	}

	cases := []struct {
		name           string
		snapshot       *ghdata.Snapshot
		wantGitHubText string
	}{
		{name: "builds static site with GitHub snapshot", snapshot: snap, wantGitHubText: "9,640"},
		{name: "builds static site without GitHub snapshot", snapshot: nil, wantGitHubText: ""},
	}

	inlineScriptRe := regexp.MustCompile(`<script>(.*?)</script>`)
	inlineStyleRe := regexp.MustCompile(`\sstyle="`)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := t.TempDir()
			err := Build(Options{
				OutDir:    out,
				PublicDir: filepath.Join("..", "..", "public"),
				Snapshot:  tc.snapshot,
				Now:       time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
			})
			if err != nil {
				t.Fatalf("Build() err = %v", err)
			}

			homeHTML := mustRead(t, filepath.Join(out, "index.html"))
			notFoundHTML := mustRead(t, filepath.Join(out, "404", "index.html"))
			sitemap := mustRead(t, filepath.Join(out, "sitemap.xml"))

			// Verify CSP-pinned inline theme script on both pages, zero inline style attributes, and zero external font links.
			for name, doc := range map[string]string{"index.html": homeHTML, "404/index.html": notFoundHTML} {
				m := inlineScriptRe.FindStringSubmatch(doc)
				if len(m) != 2 || m[1] != InlineThemeScript {
					t.Errorf("%s inline theme script mismatch", name)
				}
				if inlineStyleRe.MatchString(doc) {
					t.Errorf("%s contains an inline style attribute forbidden by CSP", name)
				}
				if strings.Contains(doc, "fonts.googleapis.com") || strings.Contains(doc, "fonts.gstatic.com") {
					t.Errorf("%s contains external Google Fonts reference", name)
				}
			}

			if !strings.Contains(homeHTML, "Hosted on Google Cloud Run and Cloud DNS with DNSSEC.") {
				t.Error("index.html About dialog missing Google Cloud Run hosting text")
			}
			if strings.Contains(homeHTML, "Amazon S3, CloudFront, and Route 53") {
				t.Error("index.html still references AWS hosting in About dialog")
			}

			// Canonical / robots / OG invariants
			if !strings.Contains(homeHTML, `<link rel="canonical" href="https://rustatian.me/" />`) {
				t.Error("index.html missing canonical URL")
			}
			if strings.Contains(homeHTML, `noindex`) {
				t.Error("index.html must not contain noindex")
			}
			if !strings.Contains(notFoundHTML, `<meta name="robots" content="noindex, nofollow" />`) {
				t.Error("404/index.html missing noindex meta tag")
			}
			if strings.Contains(notFoundHTML, `rel="canonical"`) {
				t.Error("404/index.html must not contain a canonical link")
			}
			if !strings.Contains(sitemap, `<loc>https://rustatian.me/</loc>`) {
				t.Errorf("unexpected sitemap.xml:\n%s", sitemap)
			}

			// Optional GitHub section and Notepad log window presence
			if tc.wantGitHubText != "" {
				if !strings.Contains(homeHTML, tc.wantGitHubText) {
					t.Errorf("index.html missing GitHub contribution total %q", tc.wantGitHubText)
				}
				if !strings.Contains(homeHTML, `id="win-notepad"`) || !strings.Contains(homeHTML, `GitHub.log - Notepad`) {
					t.Error("index.html missing Notepad window for GitHub.log when snapshot is present")
				}
			} else {
				if strings.Contains(homeHTML, `id="activity"`) {
					t.Error("index.html should omit activity section when snapshot is nil")
				}
				if strings.Contains(homeHTML, `id="win-notepad"`) {
					t.Error("index.html should omit GitHub.log Notepad window when snapshot is nil")
				}
			}

			// Core Windows 95 app window shells
			wantShells := []string{
				`id="win-ie"`,
				`Microsoft Internet Explorer`,
				`id="win-wordpad"`,
				`Projects.rtf - WordPad`,
				`id="win-mail"`,
				`Mail.eml - Windows Messaging`,
				`id="win-games"`,
				`C:\WINDOWS\GAMES`,
				`id="win-minesweeper"`,
				`data-game="minesweeper"`,
				`id="win-solitaire"`,
				`data-game="solitaire"`,
				`id="win-skifree"`,
				`data-game="skifree"`,
				`id="win-about"`,
				`About Rustatian 95`,
			}
			for _, snippet := range wantShells {
				if !strings.Contains(homeHTML, snippet) {
					t.Errorf("index.html missing expected Windows 95 shell marker %q", snippet)
				}
			}

			// Verify hashed assets exist on disk
			assets, err := os.ReadDir(filepath.Join(out, "assets"))
			if err != nil {
				t.Fatalf("read dist/assets: %v", err)
			}
			wantAssetPrefixes := []string{"win95-", "app-", "favicon-", "minesweeper-", "solitaire-", "skifree-"}
			for _, f := range fontFaces {
				wantAssetPrefixes = append(wantAssetPrefixes, f.prefix+"-")
			}
			var cssName string
			fontHrefs := make([]string, 0, len(fontFaces))
			for _, prefix := range wantAssetPrefixes {
				found := false
				for _, entry := range assets {
					if strings.HasPrefix(entry.Name(), prefix) {
						found = true
						if prefix == "win95-" {
							cssName = entry.Name()
						}
						if strings.HasSuffix(entry.Name(), ".woff2") {
							fontHrefs = append(fontHrefs, "/assets/"+entry.Name())
						}
						break
					}
				}
				if !found {
					t.Errorf("dist/assets missing hashed asset with prefix %q", prefix)
				}
			}
			if len(fontHrefs) != len(fontFaces) {
				t.Fatalf("found %d hashed woff2 assets, want %d", len(fontHrefs), len(fontFaces))
			}
			builtCSS := mustRead(t, filepath.Join(out, "assets", cssName))
			for _, href := range fontHrefs {
				if !strings.Contains(builtCSS, "url("+href+") format('woff2')") {
					t.Errorf("%s missing @font-face rule for %s", cssName, href)
				}
			}
		})
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func TestSingleClickIcons(t *testing.T) {
	out := t.TempDir()
	snap := &ghdata.Snapshot{
		User: ghdata.User{
			Login:       new("rustatian"),
			PublicRepos: new(70),
			Followers:   new(209),
		},
		Contributions: ghdata.Contributions{
			TotalContributions: 9640,
			Days: []ghdata.Day{
				{Date: "2026-11-28", Count: 5, Level: 3},
				{Date: "2026-11-29", Count: 12, Level: 4},
			},
		},
	}

	err := Build(Options{
		OutDir:    out,
		PublicDir: filepath.Join("..", "..", "public"),
		Snapshot:  snap,
		Now:       time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Build() err = %v", err)
	}

	homeHTML := mustRead(t, filepath.Join(out, "index.html"))
	_, navRest, ok := strings.Cut(homeHTML, `<nav class="desktop-icons"`)
	if !ok {
		t.Fatal("missing desktop-icons nav in index.html")
	}
	desktopIcons, _, ok := strings.Cut(navRest, `</nav>`)
	if !ok {
		t.Fatal("missing closing </nav> for desktop-icons")
	}
	iconCount := strings.Count(desktopIcons, "data-desktop-icon")
	if iconCount == 0 {
		t.Fatal("expected at least one [data-desktop-icon] button")
	}

	assets, err := os.ReadDir(filepath.Join(out, "assets"))
	if err != nil {
		t.Fatalf("read dist/assets: %v", err)
	}
	var appJS string
	for _, entry := range assets {
		if strings.HasPrefix(entry.Name(), "app-") && strings.HasSuffix(entry.Name(), ".js") {
			appJS = mustRead(t, filepath.Join(out, "assets", entry.Name()))
			break
		}
	}
	if appJS == "" {
		t.Fatal("missing hashed app-*.js asset")
	}

	targets := map[string]string{
		"index.html":    homeHTML,
		"desktop-icons": desktopIcons,
		"app.js":        appJS,
	}

	cases := []struct {
		name       string
		target     string
		want       []string
		forbid     []string
		wantCounts map[string]int
	}{
		{
			name:   "desktop icons use single-click tooltips",
			target: "desktop-icons",
			forbid: []string{`title="Double-click to `},
			wantCounts: map[string]int{
				`title="Click to `: iconCount,
			},
		},
		{
			name:   "index updates Games status and drops icon double-click copy",
			target: "index.html",
			want:   []string{`id="games-status">Click a game or press Enter to play<`},
			forbid: []string{"Double-click to open", "Double-click to play", "press Enter or double-click"},
		},
		{
			name:   "app.js removes coarse pointer guard and keeps only titlebar dblclick",
			target: "app.js",
			want:   []string{`dragHandle.addEventListener('dblclick'`},
			forbid: []string{"(pointer: coarse)"},
			wantCounts: map[string]int{
				`addEventListener('dblclick'`: 1,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content := targets[tc.target]
			for _, w := range tc.want {
				if !strings.Contains(content, w) {
					t.Errorf("%s missing %q", tc.target, w)
				}
			}
			for _, f := range tc.forbid {
				if strings.Contains(content, f) {
					t.Errorf("%s unexpectedly contains %q", tc.target, f)
				}
			}
			for sub, wantCount := range tc.wantCounts {
				if got := strings.Count(content, sub); got != wantCount {
					t.Errorf("%s count(%q) = %d, want %d", tc.target, sub, got, wantCount)
				}
			}
		})
	}
}

func TestPrintResumeOmissions(t *testing.T) {
	out := t.TempDir()
	snap := &ghdata.Snapshot{
		User: ghdata.User{
			Login:       new("rustatian"),
			PublicRepos: new(70),
			Followers:   new(209),
		},
		Contributions: ghdata.Contributions{
			TotalContributions: 9640,
			Days: []ghdata.Day{
				{Date: "2026-11-28", Count: 5, Level: 3},
				{Date: "2026-11-29", Count: 12, Level: 4},
			},
		},
	}

	err := Build(Options{
		OutDir:    out,
		PublicDir: filepath.Join("..", "..", "public"),
		Snapshot:  snap,
		Now:       time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Build() err = %v", err)
	}

	homeHTML := mustRead(t, filepath.Join(out, "index.html"))

	cutBlock := func(startMarker, endMarker string) string {
		t.Helper()
		_, rest, ok := strings.Cut(homeHTML, startMarker)
		if !ok {
			t.Fatalf("missing start marker %q in index.html", startMarker)
		}
		block, _, ok := strings.Cut(rest, endMarker)
		if !ok {
			t.Fatalf("missing end marker %q after %q in index.html", endMarker, startMarker)
		}
		return block
	}

	targets := map[string]string{
		"#work":         cutBlock(`<section id="work"`, `</section>`),
		"#experience":   cutBlock(`<section id="experience"`, `</section>`),
		"#win-wordpad":  cutBlock(`id="win-wordpad"`, `</section>`),
		".faang-resume": cutBlock(`<article class="faang-resume"`, `</article>`),
	}

	cases := []struct {
		name   string
		target string
		want   []string
		forbid []string
	}{
		{
			name:   "print resume keeps RoadRunner and Rapira",
			target: ".faang-resume",
			want: []string{
				"RoadRunner",
				"github.com/roadrunner-server/roadrunner",
				"roadrunner.dev",
				"Rapira",
				"github.com/rapira-rs/rapira",
				"rapira.rs",
			},
		},
		{
			name:   "print resume omits dotfiles, rock, and Algos",
			target: ".faang-resume",
			forbid: []string{
				"dotfiles",
				"github.com/rustatian/dotfiles",
				"rock - Go pprof profile parser in Rust",
				"github.com/rustatian/rock",
				"Algos",
				"github.com/rustatian/Algos",
			},
		},
		{
			name:   "screen experience keeps all 10 entries and OSS filter counts",
			target: "#experience",
			want: []string{
				"All (10)",
				"Enterprise (5)",
				"OSS (5)",
				"RoadRunner",
				"Rapira",
				"dotfiles",
				"github.com/rustatian/dotfiles",
				"rock",
				"github.com/rustatian/rock",
				"Algos",
				"github.com/rustatian/Algos",
			},
		},
		{
			name:   "selected work keeps rock",
			target: "#work",
			want:   []string{"rock", "github.com/rustatian/rock"},
		},
		{
			name:   "WordPad keeps rock",
			target: "#win-wordpad",
			want:   []string{"rock", "github.com/rustatian/rock"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content := targets[tc.target]
			for _, w := range tc.want {
				if !strings.Contains(content, w) {
					t.Errorf("%s missing %q", tc.target, w)
				}
			}
			for _, f := range tc.forbid {
				if strings.Contains(content, f) {
					t.Errorf("%s unexpectedly contains %q", tc.target, f)
				}
			}
		})
	}
}

func TestResumeContent(t *testing.T) {
	out := t.TempDir()
	err := Build(Options{
		OutDir:    out,
		PublicDir: filepath.Join("..", "..", "public"),
		Now:       time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Build() err = %v", err)
	}

	homeHTML := mustRead(t, filepath.Join(out, "index.html"))

	cutBlock := func(startMarker, endMarker string) string {
		t.Helper()
		_, rest, ok := strings.Cut(homeHTML, startMarker)
		if !ok {
			t.Fatalf("missing start marker %q in index.html", startMarker)
		}
		block, _, ok := strings.Cut(rest, endMarker)
		if !ok {
			t.Fatalf("missing end marker %q after %q in index.html", endMarker, startMarker)
		}
		return block
	}

	targets := map[string]string{
		"#work":         cutBlock(`<section id="work"`, `</section>`),
		"#experience":   cutBlock(`<section id="experience"`, `</section>`),
		"#win-wordpad":  cutBlock(`id="win-wordpad"`, `</section>`),
		".faang-resume": cutBlock(`<article class="faang-resume"`, `</article>`),
	}

	cases := []struct {
		name       string
		target     string
		want       []string
		forbid     []string
		wantCounts map[string]int
	}{
		{
			name:   "print resume updates roles, dates, tech stacks, and engineering impact",
			target: ".faang-resume",
			want: []string{
				`<span class="fr-role">Senior Rust/Python engineer</span>`,
				`Architected and led a Temporal workflow orchestration engine in Python/Rust`,
				`Engineered Temporal Rust SDK Core integration`,
				`internal Mercury platform`,
				`<span class="fr-date tabular">02/2021 - 03/2025</span>`,
				`Spearheaded a core Go, WebSocket, and RabbitMQ real-time delivery subsystem`,
				`20,000 concurrent WebSocket connections`,
				`1 GB RAM with zero leaks`,
				`<span class="fr-stack">Go, Rust, Kafka, gRPC, AMQP, Temporal, Redis, Docker, pprof</span>`,
				`<span class="fr-stack">Go, PostgreSQL, Redis, pprof, Linux, Speech-to-Text</span>`,
				`<span class="fr-stack">Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, PGO</span>`,
				`Led the legacy PHP-to-Go microservices migration`,
				`real-time PostgreSQL-to-Elasticsearch streaming pipelines`,
				`PostgreSQL schema/query optimizations`,
				`Directed production Go CPU/memory profiling, root-cause debugging, and hot-path optimization with pprof`,
				`Architected and delivered greenfield Go microservices end-to-end on Linux`,
				`Designed and delivered an end-to-end encrypted client/server document exchange system`,
				`Co-created and direct architecture, technical roadmap, and releases`,
				`tiered buffer pools, zero-alloc frame reuse, writev`,
				`built custom profilers in Rust`,
				`Co-created and lead a single-process Rust application server`,
				`in-memory PHP SAPI VFS and custom ELF/Mach-O single-file binary packager`,
				`x86_64/arm64 LLVM PGO`,
				`59.6M ops/s`,
				`multi-VM Google Cloud paired A/B benchmark suite`,
			},
			forbid: []string{
				"Clinical workflow platform",
				"Real-time delivery engine",
				"Platform modernization",
				"02/2021 - Present",
				"orchestration engine in Python,",
				"distroless",
				"Distroless",
				"Symfony",
				"Laravel",
				"owned",
				"Owned",
			},
			wantCounts: map[string]int{
				`<span class="fr-role">Senior Go engineer</span>`: 3,
			},
		},
		{
			name:   "IE experience updates roles, dates, current marker, tech stacks, and impact",
			target: "#experience",
			want: []string{
				"Senior Rust/Python engineer",
				"Architected and led a Temporal orchestration engine in Python/Rust for multi-step clinical workflows",
				"Temporal Rust SDK Core integrations",
				"internal Mercury platform",
				`<span class="ledger-date">02/2021 - 03/2025</span>`,
				"core real-time delivery subsystem",
				"20,000 concurrent WebSocket connections",
				"1 GB RAM with zero leaks",
				`<p class="row-stack">Go, Rust, Kafka, gRPC, AMQP, Temporal, Redis, Docker, pprof</p>`,
				`<p class="row-stack">Go, PostgreSQL, Redis, pprof, Linux, Speech-to-Text</p>`,
				`<p class="row-stack">Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, PGO</p>`,
				"real-time PostgreSQL-to-Elasticsearch streaming ingestion pipelines",
				"relational database optimizations",
				"production Go CPU/memory profiling, debugging, and pprof optimization playbook",
				"built custom profilers in Rust",
				"in-memory PHP SAPI VFS",
				"multi-VM paired A/B Google Cloud benchmark suite",
			},
			forbid: []string{
				"Clinical workflow platform",
				"Real-time delivery engine",
				"Platform modernization",
				"02/2021 - Present",
				`data-current="true">02/2021 - 03/2025`,
				"orchestration engine in Python ",
				"distroless",
				"Distroless",
				"Symfony",
				"Laravel",
				"owned",
				"Owned",
			},
			wantCounts: map[string]int{
				"Senior Go engineer": 3,
			},
		},
		{
			name:   "IE selected work updates Roche, AppSpace, RoadRunner, and Rapira",
			target: "#work",
			want: []string{
				"Temporal Rust SDK Core",
				"internal Mercury platform",
				"20k WS · 3k&#43; payloads/s on 1 GB RAM",
				"20,000 concurrent WebSocket connections",
				"1 GB RAM footprint with zero memory or goroutine leaks",
				`<p class="row-stack">Go, Rust, Kafka, gRPC, AMQP, Temporal, Redis, Docker, pprof</p>`,
				"custom profilers in Rust",
				"in-memory PHP SAPI VFS",
				"multi-VM paired A/B Google Cloud benchmark suite",
				`<p class="row-stack">Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, PGO</p>`,
			},
			forbid: []string{
				"orchestration engine in Python ",
				"distroless",
				"Distroless",
				"Symfony",
				"Laravel",
				"owned",
				"Owned",
			},
		},
		{
			name:   "WordPad projects stays aligned with selected work",
			target: "#win-wordpad",
			want: []string{
				"Temporal Rust SDK Core",
				"internal Mercury platform",
				"20,000 concurrent WebSocket connections",
				"1 GB RAM footprint with zero memory or goroutine leaks",
				`<p class="wp-stack">Stack: Go, Rust, Kafka, gRPC, AMQP, Temporal, Redis, Docker, pprof</p>`,
				"custom profilers in Rust",
				"in-memory PHP SAPI VFS",
				"multi-VM paired A/B Google Cloud benchmark suite",
				`<p class="wp-stack">Stack: Rust, tokio, hyper, tower, Connect/gRPC, PHP ZTS C-FFI, mimalloc, io_uring, PGO</p>`,
			},
			forbid: []string{
				"orchestration engine in Python ",
				"distroless",
				"Distroless",
				"Symfony",
				"Laravel",
				"owned",
				"Owned",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content := targets[tc.target]
			for _, w := range tc.want {
				if !strings.Contains(content, w) {
					t.Errorf("%s missing %q", tc.target, w)
				}
			}
			for _, f := range tc.forbid {
				if strings.Contains(content, f) {
					t.Errorf("%s unexpectedly contains %q", tc.target, f)
				}
			}
			for sub, wantCount := range tc.wantCounts {
				if got := strings.Count(content, sub); got != wantCount {
					t.Errorf("%s count(%q) = %d, want %d", tc.target, sub, got, wantCount)
				}
			}
		})
	}
}

func TestPrintResumePaginationRules(t *testing.T) {
	out := t.TempDir()
	err := Build(Options{
		OutDir:    out,
		PublicDir: filepath.Join("..", "..", "public"),
		Now:       time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Build() err = %v", err)
	}

	assets, err := os.ReadDir(filepath.Join(out, "assets"))
	if err != nil {
		t.Fatalf("read dist/assets: %v", err)
	}
	var cssName string
	for _, entry := range assets {
		if strings.HasPrefix(entry.Name(), "win95-") && strings.HasSuffix(entry.Name(), ".css") {
			cssName = entry.Name()
			break
		}
	}
	if cssName == "" {
		t.Fatal("missing hashed win95-*.css asset")
	}

	builtCSS := mustRead(t, filepath.Join(out, "assets", cssName))
	_, printBlock, ok := strings.Cut(builtCSS, "@media print {")
	if !ok {
		t.Fatal("built CSS missing @media print block")
	}

	cases := []struct {
		name     string
		selector string
		want     string
	}{
		{name: "print headings avoid page breaks after heading", selector: ".fr-heading {", want: "break-after: avoid;"},
		{name: "print entries avoid page breaks inside entry", selector: ".fr-entry {", want: "break-inside: avoid;"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, rest, ok := strings.Cut(printBlock, tc.selector)
			if !ok {
				t.Fatalf("@media print missing selector %q", tc.selector)
			}
			rule, _, ok := strings.Cut(rest, "}")
			if !ok {
				t.Fatalf("unterminated rule for %q in @media print", tc.selector)
			}
			if !strings.Contains(rule, tc.want) {
				t.Errorf("%s rule missing %q:\n%s", tc.selector, tc.want, rule)
			}
		})
	}
}
