// Package blog embeds, validates, and renders Markdown blog articles for rustatian.me.
package blog

import (
	"cmp"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/rustatian/rustatian.me/internal/profile"
)

//go:embed posts/*.md
var embeddedPosts embed.FS

var (
	slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	tagRe  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 +#._-]{0,23}$`)
)

const wordsPerMinute = 220

// Tag holds a display label and its deterministic CSS color class.
type Tag struct {
	Label string
	Class string
}

// Post holds validated metadata and rendered CSP-safe HTML for one blog article.
type Post struct {
	Slug           string
	Title          string
	Date           string
	PublishedAt    time.Time
	RFC2822Date    string
	Summary        string
	Tags           []Tag
	Author         string
	PageURL        string
	CanonicalURL   string
	OriginalURL    string
	OriginalSite   string
	ReadingMinutes int
	HTML           template.HTML
}

type frontmatter struct {
	slug         string
	title        string
	date         string
	summary      string
	tags         string
	author       string
	canonicalURL string
	originalURL  string
	originalSite string
}

// Load parses, validates, and renders all embedded blog posts sorted newest-first.
func Load() ([]Post, error) {
	return loadFS(embeddedPosts, "posts")
}

func loadFS(fsys fs.FS, dir string) ([]Post, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read blog dir %s: %w", dir, err)
	}

	posts := make([]Post, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		raw, err := fs.ReadFile(fsys, path.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read blog post %s: %w", entry.Name(), err)
		}
		post, err := parsePost(entry.Name(), raw)
		if err != nil {
			return nil, fmt.Errorf("parse blog post %s: %w", entry.Name(), err)
		}
		posts = append(posts, post)
	}

	slices.SortFunc(posts, func(a, b Post) int {
		if c := b.PublishedAt.Compare(a.PublishedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.Slug, b.Slug)
	})
	return posts, nil
}

func parsePost(filename string, raw []byte) (Post, error) {
	fm, body, err := parseFrontmatter(raw)
	if err != nil {
		return Post{}, err
	}

	if !slugRe.MatchString(fm.slug) {
		return Post{}, fmt.Errorf("invalid slug %q", fm.slug)
	}
	wantSlug := strings.TrimSuffix(path.Base(filename), ".md")
	if fm.slug != wantSlug {
		return Post{}, fmt.Errorf("slug %q does not match filename %q", fm.slug, filename)
	}
	if fm.title == "" {
		return Post{}, fmt.Errorf("missing title")
	}
	if fm.summary == "" {
		return Post{}, fmt.Errorf("missing summary")
	}

	publishedAt, err := time.Parse("2006-01-02", fm.date)
	if err != nil {
		return Post{}, fmt.Errorf("invalid date %q: %w", fm.date, err)
	}
	publishedAt = publishedAt.UTC()

	pageURL := profile.SiteURL + "/blog/" + fm.slug + "/"
	canonicalURL := cmp.Or(fm.canonicalURL, pageURL)
	if err := validateHTTPSURL(canonicalURL); err != nil {
		return Post{}, fmt.Errorf("invalid canonical_url %q: %w", canonicalURL, err)
	}
	if fm.originalURL != "" {
		if err := validateHTTPSURL(fm.originalURL); err != nil {
			return Post{}, fmt.Errorf("invalid original_url %q: %w", fm.originalURL, err)
		}
		if fm.originalSite == "" {
			return Post{}, fmt.Errorf("original_url requires original_site")
		}
	}
	if fm.originalSite != "" && fm.originalURL == "" {
		return Post{}, fmt.Errorf("original_site requires original_url")
	}

	trimmedBody := strings.TrimSpace(string(body))
	if trimmedBody == "" {
		return Post{}, fmt.Errorf("empty body")
	}

	tags, err := parseTags(fm.tags)
	if err != nil {
		return Post{}, err
	}

	rendered, err := renderMarkdown(body)
	if err != nil {
		return Post{}, fmt.Errorf("render markdown: %w", err)
	}

	return Post{
		Slug:           fm.slug,
		Title:          fm.title,
		Date:           fm.date,
		PublishedAt:    publishedAt,
		RFC2822Date:    publishedAt.Format(time.RFC1123Z),
		Summary:        fm.summary,
		Tags:           tags,
		Author:         cmp.Or(fm.author, profile.Profile.Name),
		PageURL:        pageURL,
		CanonicalURL:   canonicalURL,
		OriginalURL:    fm.originalURL,
		OriginalSite:   fm.originalSite,
		ReadingMinutes: estimateReadingMinutes(trimmedBody),
		HTML:           rendered,
	}, nil
}

func parseFrontmatter(raw []byte) (frontmatter, []byte, error) {
	normalized := strings.ReplaceAll(string(raw), "\r\n", "\n")
	rest, ok := strings.CutPrefix(normalized, "---\n")
	if !ok {
		return frontmatter{}, nil, fmt.Errorf("missing opening frontmatter delimiter")
	}
	header, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return frontmatter{}, nil, fmt.Errorf("missing closing frontmatter delimiter")
	}

	var fm frontmatter
	seen := make(map[string]struct{}, 8)
	for line := range strings.SplitSeq(header, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			return frontmatter{}, nil, fmt.Errorf("invalid frontmatter line %q", line)
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if _, dup := seen[key]; dup {
			return frontmatter{}, nil, fmt.Errorf("duplicate frontmatter key %q", key)
		}
		seen[key] = struct{}{}

		switch key {
		case "slug":
			fm.slug = val
		case "title":
			fm.title = val
		case "date":
			fm.date = val
		case "summary":
			fm.summary = val
		case "tags":
			fm.tags = val
		case "author":
			fm.author = val
		case "canonical_url":
			fm.canonicalURL = val
		case "original_url":
			fm.originalURL = val
		case "original_site":
			fm.originalSite = val
		default:
			return frontmatter{}, nil, fmt.Errorf("unknown frontmatter key %q", key)
		}
	}
	return fm, []byte(body), nil
}

func validateHTTPSURL(raw string) error {
	if strings.ContainsAny(raw, " \t\r\n") {
		return fmt.Errorf("URL must not contain whitespace")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return fmt.Errorf("URL must use https scheme with a hostname and no userinfo")
	}
	return nil
}

func parseTags(raw string) ([]Tag, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var tags []Tag
	seen := make(map[string]struct{}, 4)
	for part := range strings.SplitSeq(raw, ",") {
		label := strings.TrimSpace(part)
		if label == "" {
			return nil, fmt.Errorf("empty tag in %q", raw)
		}
		if !tagRe.MatchString(label) {
			return nil, fmt.Errorf("invalid tag %q", label)
		}
		key := strings.ToLower(label)
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("duplicate tag %q", label)
		}
		seen[key] = struct{}{}
		tags = append(tags, Tag{
			Label: label,
			Class: tagToneClass(key),
		})
	}
	return tags, nil
}

func tagToneClass(lower string) string {
	switch lower {
	case "rust":
		return "tag-rust"
	case "go":
		return "tag-go"
	case "php":
		return "tag-php"
	case "c++", "ffi":
		return "tag-cpp"
	case "performance", "pgo", "profiling", "compiler":
		return "tag-perf"
	case "linux", "elf", "systems":
		return "tag-sys"
	case "algorithms", "bitwise":
		return "tag-algo"
	default:
		return "tag-default"
	}
}

func estimateReadingMinutes(markdownBody string) int {
	words := len(strings.Fields(markdownBody))
	return max(1, (words+wordsPerMinute-1)/wordsPerMinute)
}
