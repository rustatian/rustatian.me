package site

import (
	"bytes"
	"encoding/xml"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rustatian/rustatian.me/internal/blog"
	"github.com/rustatian/rustatian.me/internal/httpserver"
	"github.com/rustatian/rustatian.me/internal/profile"
)

var (
	scriptTagRe   = regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script>`)
	srcAttrRe     = regexp.MustCompile(`(?i)(?:^|\s)src\s*=`)
	inlineStyleRe = regexp.MustCompile(`(?i)\sstyle\s*=`)
	headingTagRe  = regexp.MustCompile(`(?i)<h([1-6])(?:\s[^>]*)?>`)
	preloadFontRe = regexp.MustCompile(`<link rel="preload" href="(/assets/openmono-kinky-400-[0-9a-f]+\.woff2)" as="font" type="font/woff2" crossorigin />`)
)

func assertHeadingHierarchy(t *testing.T, name, doc string) {
	t.Helper()
	matches := headingTagRe.FindAllStringSubmatch(doc, -1)
	if len(matches) == 0 {
		t.Fatalf("%s contains no headings", name)
	}
	h1Count := 0
	prev := 0
	for i, m := range matches {
		level := int(m[1][0] - '0')
		if i == 0 && level != 1 {
			t.Errorf("%s first heading is <h%d>, want <h1>", name, level)
		}
		if level == 1 {
			h1Count++
		}
		if prev > 0 && level > prev+1 {
			t.Errorf("%s heading level jumps from <h%d> to <h%d>", name, prev, level)
		}
		prev = level
	}
	if h1Count != 1 {
		t.Errorf("%s has %d <h1> elements, want 1", name, h1Count)
	}
}

func cleanCSSForScan(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	for i := 0; i < len(src); i++ {
		if src[i] == '/' && i+1 < len(src) && src[i+1] == '*' {
			end := strings.Index(src[i+2:], "*/")
			if end == -1 {
				break
			}
			i += end + 3
			continue
		}
		if src[i] == '"' || src[i] == '\'' {
			q := src[i]
			b.WriteByte(q)
			for i++; i < len(src); i++ {
				if src[i] == '\\' && i+1 < len(src) {
					i++
					continue
				}
				if src[i] == q {
					break
				}
			}
			b.WriteByte(q)
			continue
		}
		b.WriteByte(src[i])
	}
	return b.String()
}

func lastGridTemplateColumns(block string) (string, bool) {
	var val string
	found := false
	for decl := range strings.SplitSeq(block, ";") {
		prop, v, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		if strings.TrimSpace(prop) == "grid-template-columns" {
			val = strings.TrimSpace(v)
			found = true
		}
	}
	return val, found
}

func assertFFIDesktopGrid(t *testing.T, cssName, css string) {
	t.Helper()
	cleaned := cleanCSSForScan(css)
	depth := 0
	inMobileMedia := false
	desktopGrid := ""
	mobileGrid := ""
	desktopIdx := -1
	mobileIdx := -1
	for i := 0; i < len(cleaned); {
		openIdx := strings.IndexByte(cleaned[i:], '{')
		closeIdx := strings.IndexByte(cleaned[i:], '}')
		if closeIdx != -1 && (openIdx == -1 || closeIdx < openIdx) {
			if depth > 0 {
				depth--
			}
			if depth == 0 {
				inMobileMedia = false
			}
			i += closeIdx + 1
			continue
		}
		if openIdx == -1 {
			break
		}
		header := strings.TrimSpace(cleaned[i : i+openIdx])
		blockStart := i + openIdx + 1
		if depth == 0 && header == "@media (max-width: 51.25rem)" {
			inMobileMedia = true
		} else if header == ".figure-ffi .pin-row" {
			if end := strings.IndexByte(cleaned[blockStart:], '}'); end != -1 {
				if val, ok := lastGridTemplateColumns(cleaned[blockStart : blockStart+end]); ok {
					if depth == 0 {
						desktopGrid = val
						desktopIdx = i
					} else if inMobileMedia && depth == 1 {
						mobileGrid = val
						mobileIdx = i
					}
				}
			}
		}
		depth++
		i = blockStart
	}
	if desktopGrid != "10.5rem minmax(0, 1fr) 5.5rem" {
		t.Errorf("%s effective desktop .figure-ffi .pin-row grid-template-columns = %q, want %q", cssName, desktopGrid, "10.5rem minmax(0, 1fr) 5.5rem")
	}
	if mobileGrid != "7rem minmax(0, 1fr)" {
		t.Errorf("%s effective mobile .figure-ffi .pin-row grid-template-columns = %q, want %q", cssName, mobileGrid, "7rem minmax(0, 1fr)")
	}
	if desktopIdx != -1 && mobileIdx != -1 && desktopIdx >= mobileIdx {
		t.Errorf("%s desktop .figure-ffi .pin-row rule (offset %d) must precede mobile override (offset %d)", cssName, desktopIdx, mobileIdx)
	}
}

func assertHoverUnderlineTransitions(t *testing.T, cssName, css string) {
	t.Helper()
	cleaned := cleanCSSForScan(css)
	rules := make(map[string]map[string]string)
	depth := 0
	for i := 0; i < len(cleaned); {
		openIdx := strings.IndexByte(cleaned[i:], '{')
		closeIdx := strings.IndexByte(cleaned[i:], '}')
		if closeIdx != -1 && (openIdx == -1 || closeIdx < openIdx) {
			if depth > 0 {
				depth--
			}
			i += closeIdx + 1
			continue
		}
		if openIdx == -1 {
			break
		}
		header := strings.TrimSpace(cleaned[i : i+openIdx])
		blockStart := i + openIdx + 1
		if depth == 0 && !strings.HasPrefix(header, "@") {
			end := strings.IndexByte(cleaned[blockStart:], '}')
			nestedOpen := strings.IndexByte(cleaned[blockStart:], '{')
			if end != -1 && (nestedOpen == -1 || end < nestedOpen) {
				block := cleaned[blockStart : blockStart+end]
				for rawSel := range strings.SplitSeq(header, ",") {
					sel := strings.TrimSpace(rawSel)
					if sel == "" {
						continue
					}
					decls, ok := rules[sel]
					if !ok {
						decls = make(map[string]string)
						rules[sel] = decls
					}
					for decl := range strings.SplitSeq(block, ";") {
						prop, val, ok := strings.Cut(decl, ":")
						if !ok {
							continue
						}
						decls[strings.TrimSpace(prop)] = strings.TrimSpace(val)
					}
				}
			}
		}
		depth++
		i = blockStart
	}

	baseA := rules["a"]
	if baseA["text-decoration"] != "underline" && baseA["text-decoration-line"] != "underline" {
		t.Errorf("%s base a must set text-decoration or text-decoration-line to underline (got %q / %q)", cssName, baseA["text-decoration"], baseA["text-decoration-line"])
	}
	if baseA["text-decoration-thickness"] != "1px" {
		t.Errorf("%s base a text-decoration-thickness = %q, want %q", cssName, baseA["text-decoration-thickness"], "1px")
	}
	if !strings.Contains(baseA["transition"], "text-decoration-color") {
		t.Errorf("%s base a transition = %q, want it to include text-decoration-color", cssName, baseA["transition"])
	}

	tests := []struct {
		name           string
		restSelector   string
		hoverSelector  string
		wantHoverColor string
	}{
		{
			name:           "post-title link",
			restSelector:   ".post-title a",
			hoverSelector:  ".post-title a:hover",
			wantHoverColor: "var(--accent-line)",
		},
		{
			name:           "back link",
			restSelector:   ".back-link",
			hoverSelector:  ".back-link:hover",
			wantHoverColor: "var(--accent-hover)",
		},
		{
			name:           "footer link",
			restSelector:   ".footer-links a",
			hoverSelector:  ".footer-links a:hover",
			wantHoverColor: "var(--accent-hover)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rest := rules[tc.restSelector]
			if rest == nil {
				t.Fatalf("%s missing rule %q", cssName, tc.restSelector)
			}
			if val, hasShorthand := rest["text-decoration"]; hasShorthand {
				t.Errorf("%s %s must not use text-decoration shorthand (got %q)", cssName, tc.restSelector, val)
			}
			if rest["text-decoration-line"] == "none" {
				t.Errorf("%s %s must not set text-decoration-line: none", cssName, tc.restSelector)
			}
			if rest["text-decoration-color"] != "transparent" {
				t.Errorf("%s %s text-decoration-color = %q, want %q", cssName, tc.restSelector, rest["text-decoration-color"], "transparent")
			}

			hover := rules[tc.hoverSelector]
			if hover == nil {
				t.Fatalf("%s missing rule %q", cssName, tc.hoverSelector)
			}
			if val, hasShorthand := hover["text-decoration"]; hasShorthand {
				t.Errorf("%s %s must not use text-decoration shorthand (got %q)", cssName, tc.hoverSelector, val)
			}
			if hover["text-decoration-color"] != tc.wantHoverColor {
				t.Errorf("%s %s text-decoration-color = %q, want %q", cssName, tc.hoverSelector, hover["text-decoration-color"], tc.wantHoverColor)
			}
		})
	}
}

func assertPageShellClasses(t *testing.T, name, doc, wantMainShell string) {
	t.Helper()

	if !strings.Contains(doc, `<div class="shell shell-wide header-inner">`) {
		t.Errorf("%s header-inner must use shell-wide", name)
	}
	if !strings.Contains(doc, `<div class="shell shell-wide footer-inner">`) {
		t.Errorf("%s footer-inner must use shell-wide", name)
	}
	wantMain := `<main id="content" class="site-main shell ` + wantMainShell + `" tabindex="-1">`
	if !strings.Contains(doc, wantMain) {
		t.Errorf("%s missing %q", name, wantMain)
	}
	for _, banned := range []string{"shell-narrow header-inner", "shell-narrow footer-inner"} {
		if strings.Contains(doc, banned) {
			t.Errorf("%s must not contain %q", name, banned)
		}
	}
}

func assertPageHygiene(t *testing.T, name, doc, wantPreload string) {
	t.Helper()

	metaTag := `<meta name="color-scheme" content="light dark" />`
	metaIdx := strings.Index(doc, metaTag)
	if metaIdx == -1 {
		t.Errorf("%s missing %s", name, metaTag)
	}
	scriptIdx := strings.Index(doc, "<script>")
	if scriptIdx == -1 {
		t.Errorf("%s missing inline theme script", name)
	}
	if metaIdx != -1 && scriptIdx != -1 && metaIdx > scriptIdx {
		t.Errorf("%s must place color-scheme meta tag before inline theme script", name)
	}

	inlineCount := 0
	for _, m := range scriptTagRe.FindAllStringSubmatch(doc, -1) {
		if srcAttrRe.MatchString(m[1]) {
			continue
		}
		inlineCount++
		if m[2] != httpserver.InlineThemeScript {
			t.Errorf("%s inline script #%d does not match httpserver.InlineThemeScript", name, inlineCount)
		}
	}
	if inlineCount != 1 {
		t.Errorf("%s inline script count = %d, want 1", name, inlineCount)
	}
	if inlineStyleRe.MatchString(doc) {
		t.Errorf("%s contains an inline style attribute forbidden by CSP", name)
	}
	if strings.Contains(doc, "fonts.googleapis.com") || strings.Contains(doc, "fonts.gstatic.com") {
		t.Errorf("%s contains external Google Fonts reference", name)
	}

	m := preloadFontRe.FindStringSubmatch(doc)
	if len(m) < 2 {
		t.Errorf("%s missing OpenMono Kinky 400 preload link", name)
	} else if wantPreload != "" && m[1] != wantPreload {
		t.Errorf("%s preload href = %q, want %q", name, m[1], wantPreload)
	}

	for _, banned := range []string{"w95-window", "taskbar", "win-minesweeper", "Rustatian 95"} {
		if strings.Contains(doc, banned) {
			t.Errorf("%s contains leftover Win95 marker %q", name, banned)
		}
	}
}

func TestBuild(t *testing.T) {
	out := t.TempDir()
	err := Build(Options{
		OutDir:    out,
		PublicDir: filepath.Join("..", "..", "public"),
		Now:       time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("Build() err = %v", err)
	}

	if _, err := os.Stat(filepath.Join(out, "blog", "index.html")); !os.IsNotExist(err) {
		t.Errorf("dist/blog/index.html must not exist (handled by 301 redirect), stat err = %v", err)
	}

	pdfBytes, err := os.ReadFile(filepath.Join(out, "resume.pdf"))
	if err != nil {
		t.Fatalf("read dist/resume.pdf: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(pdfBytes), []byte("%%EOF")) {
		t.Errorf("dist/resume.pdf has invalid PDF framing")
	}

	for _, staticFile := range []string{"robots.txt", "og_default.png"} {
		if _, err := os.Stat(filepath.Join(out, staticFile)); err != nil {
			t.Errorf("dist/%s missing: %v", staticFile, err)
		}
	}

	assets, err := os.ReadDir(filepath.Join(out, "assets"))
	if err != nil {
		t.Fatalf("read dist/assets: %v", err)
	}
	var cssName, preloadHref string
	fontHrefs := make([]string, 0, len(fontFaces))
	for _, entry := range assets {
		name := entry.Name()
		for _, bannedPrefix := range []string{"win95-", "minesweeper-", "solitaire-", "skifree-", "ibm-plex-"} {
			if strings.HasPrefix(name, bannedPrefix) {
				t.Errorf("dist/assets contains removed asset %q", name)
			}
		}
		switch {
		case strings.HasPrefix(name, "site-") && strings.HasSuffix(name, ".css"):
			cssName = name
		case strings.HasPrefix(name, "openmono-kinky-400-") && strings.HasSuffix(name, ".woff2"):
			preloadHref = "/assets/" + name
			fontHrefs = append(fontHrefs, "/assets/"+name)
		case strings.HasSuffix(name, ".woff2"):
			fontHrefs = append(fontHrefs, "/assets/"+name)
		}
	}
	for _, wantPrefix := range []string{"site-", "app-", "favicon-"} {
		found := false
		for _, entry := range assets {
			if strings.HasPrefix(entry.Name(), wantPrefix) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("dist/assets missing hashed asset with prefix %q", wantPrefix)
		}
	}
	if len(fontHrefs) != 5 {
		t.Errorf("found %d woff2 font files in dist/assets, want 5", len(fontHrefs))
	}
	if cssName == "" {
		t.Fatal("dist/assets missing site-*.css")
	}

	homeHTML := mustRead(t, filepath.Join(out, "index.html"))
	aboutHTML := mustRead(t, filepath.Join(out, "about", "index.html"))
	postHTML := mustRead(t, filepath.Join(out, "blog", "make-it-faster-the-correct-way", "index.html"))
	notFoundHTML := mustRead(t, filepath.Join(out, "404", "index.html"))

	for _, tc := range []struct {
		name          string
		doc           string
		wantMainShell string
	}{
		{name: "index.html", doc: homeHTML, wantMainShell: "shell-narrow"},
		{name: "about/index.html", doc: aboutHTML, wantMainShell: "shell-wide"},
		{name: "blog/make-it-faster-the-correct-way/index.html", doc: postHTML, wantMainShell: "shell-narrow"},
		{name: "404/index.html", doc: notFoundHTML, wantMainShell: "shell-narrow"},
	} {
		assertPageHygiene(t, tc.name, tc.doc, preloadHref)
		assertPageShellClasses(t, tc.name, tc.doc, tc.wantMainShell)
	}

	// Home page (/) lists all 4 posts newest-first
	for _, want := range []string{
		`<link rel="canonical" href="https://rustatian.me/" />`,
		`<a href="/" class="nav-link" aria-current="page">Writing</a>`,
		`class="nav-controls"`,
		`class="theme-sun"`,
		`class="theme-moon"`,
		`data-action="toggle-sound"`,
		`<h1 id="writing-heading" class="section-heading">Writing</h1>`,
		`href="/blog/make-it-faster-the-correct-way/"`,
		`&#39;make it faster&#39; the correct way`,
		`href="/blog/php-ffi-rust-cpp-go/"`,
		`href="/blog/bitwise-and-of-numbers-range/"`,
		`href="/blog/go-ldflags-w-and-s/"`,
		`class="post-tags"`,
		`tag-rust`,
		`tag-go`,
		`tag-php`,
		`tag-cpp`,
		`tag-perf`,
		`tag-sys`,
		`tag-algo`,
	} {
		if !strings.Contains(homeHTML, want) {
			t.Errorf("index.html missing %q", want)
		}
	}
	orderSlugs := []string{
		`/blog/make-it-faster-the-correct-way/`,
		`/blog/php-ffi-rust-cpp-go/`,
		`/blog/bitwise-and-of-numbers-range/`,
		`/blog/go-ldflags-w-and-s/`,
	}
	prev := -1
	for _, slug := range orderSlugs {
		idx := strings.Index(homeHTML, slug)
		if idx == -1 || idx <= prev {
			t.Errorf("index.html post order broken at %q (idx=%d, prev=%d)", slug, idx, prev)
		}
		prev = idx
	}
	themeIdx := strings.Index(homeHTML, `data-action="toggle-theme"`)
	soundIdx := strings.Index(homeHTML, `data-action="toggle-sound"`)
	if themeIdx == -1 || soundIdx == -1 || themeIdx >= soundIdx {
		t.Errorf("index.html must place toggle-theme before toggle-sound (theme=%d, sound=%d)", themeIdx, soundIdx)
	}
	for _, banned := range []string{
		`noindex`,
		`class="intro"`,
		escapeTemplateText(profile.Profile.Bio),
	} {
		if strings.Contains(homeHTML, banned) {
			t.Errorf("index.html must not contain %q", banned)
		}
	}

	// About page (/about/)
	for _, want := range []string{
		`<link rel="canonical" href="https://rustatian.me/about/" />`,
		`<a href="/about/" class="nav-link" aria-current="page">About</a>`,
		escapeTemplateText(profile.Profile.Name),
		escapeTemplateText(profile.Profile.Bio),
		`Production experience`,
		`Open source`,
		`Certifications`,
		`entry-telemetry`,
		`live-dot`,
		`<a href="/resume.pdf" download="valery-piashchynski-resume.pdf" class="primary-action">Download resume (PDF) ↓</a>`,
		`data-action="copy-email"`,
		profile.Email,
	} {
		if !strings.Contains(aboutHTML, want) {
			t.Errorf("about/index.html missing %q", want)
		}
	}
	for _, banned := range []string{
		`Selected work`,
		`rock continuous profiling library`,
	} {
		if strings.Contains(aboutHTML, banned) {
			t.Errorf("about/index.html must not contain %q", banned)
		}
	}
	if !strings.Contains(aboutHTML, `<p id="about-heading" class="band-label">About</p>`) {
		t.Errorf("about/index.html missing <p id=\"about-heading\" class=\"band-label\">About</p>")
	}
	assertHeadingHierarchy(t, "about/index.html", aboutHTML)
	prodIdx := strings.Index(aboutHTML, `Production experience`)
	ossIdx := strings.Index(aboutHTML, `Open source`)
	if prodIdx == -1 || ossIdx == -1 || prodIdx >= ossIdx {
		t.Errorf("about/index.html must place Production experience before Open source (prod=%d, oss=%d)", prodIdx, ossIdx)
	}
	for _, entry := range profile.Timeline {
		if !strings.Contains(aboutHTML, escapeTemplateText(entry.Org)) || !strings.Contains(aboutHTML, escapeTemplateText(entry.Role)) {
			t.Errorf("about/index.html missing timeline entry %q (%q)", entry.Org, entry.Role)
		}
	}
	for _, c := range profile.Certifications {
		if !strings.Contains(aboutHTML, escapeTemplateText(c.Title)) || !strings.Contains(aboutHTML, escapeTemplateText(c.CredentialID)) {
			t.Errorf("about/index.html missing certification %q (%q)", c.Title, c.CredentialID)
		}
	}
	for _, sg := range profile.SkillGroups {
		if !strings.Contains(aboutHTML, escapeTemplateText(sg.Key)) || !strings.Contains(aboutHTML, escapeTemplateText(sg.Value)) {
			t.Errorf("about/index.html missing skill group %q", sg.Key)
		}
	}
	for _, s := range profile.Socials {
		if !strings.Contains(aboutHTML, s.Href) {
			t.Errorf("about/index.html missing social URL %q", s.Href)
		}
	}

	// All 4 blog post pages pass CSP/hygiene checks
	for _, slug := range []string{"php-ffi-rust-cpp-go", "bitwise-and-of-numbers-range", "go-ldflags-w-and-s"} {
		doc := mustRead(t, filepath.Join(out, "blog", slug, "index.html"))
		assertPageHygiene(t, "blog/"+slug+"/index.html", doc, preloadHref)
	}

	// Blog post page (/blog/make-it-faster-the-correct-way/)
	for _, want := range []string{
		`<link rel="canonical" href="https://rapira.rs/blog/make-it-faster-the-correct-way/" />`,
		`Originally published on`,
		`rapira.rs`,
		`<a href="/" class="back-link">← Writing</a>`,
		`class="code-block"`,
		`class="table-wrap"`,
		`class="callout callout-info"`,
		`class="callout callout-warning"`,
		`class="post-tags"`,
		`tag-rust`,
		`tag-perf`,
		`tag-sys`,
	} {
		if !strings.Contains(postHTML, want) {
			t.Errorf("blog post HTML missing %q", want)
		}
	}

	// 404 page (/404/)
	if !strings.Contains(notFoundHTML, `<meta name="robots" content="noindex, nofollow" />`) {
		t.Error("404/index.html missing noindex meta tag")
	}
	if strings.Contains(notFoundHTML, `rel="canonical"`) {
		t.Error("404/index.html must not contain a canonical link")
	}

	// CSS tokens and accessibility rules
	builtCSS := mustRead(t, filepath.Join(out, "assets", cssName))
	for _, href := range fontHrefs {
		if !strings.Contains(builtCSS, "url("+href+") format('woff2')") {
			t.Errorf("%s missing @font-face rule for %s", cssName, href)
		}
	}
	for _, want := range []string{
		"OpenMono Kinky",
		"OpenMono Cond",
		"#e8e7e3",
		"#11100e",
		"#a8421a",
		"#e87344",
		"#8c500c",
		"#f97583",
		"feComponentTransfer",
		"::view-transition-new(root)",
		".theme-moon",
		".figure-pipeline",
		".figure-pinning",
		".mini-flame",
		".chart-down",
		".chart-up",
		".sound-toggle",
		"scrollbar-width: none",
		".prose table code",
		"@media (prefers-reduced-motion: reduce)",
		"@media (forced-colors: active)",
		"@media print",
	} {
		if !strings.Contains(builtCSS, want) {
			t.Errorf("%s missing %q", cssName, want)
		}
	}
	if strings.Contains(builtCSS, "transition: all") || strings.Contains(builtCSS, "transition:all") {
		t.Errorf("%s must not use transition: all", cssName)
	}
	if strings.Contains(strings.ToLower(builtCSS), "ibm plex") {
		t.Errorf("%s must not reference IBM Plex", cssName)
	}
	assertFFIDesktopGrid(t, cssName, builtCSS)
	assertHoverUnderlineTransitions(t, cssName, builtCSS)

	// RSS feed
	feedXML := mustRead(t, filepath.Join(out, "feed.xml"))
	var parsedFeed struct {
		Channel struct {
			Links []struct {
				XMLName xml.Name
				Value   string `xml:",chardata"`
			} `xml:"link"`
			Items []struct {
				Link       string   `xml:"link"`
				GUID       string   `xml:"guid"`
				Categories []string `xml:"category"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if err := xml.Unmarshal([]byte(feedXML), &parsedFeed); err != nil {
		t.Fatalf("xml.Unmarshal(feed.xml): %v", err)
	}
	var channelLink string
	for _, l := range parsedFeed.Channel.Links {
		if l.XMLName.Space == "" {
			channelLink = l.Value
			break
		}
	}
	if channelLink != "https://rustatian.me/" {
		t.Errorf("feed channel.link = %q, want https://rustatian.me/", channelLink)
	}
	const wantItemURL = "https://rustatian.me/blog/make-it-faster-the-correct-way/"
	if len(parsedFeed.Channel.Items) == 0 || parsedFeed.Channel.Items[0].Link != wantItemURL || parsedFeed.Channel.Items[0].GUID != wantItemURL {
		t.Errorf("unexpected feed items: %+v", parsedFeed.Channel.Items)
	}
	if len(parsedFeed.Channel.Items) != 4 {
		t.Fatalf("len(feed items) = %d, want 4", len(parsedFeed.Channel.Items))
	}
	wantFeedCategories := [][]string{
		{"Rust", "Performance", "Linux"},
		{"PHP", "Rust", "C++", "Go"},
		{"Rust", "Algorithms"},
		{"Go", "ELF", "Compiler"},
	}
	for i, wantCats := range wantFeedCategories {
		if !slices.Equal(parsedFeed.Channel.Items[i].Categories, wantCats) {
			t.Errorf("feed item[%d].Categories = %v, want %v", i, parsedFeed.Channel.Items[i].Categories, wantCats)
		}
	}

	// Sitemap
	sitemap := mustRead(t, filepath.Join(out, "sitemap.xml"))
	for _, want := range []string{
		`<loc>https://rustatian.me/</loc>`,
		`<loc>https://rustatian.me/about/</loc>`,
		`<loc>https://rustatian.me/blog/make-it-faster-the-correct-way/</loc>`,
		`<loc>https://rustatian.me/blog/php-ffi-rust-cpp-go/</loc>`,
		`<loc>https://rustatian.me/blog/bitwise-and-of-numbers-range/</loc>`,
		`<loc>https://rustatian.me/blog/go-ldflags-w-and-s/</loc>`,
	} {
		if !strings.Contains(sitemap, want) {
			t.Errorf("sitemap.xml missing %q\n%s", want, sitemap)
		}
	}
	for _, banned := range []string{
		`<loc>https://rustatian.me/blog/</loc>`,
		`/404/`,
	} {
		if strings.Contains(sitemap, banned) {
			t.Errorf("sitemap.xml must not contain %q\n%s", banned, sitemap)
		}
	}
}

func TestBuildRSS(t *testing.T) {
	now := time.Date(2026, 12, 23, 15, 4, 5, 0, time.UTC)

	t.Run("empty posts uses build time as lastBuildDate", func(t *testing.T) {
		raw, err := buildRSS(nil, now)
		if err != nil {
			t.Fatalf("buildRSS(nil) err = %v", err)
		}
		var parsed struct {
			Channel struct {
				Links []struct {
					XMLName xml.Name
					Value   string `xml:",chardata"`
				} `xml:"link"`
				LastBuildDate string     `xml:"lastBuildDate"`
				Items         []struct{} `xml:"item"`
			} `xml:"channel"`
		}
		if err := xml.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("xml.Unmarshal err = %v", err)
		}
		var channelLink string
		for _, l := range parsed.Channel.Links {
			if l.XMLName.Space == "" {
				channelLink = l.Value
				break
			}
		}
		if channelLink != "https://rustatian.me/" {
			t.Errorf("channel.link = %q, want https://rustatian.me/", channelLink)
		}
		if parsed.Channel.LastBuildDate != "Wed, 23 Dec 2026 15:04:05 +0000" {
			t.Errorf("lastBuildDate = %q", parsed.Channel.LastBuildDate)
		}
		if len(parsed.Channel.Items) != 0 {
			t.Errorf("len(items) = %d, want 0", len(parsed.Channel.Items))
		}
	})

	t.Run("escapes XML special characters across multiple items", func(t *testing.T) {
		posts := []blog.Post{
			{
				Slug:        "newer",
				Title:       `A & B < C > "D" 'E'`,
				PageURL:     "https://rustatian.me/blog/newer/",
				RFC2822Date: "Tue, 15 Dec 2026 00:00:00 +0000",
				Summary:     `Summary with & < > " '`,
				Tags: []blog.Tag{
					{Label: "Rust", Class: "tag-rust"},
					{Label: "Performance", Class: "tag-perf"},
				},
			},
			{
				Slug:        "older",
				Title:       "Older",
				PageURL:     "https://rustatian.me/blog/older/",
				RFC2822Date: "Tue, 01 Dec 2026 00:00:00 +0000",
				Summary:     "Older summary",
			},
		}
		raw, err := buildRSS(posts, now)
		if err != nil {
			t.Fatalf("buildRSS err = %v", err)
		}
		if bytes.Contains(raw, []byte("<category></category>")) {
			t.Errorf("RSS must not emit empty <category> element:\n%s", raw)
		}
		var parsed struct {
			Channel struct {
				LastBuildDate string `xml:"lastBuildDate"`
				Items         []struct {
					Title       string   `xml:"title"`
					Link        string   `xml:"link"`
					Description string   `xml:"description"`
					Categories  []string `xml:"category"`
				} `xml:"item"`
			} `xml:"channel"`
		}
		if err := xml.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("xml.Unmarshal err = %v\n%s", err, raw)
		}
		if parsed.Channel.LastBuildDate != posts[0].RFC2822Date {
			t.Errorf("lastBuildDate = %q, want %q", parsed.Channel.LastBuildDate, posts[0].RFC2822Date)
		}
		if len(parsed.Channel.Items) != 2 {
			t.Fatalf("len(items) = %d, want 2", len(parsed.Channel.Items))
		}
		if parsed.Channel.Items[0].Title != posts[0].Title {
			t.Errorf("item[0].Title = %q, want %q", parsed.Channel.Items[0].Title, posts[0].Title)
		}
		if parsed.Channel.Items[0].Description != posts[0].Summary {
			t.Errorf("item[0].Description = %q, want %q", parsed.Channel.Items[0].Description, posts[0].Summary)
		}
		wantCats := []string{"Rust", "Performance"}
		if !slices.Equal(parsed.Channel.Items[0].Categories, wantCats) {
			t.Errorf("item[0].Categories = %v, want %v", parsed.Channel.Items[0].Categories, wantCats)
		}
		if len(parsed.Channel.Items[1].Categories) != 0 {
			t.Errorf("item[1].Categories = %v, want empty", parsed.Channel.Items[1].Categories)
		}
	})
}

