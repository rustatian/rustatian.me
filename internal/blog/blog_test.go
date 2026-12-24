package blog

import (
	"encoding/xml"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestEstimateReadingMinutes(t *testing.T) {
	tests := []struct {
		name  string
		words int
		want  int
	}{
		{name: "single word", words: 1, want: 1},
		{name: "exact 220 words boundary", words: 220, want: 1},
		{name: "221 words rounds up to 2", words: 221, want: 2},
		{name: "441 words rounds up to 3", words: 441, want: 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Repeat("word ", tc.words)
			if got := estimateReadingMinutes(body); got != tc.want {
				t.Errorf("estimateReadingMinutes(%d words) = %d, want %d", tc.words, got, tc.want)
			}
		})
	}
}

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

	longBodyMarkdown := "---\nslug: long-post\ntitle: Long Post\ndate: 2026-12-03\nsummary: Summary.\n---\n\n" + strings.Repeat("word ", 221) + "\n"
	blankAndHRMarkdown := "---\nslug: hr-post\ntitle: HR Post\n\ndate: 2026-12-04\nsummary: Summary: with colon.\n---\n\nIntro\n\n---\n\nAfter rule.\n"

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
		wantReadMins  int
		wantHTMLSub   string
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
			wantReadMins:  1,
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
			wantReadMins:  1,
		},
		{
			name:          "valid CRLF line endings normalized",
			filename:      "crlf-post.md",
			raw:           "---\r\nslug: crlf-post\r\ntitle: CRLF Title\r\ndate: 2026-12-02\r\nsummary: CRLF summary.\r\n---\r\n\r\nHello.\r\n",
			wantTitle:     "CRLF Title",
			wantAuthor:    "Valery Piashchynski",
			wantPageURL:   "https://rustatian.me/blog/crlf-post/",
			wantCanonical: "https://rustatian.me/blog/crlf-post/",
			wantDate:      "2026-12-02",
			wantRFC2822:   "Wed, 02 Dec 2026 00:00:00 +0000",
			wantReadMins:  1,
		},
		{
			name:          "long post crosses 220-word reading time boundary",
			filename:      "long-post.md",
			raw:           longBodyMarkdown,
			wantTitle:     "Long Post",
			wantAuthor:    "Valery Piashchynski",
			wantPageURL:   "https://rustatian.me/blog/long-post/",
			wantCanonical: "https://rustatian.me/blog/long-post/",
			wantDate:      "2026-12-03",
			wantRFC2822:   "Thu, 03 Dec 2026 00:00:00 +0000",
			wantReadMins:  2,
		},
		{
			name:          "blank frontmatter line, colon in value, and horizontal rule in body",
			filename:      "hr-post.md",
			raw:           blankAndHRMarkdown,
			wantTitle:     "HR Post",
			wantAuthor:    "Valery Piashchynski",
			wantPageURL:   "https://rustatian.me/blog/hr-post/",
			wantCanonical: "https://rustatian.me/blog/hr-post/",
			wantDate:      "2026-12-04",
			wantRFC2822:   "Fri, 04 Dec 2026 00:00:00 +0000",
			wantReadMins:  1,
			wantHTMLSub:   "<hr>",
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
			name:     "frontmatter line without colon rejected",
			filename: "bad-line.md",
			raw:      "---\nslug: bad-line\ninvalidline\ntitle: T\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "invalid frontmatter line",
		},
		{
			name:     "duplicate frontmatter key rejected",
			filename: "dup-key.md",
			raw:      "---\nslug: dup-key\ntitle: First\ntitle: Second\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "duplicate frontmatter key",
		},
		{
			name:     "unknown frontmatter key rejected",
			filename: "bad-key.md",
			raw:      "---\nslug: bad-key\ntitle: T\ndate: 2026-12-01\nsummary: S\ncategory: go\n---\n\nBody.\n",
			wantErr:  "unknown frontmatter key",
		},
		{
			name:     "empty tag item rejected",
			filename: "empty-tag.md",
			raw:      "---\nslug: empty-tag\ntitle: T\ndate: 2026-12-01\nsummary: S\ntags: Rust, , Go\n---\n\nBody.\n",
			wantErr:  "empty tag",
		},
		{
			name:     "duplicate case-insensitive tag rejected",
			filename: "dup-tag.md",
			raw:      "---\nslug: dup-tag\ntitle: T\ndate: 2026-12-01\nsummary: S\ntags: Rust, rust\n---\n\nBody.\n",
			wantErr:  "duplicate tag",
		},
		{
			name:     "invalid tag character rejected",
			filename: "bad-tag.md",
			raw:      "---\nslug: bad-tag\ntitle: T\ndate: 2026-12-01\nsummary: S\ntags: Rust, <script>\n---\n\nBody.\n",
			wantErr:  "invalid tag",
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
			name:     "empty slug rejected",
			filename: "empty.md",
			raw:      "---\nslug: \ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "slug",
		},
		{
			name:     "leading hyphen slug rejected",
			filename: "-foo.md",
			raw:      "---\nslug: -foo\ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "slug",
		},
		{
			name:     "trailing hyphen slug rejected",
			filename: "foo-.md",
			raw:      "---\nslug: foo-\ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "slug",
		},
		{
			name:     "double hyphen slug rejected",
			filename: "a--b.md",
			raw:      "---\nslug: a--b\ntitle: Title\ndate: 2026-12-01\nsummary: S\n---\n\nBody.\n",
			wantErr:  "slug",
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
			name:     "hostless canonical URL rejected",
			filename: "hostless-url.md",
			raw:      "---\nslug: hostless-url\ntitle: Title\ndate: 2026-12-01\nsummary: S\ncanonical_url: https:///post\n---\n\nBody.\n",
			wantErr:  "canonical_url",
		},
		{
			name:     "port-only canonical URL rejected",
			filename: "port-only.md",
			raw:      "---\nslug: port-only\ntitle: Title\ndate: 2026-12-01\nsummary: S\ncanonical_url: https://:443/post\n---\n\nBody.\n",
			wantErr:  "canonical_url",
		},
		{
			name:     "userinfo canonical URL rejected",
			filename: "userinfo.md",
			raw:      "---\nslug: userinfo\ntitle: Title\ndate: 2026-12-01\nsummary: S\ncanonical_url: https://user:pass@example.com/post\n---\n\nBody.\n",
			wantErr:  "canonical_url",
		},
		{
			name:     "whitespace in canonical URL rejected",
			filename: "ws-url.md",
			raw:      "---\nslug: ws-url\ntitle: Title\ndate: 2026-12-01\nsummary: S\ncanonical_url: https://example.com/my post\n---\n\nBody.\n",
			wantErr:  "canonical_url",
		},
		{
			name:     "http original_url rejected",
			filename: "http-origin.md",
			raw:      "---\nslug: http-origin\ntitle: Title\ndate: 2026-12-01\nsummary: S\noriginal_url: http://rapira.rs/blog/x/\noriginal_site: rapira.rs\n---\n\nBody.\n",
			wantErr:  "original_url",
		},
		{
			name:     "javascript original_url rejected",
			filename: "js-origin.md",
			raw:      "---\nslug: js-origin\ntitle: Title\ndate: 2026-12-01\nsummary: S\noriginal_url: javascript:alert(1)\noriginal_site: rapira.rs\n---\n\nBody.\n",
			wantErr:  "original_url",
		},
		{
			name:     "hostless original_url rejected",
			filename: "hostless-origin.md",
			raw:      "---\nslug: hostless-origin\ntitle: Title\ndate: 2026-12-01\nsummary: S\noriginal_url: https:///blog/x/\noriginal_site: rapira.rs\n---\n\nBody.\n",
			wantErr:  "original_url",
		},
		{
			name:     "original_url without original_site rejected",
			filename: "no-origin-site.md",
			raw:      "---\nslug: no-origin-site\ntitle: Title\ndate: 2026-12-01\nsummary: S\noriginal_url: https://rapira.rs/blog/x/\n---\n\nBody.\n",
			wantErr:  "original_site",
		},
		{
			name:     "original_site without original_url rejected",
			filename: "no-origin-url.md",
			raw:      "---\nslug: no-origin-url\ntitle: Title\ndate: 2026-12-01\nsummary: S\noriginal_site: rapira.rs\n---\n\nBody.\n",
			wantErr:  "original_url",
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
			if post.ReadingMinutes != tc.wantReadMins {
				t.Errorf("ReadingMinutes = %d, want %d", post.ReadingMinutes, tc.wantReadMins)
			}
			if tc.wantHTMLSub != "" && !strings.Contains(string(post.HTML), tc.wantHTMLSub) {
				t.Errorf("HTML missing %q:\n%s", tc.wantHTMLSub, post.HTML)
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
			md:   "| Left | Center | Right |\n| :--- | :---: | ---: |\n| a | b | 123 |\n",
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
			name: "fenced bash code block omits language header, emits chroma token classes, and escapes HTML",
			md:   "```bash\n# comment\necho \"a < b & c > d\"\n```\n",
			want: []string{
				`<div class="code-block"><pre tabindex="0"><code class="language-bash">`,
				`<span class="tok-c1"># comment`,
				`<span class="tok-nb">echo</span>`,
				`&lt; b &amp; c &gt; d`,
				`</code></pre></div>`,
			},
			forbid: []string{`style="`, `class="code-head"`, `class="code-lang"`},
		},
		{
			name: "fenced code block with unknown language omits header and falls back to escaped plain text",
			md:   "```unknownlang\na < b & c > d\n```\n",
			want: []string{
				`<div class="code-block"><pre tabindex="0"><code class="language-unknownlang">a &lt; b &amp; c &gt; d`,
				`</code></pre></div>`,
			},
			forbid: []string{`style="`, `class="tok-`, `class="code-head"`},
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
			name: "fenced code block escapes adversarial info string and omits header",
			md:   "```x\"<script>&'\nplain\n```\n",
			want: []string{
				`class="language-x&quot;&lt;script&gt;&amp;'"`,
				`plain`,
			},
			forbid: []string{`<script>`, `x"`, `class="code-head"`},
		},
		{
			name: "figure perf-pipeline renders pure HTML interactive study without SVG or inline style",
			md:   "```figure\nperf-pipeline\n```\n",
			want: []string{
				`<figure class="figure-study figure-pipeline" data-figure="perf-pipeline" data-step="1"`,
				`data-figure-step="1"`,
				`data-figure-step="2"`,
				`data-figure-step="3"`,
				`data-figure-step="4"`,
				`WORKFLOW`,
				`THROUGHPUT CLIFF`,
				`HARDWARE COUNTERS`,
				`CPU FLAMEGRAPH`,
				`STONKS`,
				`chart-down`,
				`chart-counters`,
				`mini-flame`,
				`chart-up`,
			},
			forbid: []string{`<svg`, `style="`, `class="code-block"`},
		},
		{
			name: "figure core-pinning renders pure HTML benchmark study without SVG or inline style",
			md:   "```figure\ncore-pinning\n```\n",
			want: []string{
				`<figure class="figure-study figure-pinning" data-figure="core-pinning" data-mode="unpinned"`,
				`data-figure-mode="unpinned"`,
				`data-figure-mode="pinned"`,
				`OTel disabled`,
				`always_off`,
				`always_on`,
			},
			forbid: []string{`<svg`, `style="`, `class="code-block"`},
		},
		{
			name: "figure ffi-bench renders pure HTML interactive chart without SVG or inline style",
			md:   "```figure\nffi-bench\n```\n",
			want: []string{
				`data-figure="ffi-bench"`,
				`data-figure-mode="time"`,
				`data-figure-mode="speedup"`,
				`Rust (cdylib)`,
				`cgocallback`,
			},
			forbid: []string{`<svg`, `style="`, `class="code-block"`},
		},
		{
			name: "figure bitwise-shift renders 5-step bit grid without SVG or inline style",
			md:   "```figure\nbitwise-shift\n```\n",
			want: []string{
				`data-figure="bitwise-shift"`,
				`data-figure-step="5"`,
				`PREFIX SHIFT`,
				`00001000`,
			},
			forbid: []string{`<svg`, `style="`, `class="code-block"`},
		},
		{
			name: "figure elf-sections renders 3-mode section inspector without SVG or inline style",
			md:   "```figure\nelf-sections\n```\n",
			want: []string{
				`data-figure="elf-sections"`,
				`data-figure-mode="default"`,
				`data-figure-mode="w"`,
				`data-figure-mode="s"`,
				`.gopclntab`,
			},
			forbid: []string{`<svg`, `style="`, `class="code-block"`},
		},
		{
			name: "figure dwarf-lookup renders pure HTML mapping diagram without SVG or inline style",
			md:   "```figure\ndwarf-lookup\n```\n",
			want: []string{
				`data-figure="dwarf-lookup"`,
				`DW_TAG_subprogram`,
				`0x44f930`,
				`nop`,
				`retq`,
			},
			forbid: []string{`<svg`, `style="`, `class="code-block"`},
		},
		{
			name: "unknown figure ID falls back safely to escaped code block",
			md:   "```figure\nunknown-viz<script>\n```\n",
			want: []string{
				`<div class="code-block"><pre tabindex="0"><code class="language-figure">unknown-viz&lt;script&gt;`,
				`</code></pre></div>`,
			},
			forbid: []string{`<figure`, `<script>`, `class="code-head"`},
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
			name: "same-line NOTE callout trims marker and keeps text",
			md:   "> [!NOTE] Inline text\n> second line\n",
			want: []string{
				`<aside class="callout callout-info" role="note">`,
				`Inline text`,
				`second line`,
				`</aside>`,
			},
			forbid: []string{`[!NOTE]`, `<blockquote`},
		},
		{
			name: "marker-only NOTE callout removes empty paragraph",
			md:   "> [!NOTE]\n",
			want: []string{
				`<aside class="callout callout-info" role="note">`,
				`</aside>`,
			},
			forbid: []string{`[!NOTE]`, `<p></p>`},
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
			name: "callout marker with unspaced text stays blockquote",
			md:   "> [!NOTE]text\n\n> [!WARNING]foo\n",
			want: []string{
				`[!NOTE]text`,
				`[!WARNING]foo`,
			},
			forbid: []string{`<aside`, `callout`},
		},
		{
			name: "list blockquote and empty blockquote stay blockquotes",
			md:   "> - item\n\n>\n",
			want: []string{
				`<blockquote>`,
				`<li>item</li>`,
				`</blockquote>`,
			},
			forbid: []string{`<aside`, `callout`},
		},
		{
			name: "links add doc-link and external http/https links open in new tab",
			md:   "[ext](https://example.com) [http](http://example.org) [self](https://rustatian.me/about) [upper](https://RUSTATIAN.ME/about) [spoof](https://rustatian.me.evil.com) [rel](/blog/) [hash](#sec) [mail](mailto:user@example.com)\n",
			want: []string{
				`<a href="https://example.com" class="doc-link" target="_blank" rel="noopener noreferrer">ext</a>`,
				`<a href="http://example.org" class="doc-link" target="_blank" rel="noopener noreferrer">http</a>`,
				`<a href="https://rustatian.me/about" class="doc-link">self</a>`,
				`<a href="https://RUSTATIAN.ME/about" class="doc-link">upper</a>`,
				`<a href="https://rustatian.me.evil.com" class="doc-link" target="_blank" rel="noopener noreferrer">spoof</a>`,
				`<a href="/blog/" class="doc-link">rel</a>`,
				`<a href="#sec" class="doc-link">hash</a>`,
				`<a href="mailto:user@example.com" class="doc-link">mail</a>`,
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
			name: "raw HTML and dangerous link schemes are neutralized",
			md:   "<script>alert(1)</script>\n\n<SCRIPT src=x></SCRIPT>\n\n<img src=x onerror=alert(1)>\n\n<svg onload=alert(1)>\n\n<div style=\"color:red\">x</div>\n\n[bad](javascript:alert(1)) [mixed](JaVaScRiPt:alert(1)) [vbs](vbscript:msgbox(1)) [data](data:text/html,<script>alert(1)</script>) [ent](&#106;avascript:alert(1))\n",
			want: []string{
				`bad`,
				`mixed`,
				`vbs`,
				`data`,
				`ent`,
			},
			forbid: []string{
				`<script`,
				`<SCRIPT`,
				`<img`,
				`<svg`,
				`style=`,
				`href="javascript:`,
				`href="JaVaScRiPt:`,
				`href="vbscript:`,
				`href="data:`,
				`href="&#106;avascript:`,
			},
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
		"posts/older.md":       {Data: []byte("---\nslug: older\ntitle: Older\ndate: 2026-01-01\nsummary: S\n---\n\nBody.\n")},
		"posts/zeta.md":        {Data: []byte("---\nslug: zeta\ntitle: Zeta\ndate: 2026-12-08\nsummary: S\n---\n\nBody.\n")},
		"posts/alpha.md":       {Data: []byte("---\nslug: alpha\ntitle: Alpha\ndate: 2026-12-08\nsummary: S\n---\n\nBody.\n")},
		"posts/notes.txt":      {Data: []byte("ignored")},
		"posts/sub/ignored.md": {Data: []byte("ignored")},
		"empty/.keep":          {Data: []byte("")},
	}

	posts, err := loadFS(fsys, "posts")
	if err != nil {
		t.Fatalf("loadFS(posts) error: %v", err)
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

	emptyPosts, err := loadFS(fsys, "empty")
	if err != nil {
		t.Fatalf("loadFS(empty) error: %v", err)
	}
	if len(emptyPosts) != 0 {
		t.Fatalf("len(emptyPosts) = %d, want 0", len(emptyPosts))
	}
}

func TestEmbeddedPosts(t *testing.T) {
	posts, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	wantSlugs := []string{
		"make-it-faster-the-correct-way",
		"php-ffi-rust-cpp-go",
		"bitwise-and-of-numbers-range",
		"go-ldflags-w-and-s",
	}
	if len(posts) != len(wantSlugs) {
		t.Fatalf("len(posts) = %d, want %d", len(posts), len(wantSlugs))
	}
	bySlug := make(map[string]*Post, len(posts))
	for i := range posts {
		if posts[i].Slug != wantSlugs[i] {
			t.Errorf("posts[%d].Slug = %q, want %q", i, posts[i].Slug, wantSlugs[i])
		}
		bySlug[posts[i].Slug] = &posts[i]
	}

	target := bySlug["make-it-faster-the-correct-way"]
	if target == nil {
		t.Fatal("missing embedded post make-it-faster-the-correct-way")
	}

	const (
		wantOrigin  = "https://rapira.rs/blog/make-it-faster-the-correct-way/"
		wantPageURL = "https://rustatian.me/blog/make-it-faster-the-correct-way/"
		wantSummary = "How we find and fix real performance bottlenecks in Rapira using CPU pinning, frame-pointer release builds, perf, flamegraphs, a multi-VM benchmark rig, and PGO."
	)
	if target.Title != "'make it faster' the correct way" {
		t.Errorf("Title = %q, want %q", target.Title, "'make it faster' the correct way")
	}
	if target.Date != "2026-12-08" {
		t.Errorf("Date = %q, want 2026-12-08", target.Date)
	}
	if target.RFC2822Date != "Tue, 08 Dec 2026 00:00:00 +0000" {
		t.Errorf("RFC2822Date = %q, want Tue, 08 Dec 2026 00:00:00 +0000", target.RFC2822Date)
	}
	if target.Author != "Valery Piashchynski" {
		t.Errorf("Author = %q, want Valery Piashchynski", target.Author)
	}
	if target.PageURL != wantPageURL {
		t.Errorf("PageURL = %q, want %q", target.PageURL, wantPageURL)
	}
	if target.CanonicalURL != wantOrigin {
		t.Errorf("CanonicalURL = %q, want %q", target.CanonicalURL, wantOrigin)
	}
	if target.OriginalURL != wantOrigin {
		t.Errorf("OriginalURL = %q, want %q", target.OriginalURL, wantOrigin)
	}
	if target.OriginalSite != "rapira.rs" {
		t.Errorf("OriginalSite = %q, want rapira.rs", target.OriginalSite)
	}
	if target.Summary != wantSummary {
		t.Errorf("Summary = %q, want %q", target.Summary, wantSummary)
	}
	if target.ReadingMinutes != 15 {
		t.Errorf("ReadingMinutes = %d, want 15", target.ReadingMinutes)
	}

	html := string(target.HTML)
	wantStrings := []string{
		`<h2 id="pin-processes-to-disjoint-cpu-cores">Pin processes to disjoint CPU cores</h2>`,
		`<h2 id="compile-a-release-binary-with-symbols-and-frame-pointers">Compile a release binary with symbols and frame pointers</h2>`,
		`<h2 id="inspect-hardware-counters-and-cpu-profiles-with-perf">Inspect hardware counters and CPU profiles with perf</h2>`,
		`<h2 id="analyze-flamegraphs">Analyze flamegraphs</h2>`,
		`<h2 id="fix-only-what-the-profile-proved">Fix only what the profile proved</h2>`,
		`<h2 id="why-we-use-two-load-generator-servers-and-one-rapira-server">Why we use two load-generator servers and one Rapira server</h2>`,
		`<h2 id="profile-guided-optimization-pgo-on-real-traffic">Profile-Guided Optimization (PGO) on real traffic</h2>`,
		`<h2 id="checklist-before-you-say-make-it-faster">Checklist before you say &quot;make it faster&quot;</h2>`,
		`<h2 id="further-reading">Further reading</h2>`,
		`<a href="https://rapira.rs/docs/static-files/" class="doc-link" target="_blank" rel="noopener noreferrer">`,
		`<a href="https://rapira.rs/docs/intro/build-from-source/" class="doc-link" target="_blank" rel="noopener noreferrer">`,
		`<a href="https://rapira.rs/docs/intro/build-from-source/#pgo" class="doc-link" target="_blank" rel="noopener noreferrer">`,
		`<a href="https://rapira.rs/docs/process-model/" class="doc-link" target="_blank" rel="noopener noreferrer">`,
		`data-figure="perf-pipeline"`,
		`data-figure="core-pinning"`,
	}
	for _, w := range wantStrings {
		if !strings.Contains(html, w) {
			t.Errorf("rendered HTML missing %q", w)
		}
	}

	wantCounts := map[string]int{
		`<div class="table-wrap" tabindex="0" role="region" aria-label="Data table">`: 2,
		`<table>`:                  2,
		`</table>`:                 2,
		`<div class="code-block">`: 8,
		`</code></pre></div>`:      8,
		`data-figure=`:             2,
		`<aside class="callout callout-info" role="note">`:    1,
		`<aside class="callout callout-warning" role="note">`: 1,
		`</aside>`: 2,
	}
	for sub, want := range wantCounts {
		if got := strings.Count(html, sub); got != want {
			t.Errorf("count(%q) = %d, want %d", sub, got, want)
		}
	}

	forbidRe := regexp.MustCompile(`(?i)<img|<svg|\sstyle\s*=|href="/docs/|\[!NOTE\]|\[!WARNING\]`)
	if match := forbidRe.FindString(html); match != "" {
		t.Errorf("rendered HTML unexpectedly contains %q", match)
	}

	newPostChecks := []struct {
		slug string
		want []string
	}{
		{
			slug: "php-ffi-rust-cpp-go",
			want: []string{`data-figure="ffi-bench"`, `https://www.php.net/manual/en/book.ffi.php`, `#[unsafe(no_mangle)]`, `cgocallback`, `0.32 s`, `5.07 s`},
		},
		{
			slug: "bitwise-and-of-numbers-range",
			want: []string{`data-figure="bitwise-shift"`, `O(log n)`, `while mr &lt; nr`},
		},
		{
			slug: "go-ldflags-w-and-s",
			want: []string{`data-figure="elf-sections"`, `data-figure="dwarf-lookup"`, `4,009,984 bytes`, `3.82 MiB`, `.gopclntab`, `RIP`},
		},
	}
	newForbidRe := regexp.MustCompile(`(?i)<img|<svg|\sstyle\s*=|spiralscout|\[!NOTE\]|\[!WARNING\]`)
	for _, tc := range newPostChecks {
		p := bySlug[tc.slug]
		if p == nil {
			t.Fatalf("missing post %q", tc.slug)
		}
		rendered := string(p.HTML)
		for _, w := range tc.want {
			if !strings.Contains(rendered, w) {
				t.Errorf("%s HTML missing %q", tc.slug, w)
			}
		}
		if match := newForbidRe.FindString(rendered); match != "" {
			t.Errorf("%s HTML unexpectedly contains %q", tc.slug, match)
		}
	}
	for _, p := range posts {
		if len(p.Tags) == 0 {
			t.Errorf("post %q has no tags", p.Slug)
		}
	}
	phpHTML := string(bySlug["php-ffi-rust-cpp-go"].HTML)
	for _, banned := range []string{"Full companion source code", "rustatian/articles/php_ffi"} {
		if strings.Contains(phpHTML, banned) {
			t.Errorf("php-ffi-rust-cpp-go HTML must not contain %q", banned)
		}
	}
}

func TestParseTags(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []Tag
		wantErr string
	}{
		{name: "blank input returns nil", raw: "   ", want: nil},
		{
			name: "trims labels and preserves casing",
			raw:  "  Rust ,  Go , PHP , C++ , Custom  ",
			want: []Tag{
				{Label: "Rust", Class: "tag-rust"},
				{Label: "Go", Class: "tag-go"},
				{Label: "PHP", Class: "tag-php"},
				{Label: "C++", Class: "tag-cpp"},
				{Label: "Custom", Class: "tag-default"},
			},
		},
		{
			name: "maps all tag tone aliases",
			raw:  "rust, go, php, c++, ffi, performance, pgo, profiling, compiler, linux, elf, systems, algorithms, bitwise",
			want: []Tag{
				{Label: "rust", Class: "tag-rust"},
				{Label: "go", Class: "tag-go"},
				{Label: "php", Class: "tag-php"},
				{Label: "c++", Class: "tag-cpp"},
				{Label: "ffi", Class: "tag-cpp"},
				{Label: "performance", Class: "tag-perf"},
				{Label: "pgo", Class: "tag-perf"},
				{Label: "profiling", Class: "tag-perf"},
				{Label: "compiler", Class: "tag-perf"},
				{Label: "linux", Class: "tag-sys"},
				{Label: "elf", Class: "tag-sys"},
				{Label: "systems", Class: "tag-sys"},
				{Label: "algorithms", Class: "tag-algo"},
				{Label: "bitwise", Class: "tag-algo"},
			},
		},
		{
			name: "accepts 24-character tag",
			raw:  "a12345678901234567890123",
			want: []Tag{{Label: "a12345678901234567890123", Class: "tag-default"}},
		},
		{
			name:    "rejects 25-character tag",
			raw:     "a123456789012345678901234",
			wantErr: "invalid tag",
		},
		{
			name:    "rejects leading comma",
			raw:     ",Rust",
			wantErr: "empty tag",
		},
		{
			name:    "rejects trailing comma",
			raw:     "Rust,",
			wantErr: "empty tag",
		},
		{
			name:    "rejects double comma",
			raw:     "Rust,,Go",
			wantErr: "empty tag",
		},
		{
			name:    "rejects leading hyphen",
			raw:     "-rust",
			wantErr: "invalid tag",
		},
		{
			name:    "rejects case-insensitive duplicate",
			raw:     "Rust, rust",
			wantErr: "duplicate tag",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseTags(tc.raw)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("parseTags(%q) err = %v, want substring %q", tc.raw, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseTags(%q) unexpected err = %v", tc.raw, err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("parseTags(%q) = %+v, want %+v", tc.raw, got, tc.want)
			}
		})
	}
}

