package httpserver

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContentSecurityPolicy(t *testing.T) {
	sum := sha256.Sum256([]byte(InlineThemeScript))
	wantHash := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	csp := ContentSecurityPolicy()

	if !strings.Contains(InlineThemeScript, `meta[name="color-scheme"]`) {
		t.Errorf("InlineThemeScript = %q, want substring %q", InlineThemeScript, `meta[name="color-scheme"]`)
	}
	if !strings.Contains(InlineThemeScript, "prefers-color-scheme: dark") {
		t.Errorf("InlineThemeScript = %q, want substring %q", InlineThemeScript, "prefers-color-scheme: dark")
	}

	tests := []struct {
		name      string
		substr    string
		wantMatch bool
	}{
		{name: "contains inline theme hash", substr: wantHash, wantMatch: true},
		{name: "restricts default-src to self", substr: "default-src 'self';", wantMatch: true},
		{name: "restricts fonts to self", substr: "font-src 'self';", wantMatch: true},
		{name: "restricts styles to self", substr: "style-src 'self'", wantMatch: true},
		{name: "blocks frames via frame-src", substr: "frame-src 'none';", wantMatch: true},
		{name: "blocks framing via frame-ancestors", substr: "frame-ancestors 'none';", wantMatch: true},
		{name: "excludes googleapis", substr: "fonts.googleapis.com", wantMatch: false},
		{name: "excludes gstatic", substr: "fonts.gstatic.com", wantMatch: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Contains(csp, tt.substr); got != tt.wantMatch {
				t.Errorf("strings.Contains(%q, %q) = %v, want %v", csp, tt.substr, got, tt.wantMatch)
			}
		})
	}
}

