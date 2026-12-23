// Package site generates the static HTML, hashed assets, and sitemap for rustatian.me.
package site

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rustatian/rustatian.me/internal/blog"
	"github.com/rustatian/rustatian.me/internal/ghdata"
	"github.com/rustatian/rustatian.me/internal/httpserver"
	"github.com/rustatian/rustatian.me/internal/profile"
)

//go:embed templates/*.html assets/* assets/fonts/*.woff2 assets/games/*
var embedded embed.FS

const blogDescription = "Engineering notes on Go, Rust, performance profiling, and distributed systems."

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc string `xml:"loc"`
}

type Options struct {
	OutDir    string
	PublicDir string
	Snapshot  *ghdata.Snapshot
	Now       time.Time
}

type AssetPaths struct {
	CSS         string
	JS          string
	Favicon     string
	Minesweeper string
	Solitaire   string
	SkiFree     string
}

type pageData struct {
	Title                   string
	Description             string
	Canonical               string
	OGType                  string
	OGURL                   string
	PublishedTime           string
	OGImage                 string
	NoIndex                 bool
	ThemeScript             template.JS
	Assets                  AssetPaths
	Year                    int
	Profile                 profile.Info
	FeaturedWork            []profile.FeaturedSystem
	Timeline                []profile.TimelineEntry
	PrintEnterpriseTimeline []profile.TimelineEntry
	PrintOSSTimeline        []profile.TimelineEntry
	EnterpriseCount         int
	OSSCount                int
	SkillGroups             []profile.SkillGroup
	Socials                 []profile.SocialItem
	GitHub                  *ghdata.CalendarView
	Posts                   []blog.Post
	Post                    *blog.Post
}

// Build renders /, /404, /blog, /blog/<slug>, feed.xml, sitemap.xml, hashed assets, and copies public/ into opts.OutDir.
func Build(opts Options) error {
	posts, err := blog.Load()
	if err != nil {
		return err
	}
	return buildWithPosts(opts, posts)
}

func buildWithPosts(opts Options, posts []blog.Post) error {
	now := opts.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	if err := os.RemoveAll(opts.OutDir); err != nil {
		return fmt.Errorf("clean output dir: %w", err)
	}
	assetsDir := filepath.Join(opts.OutDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return fmt.Errorf("create assets dir: %w", err)
	}

	fontCSS, err := buildFontCSS(assetsDir)
	if err != nil {
		return err
	}
	baseCSS, err := embedded.ReadFile("assets/win95.css")
	if err != nil {
		return fmt.Errorf("read embedded assets/win95.css: %w", err)
	}
	cssRaw := append([]byte(fontCSS), baseCSS...)
	cssPath, err := writeHashedBytes(cssRaw, "win95", ".css", assetsDir)
	if err != nil {
		return err
	}
	jsPath, err := writeHashedAsset("assets/app.js", "app", ".js", assetsDir)
	if err != nil {
		return err
	}
	favPath, err := writeHashedAsset("assets/favicon.svg", "favicon", ".svg", assetsDir)
	if err != nil {
		return err
	}
	minePath, err := writeHashedAsset("assets/games/minesweeper.js", "minesweeper", ".js", assetsDir)
	if err != nil {
		return err
	}
	solPath, err := writeHashedAsset("assets/games/solitaire.js", "solitaire", ".js", assetsDir)
	if err != nil {
		return err
	}
	skiPath, err := writeHashedAsset("assets/games/skifree.js", "skifree", ".js", assetsDir)
	if err != nil {
		return err
	}

	assets := AssetPaths{
		CSS:         cssPath,
		JS:          jsPath,
		Favicon:     favPath,
		Minesweeper: minePath,
		Solitaire:   solPath,
		SkiFree:     skiPath,
	}
	var entCount, ossCount int
	var printEntTimeline, printOSSTimeline []profile.TimelineEntry
	for _, entry := range profile.Timeline {
		if entry.Kind == "oss" {
			ossCount++
			if !entry.OmitFromPrint {
				printOSSTimeline = append(printOSSTimeline, entry)
			}
			continue
		}
		entCount++
		if !entry.OmitFromPrint {
			printEntTimeline = append(printEntTimeline, entry)
		}
	}

	base := pageData{
		OGImage:                 profile.SiteURL + profile.OGImagePath,
		ThemeScript:             template.JS(httpserver.InlineThemeScript),
		Assets:                  assets,
		Year:                    now.Year(),
		Profile:                 profile.Profile,
		FeaturedWork:            profile.FeaturedWork,
		Timeline:                profile.Timeline,
		PrintEnterpriseTimeline: printEntTimeline,
		PrintOSSTimeline:        printOSSTimeline,
		EnterpriseCount:         entCount,
		OSSCount:                ossCount,
		SkillGroups:             profile.SkillGroups,
		Socials:                 profile.Socials,
		GitHub:                  ghdata.BuildView(opts.Snapshot, now),
	}

	homeData := base
	homeData.Title = fmt.Sprintf("%s (%s) - %s", profile.Profile.Name, profile.Profile.Handle, profile.Profile.Role)
	homeData.Description = profile.Profile.Bio
	homeData.Canonical = profile.SiteURL + "/"
	if err := renderPage([]string{"templates/home.html"}, homeData, filepath.Join(opts.OutDir, "index.html")); err != nil {
		return err
	}

	notFoundData := base
	notFoundData.Title = fmt.Sprintf("404 - %s", profile.Profile.Handle)
	notFoundData.Description = "This URL does not match any page on rustatian.me."
	notFoundData.NoIndex = true
	if err := renderPage([]string{"templates/404.html"}, notFoundData, filepath.Join(opts.OutDir, "404", "index.html")); err != nil {
		return err
	}

	blogIndexData := base
	blogIndexData.Title = fmt.Sprintf("Blog - %s", profile.Profile.Handle)
	blogIndexData.Description = blogDescription
	blogIndexData.Canonical = profile.SiteURL + "/blog/"
	blogIndexData.OGType = "website"
	blogIndexData.OGURL = blogIndexData.Canonical
	blogIndexData.Posts = posts
	if err := renderPage([]string{"templates/blog_shell.html", "templates/blog_index.html"}, blogIndexData, filepath.Join(opts.OutDir, "blog", "index.html")); err != nil {
		return err
	}

	for i := range posts {
		p := &posts[i]
		postData := base
		postData.Title = fmt.Sprintf("%s - %s", p.Title, profile.Profile.Handle)
		postData.Description = p.Summary
		postData.Canonical = p.CanonicalURL
		postData.OGType = "article"
		postData.OGURL = p.PageURL
		postData.PublishedTime = p.Date
		postData.Post = p
		outPath := filepath.Join(opts.OutDir, "blog", p.Slug, "index.html")
		if err := renderPage([]string{"templates/blog_shell.html", "templates/blog_post.html"}, postData, outPath); err != nil {
			return err
		}
	}

	feed, err := buildRSS(posts, now)
	if err != nil {
		return fmt.Errorf("build feed.xml: %w", err)
	}
	if err := os.WriteFile(filepath.Join(opts.OutDir, "feed.xml"), feed, 0o644); err != nil {
		return fmt.Errorf("write feed.xml: %w", err)
	}

	sitemap, err := buildSitemap(posts)
	if err != nil {
		return fmt.Errorf("build sitemap.xml: %w", err)
	}
	if err := os.WriteFile(filepath.Join(opts.OutDir, "sitemap.xml"), sitemap, 0o644); err != nil {
		return fmt.Errorf("write sitemap.xml: %w", err)
	}

	if opts.PublicDir != "" {
		if err := copyDir(opts.PublicDir, opts.OutDir); err != nil {
			return err
		}
	}

	return nil
}