func TestBuildWithMultiplePosts(t *testing.T) {
	out := t.TempDir()
	posts := []blog.Post{
		{
			Slug:           "newer-post",
			Title:          "Newer Post",
			Date:           "2026-12-20",
			RFC2822Date:    "Sun, 20 Dec 2026 00:00:00 +0000",
			Summary:        "Newer summary",
			Author:         profile.Profile.Name,
			PageURL:        "https://rustatian.me/blog/newer-post/",
			CanonicalURL:   "https://rustatian.me/blog/newer-post/",
			ReadingMinutes: 4,
			HTML:           template.HTML("<p>Newer</p>"),
		},
		{
			Slug:           "older-post",
			Title:          "Older Post",
			Date:           "2026-12-01",
			RFC2822Date:    "Tue, 01 Dec 2026 00:00:00 +0000",
			Summary:        "Older summary",
			Author:         profile.Profile.Name,
			PageURL:        "https://rustatian.me/blog/older-post/",
			CanonicalURL:   "https://rustatian.me/blog/older-post/",
			ReadingMinutes: 2,
			HTML:           template.HTML("<p>Older</p>"),
		},
	}
	err := buildWithPosts(Options{
		OutDir:    out,
		PublicDir: filepath.Join("..", "..", "public"),
		Now:       time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC),
	}, posts)
	if err != nil {
		t.Fatalf("buildWithPosts err = %v", err)
	}
	homeHTML := mustRead(t, filepath.Join(out, "index.html"))
	newerIdx := strings.Index(homeHTML, "/blog/newer-post/")
	olderIdx := strings.Index(homeHTML, "/blog/older-post/")
	if newerIdx == -1 || olderIdx == -1 || newerIdx >= olderIdx {
		t.Errorf("posts not ordered newest-first (newer=%d, older=%d)", newerIdx, olderIdx)
	}
}

func escapeTemplateText(s string) string {
	return strings.ReplaceAll(template.HTMLEscapeString(s), "+", "&#43;")
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}
