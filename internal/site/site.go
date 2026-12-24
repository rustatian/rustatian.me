// Package site generates the static HTML, PDF resume, hashed assets, RSS feed, and sitemap for rustatian.me.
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
	"time"

	"github.com/rustatian/rustatian.me/internal/blog"
	"github.com/rustatian/rustatian.me/internal/httpserver"
	"github.com/rustatian/rustatian.me/internal/profile"
	"github.com/rustatian/rustatian.me/internal/resume"
)

//go:embed templates/*.html assets/* assets/fonts/*.woff2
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

// Options configures static site generation.
type Options struct {
	OutDir    string
	PublicDir string
	Now       time.Time
}

// AssetPaths stores content-hashed public URLs for generated static assets.
type AssetPaths struct {
	CSS         string
	JS          string
	Favicon     string
	PreloadFont string
}

type pageData struct {
	Title              string
	Description        string
	Canonical          string
	OGType             string
	OGURL              string
	PublishedTime      string
	OGImage            string
	NoIndex            bool
	NavSection         string
	ShellClass         string
	ThemeScript        template.JS
	Assets             AssetPaths
	Year               int
	Profile            profile.Info
	EnterpriseTimeline []profile.TimelineEntry
	OSSTimeline        []profile.TimelineEntry
	Certifications     []profile.Certification
	SkillGroups        []profile.SkillGroup
	Socials            []profile.SocialItem
	Posts              []blog.Post
	Post               *blog.Post
}

// Build renders /, /about/, /blog/<slug>/, /404/, resume.pdf, feed.xml, sitemap.xml, hashed assets, and copies public/.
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

	fontCSS, preloadFont, err := buildFontCSS(assetsDir)
	if err != nil {
		return err
	}
	baseCSS, err := embedded.ReadFile("assets/site.css")
	if err != nil {
		return fmt.Errorf("read embedded assets/site.css: %w", err)
	}
	cssRaw := append([]byte(fontCSS), baseCSS...)
	cssPath, err := writeHashedBytes(cssRaw, "site", ".css", assetsDir)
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

	pdfBytes, err := resume.GeneratePDF(resume.DefaultData())
	if err != nil {
		return fmt.Errorf("generate resume PDF: %w", err)
	}
	if err := os.WriteFile(filepath.Join(opts.OutDir, "resume.pdf"), pdfBytes, 0o644); err != nil {
		return fmt.Errorf("write resume.pdf: %w", err)
	}

	var entTimeline, ossTimeline []profile.TimelineEntry
	for _, entry := range profile.Timeline {
		if entry.Kind == "oss" {
			ossTimeline = append(ossTimeline, entry)
			continue
		}
		entTimeline = append(entTimeline, entry)
	}

	base := pageData{
		OGImage:            profile.SiteURL + profile.OGImagePath,
		OGType:             "website",
		ShellClass:         "shell-narrow",
		ThemeScript:        template.JS(httpserver.InlineThemeScript),
		Assets: AssetPaths{
			CSS:         cssPath,
			JS:          jsPath,
			Favicon:     favPath,
			PreloadFont: preloadFont,
		},
		Year:               now.Year(),
		Profile:            profile.Profile,
		EnterpriseTimeline: entTimeline,
		OSSTimeline:        ossTimeline,
		Certifications:     profile.Certifications,
		SkillGroups:        profile.SkillGroups,
		Socials:            profile.Socials,
	}

	homeData := base
	homeData.Title = fmt.Sprintf("%s (%s) - Writing", profile.Profile.Name, profile.Profile.Handle)
	homeData.Description = blogDescription
	homeData.Canonical = profile.SiteURL + "/"
	homeData.OGURL = homeData.Canonical
	homeData.NavSection = "writing"
	homeData.Posts = posts
	if err := renderPage([]string{"templates/base.html", "templates/blog_index.html"}, homeData, filepath.Join(opts.OutDir, "index.html")); err != nil {
		return err
	}

	aboutData := base
	aboutData.Title = fmt.Sprintf("About - %s (%s)", profile.Profile.Name, profile.Profile.Handle)
	aboutData.Description = profile.Profile.Bio
	aboutData.Canonical = profile.SiteURL + "/about/"
	aboutData.OGURL = aboutData.Canonical
	aboutData.NavSection = "about"
	aboutData.ShellClass = "shell-wide"
	if err := renderPage([]string{"templates/base.html", "templates/about.html"}, aboutData, filepath.Join(opts.OutDir, "about", "index.html")); err != nil {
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
		postData.NavSection = "writing"
		postData.Post = p
		outPath := filepath.Join(opts.OutDir, "blog", p.Slug, "index.html")
		if err := renderPage([]string{"templates/base.html", "templates/blog_post.html"}, postData, outPath); err != nil {
			return err
		}
	}

	notFoundData := base
	notFoundData.Title = fmt.Sprintf("404 - %s", profile.Profile.Handle)
	notFoundData.Description = "This URL does not match any page on rustatian.me."
	notFoundData.NoIndex = true
	if err := renderPage([]string{"templates/base.html", "templates/404.html"}, notFoundData, filepath.Join(opts.OutDir, "404", "index.html")); err != nil {
		return err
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
		sitemapURL{Loc: profile.SiteURL + "/about/"},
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
	tmpl, err := template.New(filepath.Base(tmplPaths[0])).ParseFS(embedded, tmplPaths...)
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