func writeHashedAsset(embedPath, prefix, ext, assetsDir string) (string, error) {
	raw, err := embedded.ReadFile(embedPath)
	if err != nil {
		return "", fmt.Errorf("read embedded %s: %w", embedPath, err)
	}
	return writeHashedBytes(raw, prefix, ext, assetsDir)
}

func writeHashedBytes(raw []byte, prefix, ext, assetsDir string) (string, error) {
	sum := sha256.Sum256(raw)
	name := fmt.Sprintf("%s-%s%s", prefix, hex.EncodeToString(sum[:6]), ext)
	if err := os.WriteFile(filepath.Join(assetsDir, name), raw, 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", name, err)
	}
	return "/assets/" + name, nil
}

func buildSitemap(posts []blog.Post) ([]byte, error) {
	urls := make([]sitemapURL, 0, len(posts)+2)
	urls = append(urls,
		sitemapURL{Loc: profile.SiteURL + "/"},
		sitemapURL{Loc: profile.SiteURL + "/blog/"},
	)
	for _, p := range posts {
		urls = append(urls, sitemapURL{Loc: p.PageURL})
	}
	out, err := xml.MarshalIndent(sitemapURLSet{
		XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(append([]byte(xml.Header), out...), '\n'), nil
}

func renderPage(tmplPaths []string, data pageData, outPath string) error {
	funcs := template.FuncMap{
		"contribLabel": func(date string, count int) string {
			unit := "contributions"
			if count == 1 {
				unit = "contribution"
			}
			return fmt.Sprintf("%s: %d %s", date, count, unit)
		},
		"pluralUnit": func(n int, singular, plural string) string {
			if n == 1 {
				return singular
			}
			return plural
		},
		"padCount": func(n int) string {
			return fmt.Sprintf("%4d", n)
		},
		"contribBar": func(n int) string {
			if n <= 0 {
				return "."
			}
			return strings.Repeat("#", min(n, 24))
		},
	}
	tmpl, err := template.New(filepath.Base(tmplPaths[0])).Funcs(funcs).ParseFS(embedded, tmplPaths...)
	if err != nil {
		return fmt.Errorf("parse %v: %w", tmplPaths, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("execute %v: %w", tmplPaths, err)
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outPath, buf.Bytes(), 0o644)
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
