package blog

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestParsePost(t *testing.T) {
	validMarkdown := `---
slug: make-it-faster-the-correct-way
title: 'make it faster' the correct way
date: 2026-12-08
summary: How we find and fix real performance bottlenecks in Rapira.
---

Hello world. This article has several words to test reading time estimation.
`

	crossPostMarkdown := `---
slug: cross-post
title: Cross Post
date: 2026-12-01
summary: Summary text.
author: Custom Author
canonical_url: https://rapira.rs/blog/cross-post/
original_url: https://rapira.rs/blog/cross-post/
original_site: rapira.rs
---

Body content here.
`

	tests := []struct {
		name          string
		filename      string
		raw           string
		wantErr       string
		wantTitle     string
		wantAuthor    string
		wantPageURL   string
		wantCanonical string
		wantOrigURL   string
		wantOrigSite  string
		wantDate      string
		wantRFC2822   string
		wantMinRead   int
	}{
		{
			name:          "valid post preserves leading single quote and sets defaults",
			filename:      "make-it-faster-the-correct-way.md",
			raw:           validMarkdown,
			wantTitle:     "'make it faster' the correct way",
			wantAuthor:    "Valery Piashchynski",
			wantPageURL:   "https://rustatian.me/blog/make-it-faster-the-correct-way/",
			wantCanonical: "https://rustatian.me/blog/make-it-faster-the-correct-way/",
			wantDate:      "2026-12-08",
			wantRFC2822:   "Tue, 08 Dec 2026 00:00:00 +0000",
			wantMinRead:   1,
		},
		{
			name:          "valid cross-post preserves custom author, canonical, and origin",
			filename:      "cross-post.md",
			raw:           crossPostMarkdown,
			wantTitle:     "Cross Post",
			wantAuthor:    "Custom Author",
			wantPageURL:   "https://rustatian.me/blog/cross-post/",
			wantCanonical: "https://rapira.rs/blog/cross-post/",
			wantOrigURL:   "https://rapira.rs/blog/cross-post/",
			wantOrigSite:  "rapira.rs",
			wantDate:      "2026-12-01",
			wantRFC2822:   "Tue, 01 Dec 2026 00:00:00 +0000",
			wantMinRead:   1,
		},
		{
			name:     "valid CRLF line endings normalized",
			filename: "crlf-post.md",
			raw:      "---\r\nslug: crlf-post\r\ntitle: CRLF Title\r\ndate: 2026-12-02\r\nsummary: CRLF summary.\r\n---\r\n\r\nHello.\r\n",
			wantTitle:     "CRLF Title",
			wantAuthor:    "Valery Piashchynski",
			wantPageURL:   "https://rustatian.me/blog/crlf-post/",
			wantCanonical: "https://rustatian.me/blog/crlf-post/",
			wantDate:      "2026-12-02",
			wantRFC2822:   "Wed, 02 Dec 2026 00:00:00 +0000",
			wantMinRead:   1,
		},
		{
			name:     "missing opening frontmatter delimiter",
			filename: "no-fm.md",
			raw:      "title: Nope\n\nBody.\n",
			wantErr:  "frontmatter",
		},
		{
			name:     "missing closing frontmatter delimiter",
			filename: "unclosed.md",
			raw:      "---\nslug: unclosed\ntitle: Unclosed\n",
			wantErr:  "frontmatter",
		},
		{
			name:     "unknown frontmatter key rejected",
			filename: "bad-key.md",
			raw:      "---\nslug: bad-key\ntitle: T\ndate: 2026-12-01\nsummary: S\ntags: go\n---\n\nBody.\n",
			wantErr:  "unknown frontmatter key",
		},
		{
			name:     "empty title rejected",
			filename: "no-title.md",
			raw:      "---\nslug: no-title\ntitle:   \ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "title",
		},
		{
			name:     "empty summary rejected",
			filename: "no-summary.md",
			raw:      "---\nslug: no-summary\ntitle: Title\ndate: 2026-12-01\nsummary: \n---\n\nBody.\n",
			wantErr:  "summary",
		},
		{
			name:     "invalid date rejected",
			filename: "bad-date.md",
			raw:      "---\nslug: bad-date\ntitle: Title\ndate: 2026-13-40\nsummary: S\n---\n\nBody.\n",
			wantErr:  "date",
		},
		{
			name:     "invalid slug with path traversal rejected",
			filename: "bad.md",
			raw:      "---\nslug: ../escape\ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "slug",
		},
		{
			name:     "invalid slug with uppercase rejected",
			filename: "UpperCase.md",
			raw:      "---\nslug: UpperCase\ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "slug",
		},
		{
			name:     "invalid slug with slash rejected",
			filename: "a-b.md",
			raw:      "---\nslug: a/b\ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "slug",
		},
		{
			name:     "slug mismatch with filename rejected",
			filename: "other-name.md",
			raw:      "---\nslug: right-name\ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "does not match filename",
		},
		{
			name:     "javascript canonical URL rejected",
			filename: "js-url.md",
			raw:      "---\nslug: js-url\ntitle: Title\ndate: 2026-12-01\nsummary: S\ncanonical_url: javascript:alert(1)\n---\n\nBody.\n",
			wantErr:  "canonical_url",
		},
		{
			name:     "http canonical URL rejected",
			filename: "http-url.md",
			raw:      "---\nslug: http-url\ntitle: Title\ndate: 2026-12-01\nsummary: S\ncanonical_url: http://example.com/post\n---\n\nBody.\n",
			wantErr:  "canonical_url",
		},
		{
			name:     "original_url without original_site rejected",
			filename: "no-origin-site.md",
			raw:      "---\nslug: no-origin-site\ntitle: Title\ndate: 2026-12-01\nsummary: S\noriginal_url: https://rapira.rs/blog/x/\n---\n\nBody.\n",
			wantErr:  "original_site",
		},
		{
			name:     "empty body rejected",
			filename: "empty-body.md",
			raw:      "---\nslug: empty-body\ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\n   \n",
			wantErr:  "body",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			post, err := parsePost(tc.filename, []byte(tc.raw))
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("parsePost() error = nil, want substring %q", tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("parsePost() error = %q, want substring %q", err.Error(), tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePost() unexpected error: %v", err)
			}
			if post.Title != tc.wantTitle {
				t.Errorf("Title = %q, want %q", post.Title, tc.wantTitle)
			}
			if post.Author != tc.wantAuthor {
				t.Errorf("Author = %q, want %q", post.Author, tc.wantAuthor)
			}
			if post.PageURL != tc.wantPageURL {
				t.Errorf("PageURL = %q, want %q", post.PageURL, tc.wantPageURL)
			}
			if post.CanonicalURL != tc.wantCanonical {
				t.Errorf("CanonicalURL = %q, want %q", post.CanonicalURL, tc.wantCanonical)
			}
			if post.OriginalURL != tc.wantOrigURL {
				t.Errorf("OriginalURL = %q, want %q", post.OriginalURL, tc.wantOrigURL)
			}
			if post.OriginalSite != tc.wantOrigSite {
				t.Errorf("OriginalSite = %q, want %q", post.OriginalSite, tc.wantOrigSite)
			}
			if post.Date != tc.wantDate {
				t.Errorf("Date = %q, want %q", post.Date, tc.wantDate)
			}
			if post.RFC2822Date != tc.wantRFC2822 {
				t.Errorf("RFC2822Date = %q, want %q", post.RFC2822Date, tc.wantRFC2822)
			}
			if post.ReadingMinutes < tc.wantMinRead {
				t.Errorf("ReadingMinutes = %d, want >= %d", post.ReadingMinutes, tc.wantMinRead)
			}
		})
	}
}