func TestRedirectWWW(t *testing.T) {
	okNext := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("next"))
	})

	tests := []struct {
		name         string
		publicOrigin string
		target       string
		host         string
		wantStatus   int
		wantLocation string
		wantBody     string
	}{
		{
			name:         "redirects www root to apex",
			publicOrigin: "https://rustatian.me",
			target:       "/",
			host:         "www.rustatian.me",
			wantStatus:   http.StatusFound,
			wantLocation: "https://rustatian.me/",
		},
		{
			name:         "preserves path and query string",
			publicOrigin: "https://rustatian.me/",
			target:       "/404/?source=test",
			host:         "www.rustatian.me",
			wantStatus:   http.StatusFound,
			wantLocation: "https://rustatian.me/404/?source=test",
		},
		{
			name:         "strips port and matches host case-insensitively",
			publicOrigin: "https://rustatian.me",
			target:       "/robots.txt?v=1",
			host:         "WWW.RUSTATIAN.ME:443",
			wantStatus:   http.StatusFound,
			wantLocation: "https://rustatian.me/robots.txt?v=1",
		},
		{
			name:         "passes canonical apex host to next handler",
			publicOrigin: "https://rustatian.me",
			target:       "/",
			host:         "rustatian.me",
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		},
		{
			name:         "passes preview host to next handler",
			publicOrigin: "https://rustatian.me",
			target:       "/",
			host:         "rustatian-site-abc.a.run.app",
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		},
		{
			name:         "disables redirect when public origin is empty",
			publicOrigin: "",
			target:       "/",
			host:         "www.rustatian.me",
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		},
		{
			name:         "disables redirect for localhost public origin",
			publicOrigin: "http://localhost:8080",
			target:       "/",
			host:         "www.localhost:8080",
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		},
		{
			name:         "disables redirect for IP public origin",
			publicOrigin: "http://127.0.0.1:8080",
			target:       "/",
			host:         "www.127.0.0.1:8080",
			wantStatus:   http.StatusOK,
			wantBody:     "next",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := RedirectWWW(tt.publicOrigin, okNext)
			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			req.Host = tt.host
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
			if tt.wantBody != "" && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

type staticTestCase struct {
	name              string
	method            string
	path              string
	rangeHeader       string
	wantStatus        int
	wantBody          string
	wantLocation      string
	wantCache         string
	wantCSP           string
	wantAllow         string
	wantContentLength string
	wantContentRange  string
	wantContentType   string
	wantContentDisp   string
	wantSiteHeaders   bool
	wantPDFHeaders    bool
}

func newTestStaticHandler(t *testing.T) *StaticFiles {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"index.html":       "<html>home</html>",
		"about/index.html": "<html>about</html>",
		"404/index.html":   "<html>custom-404</html>",
		"blog/make-it-faster-the-correct-way/index.html": "<html>blog-post</html>",
		"resume.pdf":                      "%PDF-1.4\n%%EOF\n",
		"feed.xml":                        "<rss version=\"2.0\"/>",
		"robots.txt":                      "User-agent: *\n",
		"assets/site-deadbeef.css":        "body{}",
		"assets/openmono-kinky-400.woff2": "wOF2data",
		"sub.dir/nested/index.html":       "<html>nested</html>",
	} {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	handler, err := StaticHandler(dir)
	if err != nil {
		t.Fatalf("StaticHandler(%q): %v", dir, err)
	}
	t.Cleanup(func() { _ = handler.Close() })
	return handler
}

func runStaticCases(t *testing.T, handler http.Handler, tests []staticTestCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.rangeHeader != "" {
				req.Header.Set("Range", tt.rangeHeader)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusMethodNotAllowed && tt.wantStatus != http.StatusRequestedRangeNotSatisfiable && tt.wantStatus != http.StatusMovedPermanently && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
			if got := rec.Header().Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
			if got := rec.Header().Get("Cache-Control"); got != tt.wantCache {
				t.Errorf("Cache-Control = %q, want %q", got, tt.wantCache)
			}
			if got := rec.Header().Get("Content-Security-Policy"); got != tt.wantCSP {
				t.Errorf("Content-Security-Policy = %q, want %q", got, tt.wantCSP)
			}
			if tt.wantContentDisp != "" {
				if got := rec.Header().Get("Content-Disposition"); got != tt.wantContentDisp {
					t.Errorf("Content-Disposition = %q, want %q", got, tt.wantContentDisp)
				}
			}
			if tt.wantContentType != "" {
				if got := rec.Header().Get("Content-Type"); !strings.Contains(got, tt.wantContentType) {
					t.Errorf("Content-Type = %q, want substring %q", got, tt.wantContentType)
				}
			}
			if tt.wantAllow != "" {
				if got := rec.Header().Get("Allow"); got != tt.wantAllow {
					t.Errorf("Allow = %q, want %q", got, tt.wantAllow)
				}
			}
			if tt.wantContentRange != "" {
				if got := rec.Header().Get("Content-Range"); got != tt.wantContentRange {
					t.Errorf("Content-Range = %q, want %q", got, tt.wantContentRange)
				}
			}
			if tt.wantContentLength != "" {
				if got := rec.Header().Get("Content-Length"); got != tt.wantContentLength {
					t.Errorf("Content-Length = %q, want %q", got, tt.wantContentLength)
				}
			}
			if tt.wantPDFHeaders {
				if got := rec.Header().Get("X-Frame-Options"); got != "" {
					t.Errorf("X-Frame-Options = %q, want empty", got)
				}
				for header, want := range map[string]string{
					"Strict-Transport-Security":    "max-age=31536000; includeSubDomains; preload",
					"X-Content-Type-Options":       "nosniff",
					"Referrer-Policy":              "strict-origin-when-cross-origin",
					"Cross-Origin-Resource-Policy": "same-origin",
				} {
					if got := rec.Header().Get(header); got != want {
						t.Errorf("%s = %q, want %q", header, got, want)
					}
				}
			}
			if tt.wantSiteHeaders {
				for header, want := range map[string]string{
					"Strict-Transport-Security":    "max-age=31536000; includeSubDomains; preload",
					"X-Content-Type-Options":       "nosniff",
					"X-Frame-Options":              "DENY",
					"Referrer-Policy":              "strict-origin-when-cross-origin",
					"Permissions-Policy":           "geolocation=(), microphone=(), camera=()",
					"Cross-Origin-Opener-Policy":   "same-origin",
					"Cross-Origin-Resource-Policy": "same-origin",
				} {
					if got := rec.Header().Get(header); got != want {
						t.Errorf("%s = %q, want %q", header, got, want)
					}
				}
			}
		})
	}
}