func TestFigureTableSemantics(t *testing.T) {
	type xmlNode struct {
		tag      string
		attrs    map[string]string
		children []*xmlNode
	}

	parseXMLTree := func(t *testing.T, src string) *xmlNode {
		t.Helper()
		dec := xml.NewDecoder(strings.NewReader(src))
		var stack []*xmlNode
		var root *xmlNode
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("xml.Token error: %v", err)
			}
			switch el := tok.(type) {
			case xml.StartElement:
				attrs := make(map[string]string, len(el.Attr))
				for _, a := range el.Attr {
					attrs[a.Name.Local] = a.Value
				}
				node := &xmlNode{tag: el.Name.Local, attrs: attrs}
				if len(stack) == 0 {
					root = node
				} else {
					parent := stack[len(stack)-1]
					parent.children = append(parent.children, node)
				}
				stack = append(stack, node)
			case xml.EndElement:
				stack = stack[:len(stack)-1]
			}
		}
		if root == nil {
			t.Fatalf("empty XML document")
		}
		return root
	}

	var walk func(n *xmlNode, fn func(*xmlNode))
	walk = func(n *xmlNode, fn func(*xmlNode)) {
		fn(n)
		for _, c := range n.children {
			walk(c, fn)
		}
	}
	hasClass := func(n *xmlNode, cls string) bool {
		return slices.Contains(strings.Fields(n.attrs["class"]), cls)
	}

	tests := []struct {
		name string
		html string
	}{
		{name: "core-pinning", html: corePinningHTML},
		{name: "ffi-bench", html: ffiBenchHTML},
		{name: "elf-sections", html: elfSectionsHTML},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := parseXMLTree(t, tc.html)
			var tables []*xmlNode
			walk(root, func(n *xmlNode) {
				if n.attrs["role"] == "table" {
					tables = append(tables, n)
				}
			})
			if len(tables) != 1 {
				t.Fatalf("%s found %d role=table containers, want 1", tc.name, len(tables))
			}

			var rows []*xmlNode
			walk(tables[0], func(n *xmlNode) {
				if hasClass(n, "pin-row") {
					if n.attrs["role"] != "row" {
						t.Errorf("%s pin-row element missing role=row (got %q)", tc.name, n.attrs["role"])
					}
					rows = append(rows, n)
				}
			})
			if len(rows) < 2 {
				t.Fatalf("%s found %d rows, want >= 2", tc.name, len(rows))
			}

			if !hasClass(rows[0], "pin-head") {
				t.Errorf("%s header row classes %q missing pin-head", tc.name, rows[0].attrs["class"])
			}
			wantCols := len(rows[0].children)
			if wantCols == 0 {
				t.Fatalf("%s header row has 0 direct child columns", tc.name)
			}
			for j, col := range rows[0].children {
				if col.attrs["role"] != "columnheader" {
					t.Errorf("%s header child %d role = %q, want columnheader", tc.name, j+1, col.attrs["role"])
				}
			}

			for i, row := range rows[1:] {
				if len(row.children) != wantCols {
					t.Errorf("%s data row %d has %d direct children, want %d", tc.name, i+1, len(row.children), wantCols)
				}
				for j, cell := range row.children {
					if cell.attrs["role"] != "cell" {
						t.Errorf("%s data row %d child %d role = %q, want cell", tc.name, i+1, j+1, cell.attrs["role"])
					}
				}
				walk(row, func(n *xmlNode) {
					if n.attrs["role"] == "columnheader" {
						t.Errorf("%s data row %d unexpectedly contains role=columnheader", tc.name, i+1)
					}
				})
			}
		})
	}
}