func TestRenderMarkdown(t *testing.T) {
	tests := []struct {
		name   string
		md     string
		want   []string
		forbid []string
	}{
		{
			name: "GFM table emits wrapper and CSS alignment classes without style attribute",
			md: "| Left | Center | Right |\n| :--- | :---: | ---: |\n| a | b | 123 |\n",
			want: []string{
				`<div class="table-wrap" tabindex="0" role="region" aria-label="Data table">`,
				`<th class="col-left">Left</th>`,
				`<th class="col-center">Center</th>`,
				`<th class="col-right tabular">Right</th>`,
				`<td class="col-left">a</td>`,
				`<td class="col-center">b</td>`,
				`<td class="col-right tabular">123</td>`,
				`</div>`,
			},
			forbid: []string{`style="`, `align="`},
		},
		{
			name: "fenced bash code block includes language header, chroma token classes, and escapes HTML",
			md:   "```bash\n# comment\necho \"a < b & c > d\"\n```\n",
			want: []string{
				`<div class="code-block"><div class="code-head"><span class="code-lang">bash</span></div><pre tabindex="0"><code class="language-bash">`,
				`<span class="tok-c1"># comment`,
				`<span class="tok-nb">echo</span>`,
				`&lt; b &amp; c &gt; d`,
				`</code></pre></div>`,
			},
			forbid: []string{`style="`},
		},
		{
			name: "fenced code block with unknown language falls back to escaped plain text",
			md:   "```unknownlang\na < b & c > d\n```\n",
			want: []string{
				`<div class="code-block"><div class="code-head"><span class="code-lang">unknownlang</span></div><pre tabindex="0"><code class="language-unknownlang">a &lt; b &amp; c &gt; d`,
				`</code></pre></div>`,
			},
			forbid: []string{`style="`, `class="tok-`},
		},
		{
			name: "fenced code block without language omits header",
			md:   "```\nplain text\n```\n",
			want: []string{
				`<div class="code-block"><pre tabindex="0"><code>plain text`,
				`</code></pre></div>`,
			},
			forbid: []string{`class="code-head"`},
		},
		{
			name: "compact NOTE callout renders aside without marker",
			md:   "> [!NOTE]\n> **Title**\n> Body line.\n",
			want: []string{
				`<aside class="callout callout-info" role="note">`,
				`<strong>Title</strong>`,
				`Body line.`,
				`</aside>`,
			},
			forbid: []string{`[!NOTE]`, `<blockquote`},
		},
		{
			name: "separated WARNING callout renders aside without marker",
			md:   "> [!WARNING]\n>\n> **Watch out**\n>\n> Details here.\n",
			want: []string{
				`<aside class="callout callout-warning" role="note">`,
				`<strong>Watch out</strong>`,
				`Details here.`,
				`</aside>`,
			},
			forbid: []string{`[!WARNING]`, `<blockquote`},
		},
		{
			name: "regular blockquote stays blockquote",
			md:   "> Just a quote.\n",
			want: []string{
				`<blockquote>`,
				`Just a quote.`,
				`</blockquote>`,
			},
			forbid: []string{`<aside`, `callout`},
		},
		{
			name: "callout marker immediately followed by bold text without whitespace stays blockquote",
			md:   "> [!NOTE]**bold**\n",
			want: []string{
				`<blockquote>`,
				`[!NOTE]<strong>bold</strong>`,
				`</blockquote>`,
			},
			forbid: []string{`<aside`, `callout`},
		},
		{
			name: "links add doc-link and external links open in new tab",
			md:   "[ext](https://example.com) [self](https://rustatian.me/about) [rel](/blog/) [hash](#sec)\n",
			want: []string{
				`<a href="https://example.com" class="doc-link" target="_blank" rel="noopener noreferrer">ext</a>`,
				`<a href="https://rustatian.me/about" class="doc-link">self</a>`,
				`<a href="/blog/" class="doc-link">rel</a>`,
				`<a href="#sec" class="doc-link">hash</a>`,
			},
		},
		{
			name: "headings receive auto id attributes",
			md:   "## Pin processes to disjoint CPU cores\n",
			want: []string{
				`<h2 id="pin-processes-to-disjoint-cpu-cores">Pin processes to disjoint CPU cores</h2>`,
			},
		},
		{
			name:   "raw HTML script and javascript links are neutralized",
			md:     "<script>alert(1)</script>\n\n[bad](javascript:alert(1))\n",
			forbid: []string{`<script>`, `href="javascript:`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotHTML, err := renderMarkdown([]byte(tc.md))
			if err != nil {
				t.Fatalf("renderMarkdown() error: %v", err)
			}
			got := string(gotHTML)
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("output missing %q:\n%s", w, got)
				}
			}
			for _, f := range tc.forbid {
				if strings.Contains(got, f) {
					t.Errorf("output unexpectedly contains %q:\n%s", f, got)
				}
			}
		})
	}
}