func TestStaticHandler(t *testing.T) {
	handler := newTestStaticHandler(t)
	wantCSP := ContentSecurityPolicy()

	runStaticCases(t, handler, []staticTestCase{
		{
			name:            "serves index page on root",
			method:          http.MethodGet,
			path:            "/",
			wantStatus:      http.StatusOK,
			wantBody:        "<html>home</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:            "serves directory page without trailing slash",
			method:          http.MethodGet,
			path:            "/404",
			wantStatus:      http.StatusOK,
			wantBody:        "<html>custom-404</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:            "serves directory page with trailing slash",
			method:          http.MethodGet,
			path:            "/404/",
			wantStatus:      http.StatusOK,
			wantBody:        "<html>custom-404</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:            "serves about page without trailing slash",
			method:          http.MethodGet,
			path:            "/about",
			wantStatus:      http.StatusOK,
			wantBody:        "<html>about</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:            "serves about page with trailing slash",
			method:          http.MethodGet,
			path:            "/about/",
			wantStatus:      http.StatusOK,
			wantBody:        "<html>about</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:            "serves blog article page without trailing slash",
			method:          http.MethodGet,
			path:            "/blog/make-it-faster-the-correct-way",
			wantStatus:      http.StatusOK,
			wantBody:        "<html>blog-post</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:            "serves blog article page with trailing slash",
			method:          http.MethodGet,
			path:            "/blog/make-it-faster-the-correct-way/",
			wantStatus:      http.StatusOK,
			wantBody:        "<html>blog-post</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:            "returns custom 404 for missing blog post",
			method:          http.MethodGet,
			path:            "/blog/missing/",
			wantStatus:      http.StatusNotFound,
			wantBody:        "<html>custom-404</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:            "serves RSS feed with XML Content-Type and site headers",
			method:          http.MethodGet,
			path:            "/feed.xml",
			wantStatus:      http.StatusOK,
			wantBody:        "<rss version=\"2.0\"/>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantContentType: "xml",
			wantSiteHeaders: true,
		},
		{
			name:            "supports HEAD on RSS feed with XML Content-Type",
			method:          http.MethodHead,
			path:            "/feed.xml",
			wantStatus:      http.StatusOK,
			wantBody:        "",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantContentType: "xml",
			wantSiteHeaders: true,
		},
		{
			name:            "serves nested page under dot-containing parent dir",
			method:          http.MethodGet,
			path:            "/sub.dir/nested",
			wantStatus:      http.StatusOK,
			wantBody:        "<html>nested</html>",
			wantCache:       "public, max-age=0, must-revalidate",
			wantCSP:         wantCSP,
			wantSiteHeaders: true,
		},
		{
			name:       "serves hashed css asset with immutable cache",
			method:     http.MethodGet,
			path:       "/assets/site-deadbeef.css",
			wantStatus: http.StatusOK,
			wantBody:   "body{}",
			wantCache:  "public, max-age=31536000, immutable",
		},
		{
			name:       "serves hashed woff2 font with immutable cache",
			method:     http.MethodGet,
			path:       "/assets/openmono-kinky-400.woff2",
			wantStatus: http.StatusOK,
			wantBody:   "wOF2data",
			wantCache:  "public, max-age=31536000, immutable",
		},
		{
			name:        "supports partial Range request on asset",
			method:      http.MethodGet,
			path:        "/assets/site-deadbeef.css",
			rangeHeader: "bytes=0-3",
			wantStatus:  http.StatusPartialContent,
			wantBody:    "body",
			wantCache:   "public, max-age=31536000, immutable",
		},
		{
			name:             "strips immutable cache on invalid Range",
			method:           http.MethodGet,
			path:             "/assets/site-deadbeef.css",
			rangeHeader:      "bytes=9999-",
			wantStatus:       http.StatusRequestedRangeNotSatisfiable,
			wantCache:        "",
			wantContentRange: "bytes */6",
		},
		{
			name:              "serves custom 404 page on missing route",
			method:            http.MethodGet,
			path:              "/missing",
			wantStatus:        http.StatusNotFound,
			wantBody:          "<html>custom-404</html>",
			wantCache:         "public, max-age=0, must-revalidate",
			wantCSP:           wantCSP,
			wantContentLength: "23",
			wantSiteHeaders:   true,
		},
		{
			name:              "does not mark missing asset immutable",
			method:            http.MethodGet,
			path:              "/assets/missing.js",
			wantStatus:        http.StatusNotFound,
			wantBody:          "<html>custom-404</html>",
			wantCache:         "public, max-age=0, must-revalidate",
			wantCSP:           wantCSP,
			wantContentLength: "23",
		},
		{
			name:       "rejects path traversal outside root",
			method:     http.MethodGet,
			path:       "/../../etc/passwd",
			wantStatus: http.StatusNotFound,
			wantBody:   "<html>custom-404</html>",
			wantCache:  "public, max-age=0, must-revalidate",
			wantCSP:    wantCSP,
		},
		{
			name:       "supports HEAD on pages",
			method:     http.MethodHead,
			path:       "/robots.txt",
			wantStatus: http.StatusOK,
			wantBody:   "",
			wantCache:  "public, max-age=0, must-revalidate",
			wantCSP:    wantCSP,
		},
		{
			name:              "supports HEAD on custom 404",
			method:            http.MethodHead,
			path:              "/missing",
			wantStatus:        http.StatusNotFound,
			wantBody:          "",
			wantCache:         "public, max-age=0, must-revalidate",
			wantCSP:           wantCSP,
			wantContentLength: "23",
		},
		{
			name:       "rejects POST with method not allowed",
			method:     http.MethodPost,
			path:       "/",
			wantStatus: http.StatusMethodNotAllowed,
			wantAllow:  "GET, HEAD",
		},
	})
}

