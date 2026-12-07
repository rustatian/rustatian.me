package site

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rustatian/rustatian.me/internal/ghdata"
)

func TestInlineThemeScriptMatchesCloudFrontCSP(t *testing.T) {
	templateBytes, err := os.ReadFile(filepath.Join("..", "..", "infra", "template.yaml"))
	if err != nil {
		t.Fatalf("read infra/template.yaml: %v", err)
	}
	sum := sha256.Sum256([]byte(InlineThemeScript))
	wantHash := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	if !strings.Contains(string(templateBytes), wantHash) {
		t.Fatalf("infra/template.yaml CSP does not contain %s", wantHash)
	}
}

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