func TestLoadFS(t *testing.T) {
	fsys := fstest.MapFS{
		"posts/older.md": {Data: []byte("---\nslug: older\ntitle: Older\ndate: 2026-01-01\nsummary: S\n---\n\nBody.\n")},
		"posts/zeta.md":  {Data: []byte("---\nslug: zeta\ntitle: Zeta\ndate: 2026-12-08\nsummary: S\n---\n\nBody.\n")},
		"posts/alpha.md": {Data: []byte("---\nslug: alpha\ntitle: Alpha\ndate: 2026-12-08\nsummary: S\n---\n\nBody.\n")},
	}

	posts, err := loadFS(fsys, "posts")
	if err != nil {
		t.Fatalf("loadFS() error: %v", err)
	}
	wantOrder := []string{"alpha", "zeta", "older"}
	if len(posts) != len(wantOrder) {
		t.Fatalf("len(posts) = %d, want %d", len(posts), len(wantOrder))
	}
	for i, wantSlug := range wantOrder {
		if posts[i].Slug != wantSlug {
			t.Errorf("posts[%d].Slug = %q, want %q", i, posts[i].Slug, wantSlug)
		}
	}
}

func TestEmbeddedPosts(t *testing.T) {
	posts, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if len(posts) == 0 {
		t.Fatal("Load() returned zero posts")
	}

	var target *Post
	for i := range posts {
		if posts[i].Slug == "make-it-faster-the-correct-way" {
			target = &posts[i]
			break
		}
	}
	if target == nil {
		t.Fatal("missing embedded post make-it-faster-the-correct-way")
	}

	if target.Title != "'make it faster' the correct way" {
		t.Errorf("Title = %q, want %q", target.Title, "'make it faster' the correct way")
	}
	if target.Date != "2026-12-08" {
		t.Errorf("Date = %q, want 2026-12-08", target.Date)
	}
	if target.Author != "Valery Piashchynski" {
		t.Errorf("Author = %q, want Valery Piashchynski", target.Author)
	}
	const wantOrigin = "https://rapira.rs/blog/make-it-faster-the-correct-way/"
	if target.CanonicalURL != wantOrigin {
		t.Errorf("CanonicalURL = %q, want %q", target.CanonicalURL, wantOrigin)
	}
	if target.OriginalURL != wantOrigin {
		t.Errorf("OriginalURL = %q, want %q", target.OriginalURL, wantOrigin)
	}
	if target.OriginalSite != "rapira.rs" {
		t.Errorf("OriginalSite = %q, want rapira.rs", target.OriginalSite)
	}

	html := string(target.HTML)
	wantStrings := []string{
		"Pin processes to disjoint CPU cores",
		"Compile a release binary with symbols and frame pointers",
		"Inspect hardware counters and CPU profiles with perf",
		"Analyze flamegraphs",
		"Fix only what the profile proved",
		"Why we use two load-generator servers and one Rapira server",
		"Profile-Guided Optimization (PGO) on real traffic",
		"Checklist before you say",
		"Further reading",
		"https://rapira.rs/docs/static-files/",
		"https://rapira.rs/docs/intro/build-from-source/",
		"https://rapira.rs/docs/intro/build-from-source/#pgo",
		"https://rapira.rs/docs/process-model/",
	}
	for _, w := range wantStrings {
		if !strings.Contains(html, w) {
			t.Errorf("rendered HTML missing %q", w)
		}
	}

	wantCounts := map[string]int{
		`<div class="table-wrap"`: 3,
		`<div class="code-block">`: 8,
		`callout-info`:            1,
		`callout-warning`:         1,
	}
	for sub, want := range wantCounts {
		if got := strings.Count(html, sub); got != want {
			t.Errorf("count(%q) = %d, want %d", sub, got, want)
		}
	}

	forbid := []string{"<img", "<svg", `style="`, `href="/docs/`, "[!NOTE]", "[!WARNING]"}
	for _, f := range forbid {
		if strings.Contains(html, f) {
			t.Errorf("rendered HTML unexpectedly contains %q", f)
		}
	}
}