func TestStaticHandlerBlogRedirect(t *testing.T) {
	handler := newTestStaticHandler(t)
	runStaticCases(t, handler, []staticTestCase{
		{
			name:         "redirects GET /blog to root",
			method:       http.MethodGet,
			path:         "/blog",
			wantStatus:   http.StatusMovedPermanently,
			wantLocation: "/",
		},
		{
			name:         "redirects HEAD /blog to root",
			method:       http.MethodHead,
			path:         "/blog",
			wantStatus:   http.StatusMovedPermanently,
			wantLocation: "/",
		},
		{
			name:         "redirects GET /blog/ to root",
			method:       http.MethodGet,
			path:         "/blog/",
			wantStatus:   http.StatusMovedPermanently,
			wantLocation: "/",
		},
		{
			name:         "redirects HEAD /blog/ to root",
			method:       http.MethodHead,
			path:         "/blog/",
			wantStatus:   http.StatusMovedPermanently,
			wantLocation: "/",
		},
		{
			name:         "redirects GET /blog/ preserving query string",
			method:       http.MethodGet,
			path:         "/blog/?utm=1",
			wantStatus:   http.StatusMovedPermanently,
			wantLocation: "/?utm=1",
		},
		{
			name:       "rejects POST /blog/ with method not allowed",
			method:     http.MethodPost,
			path:       "/blog/",
			wantStatus: http.StatusMethodNotAllowed,
			wantAllow:  "GET, HEAD",
		},
	})
}

func TestStaticHandlerPDF(t *testing.T) {
	handler := newTestStaticHandler(t)
	wantCSP := ContentSecurityPolicy()
	runStaticCases(t, handler, []staticTestCase{
		{
			name:            "serves resume PDF inline without HTML CSP or X-Frame-Options",
			method:          http.MethodGet,
			path:            "/resume.pdf",
			wantStatus:      http.StatusOK,
			wantBody:        "%PDF-1.4\n%%EOF\n",
			wantCache:       "public, max-age=0, must-revalidate",
			wantContentType: "application/pdf",
			wantContentDisp: `inline; filename="valery-piashchynski-resume.pdf"`,
			wantPDFHeaders:  true,
		},
		{
			name:            "supports HEAD on resume PDF",
			method:          http.MethodHead,
			path:            "/resume.pdf",
			wantStatus:      http.StatusOK,
			wantBody:        "",
			wantCache:       "public, max-age=0, must-revalidate",
			wantContentType: "application/pdf",
			wantContentDisp: `inline; filename="valery-piashchynski-resume.pdf"`,
			wantPDFHeaders:  true,
		},
		{
			name:              "returns custom 404 for resume PDF with trailing slash",
			method:            http.MethodGet,
			path:              "/resume.pdf/",
			wantStatus:        http.StatusNotFound,
			wantBody:          "<html>custom-404</html>",
			wantCache:         "public, max-age=0, must-revalidate",
			wantCSP:           wantCSP,
			wantContentLength: "23",
			wantSiteHeaders:   true,
		},
	})
}

func TestStaticHandlerErrorsAndFallback(t *testing.T) {
	if _, err := StaticHandler(filepath.Join(t.TempDir(), "does-not-exist")); err == nil {
		t.Fatal("StaticHandler returned nil error for missing directory")
	}

	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "leak.txt")); err != nil {
		t.Fatal(err)
	}

	handler, err := StaticHandler(dir)
	if err != nil {
		t.Fatalf("StaticHandler(%q): %v", dir, err)
	}
	t.Cleanup(func() { _ = handler.Close() })

	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "GET missing falls back when custom 404 page is absent",
			method:     http.MethodGet,
			target:     "/missing",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		},
		{
			name:       "HEAD missing returns empty body when custom 404 page is absent",
			method:     http.MethodHead,
			target:     "/missing",
			wantStatus: http.StatusNotFound,
			wantBody:   "",
		},
		{
			name:       "symlink pointing outside root is rejected with 404",
			method:     http.MethodGet,
			target:     "/leak.txt",
			wantStatus: http.StatusNotFound,
			wantBody:   "404 page not found\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, nil))
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}
