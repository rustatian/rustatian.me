package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/rustatian/rustatian.me/internal/httpserver"
)

func TestNewHandler(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>ok</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	staticFiles, err := httpserver.StaticHandler(dir)
	if err != nil {
		t.Fatalf("StaticHandler: %v", err)
	}
	t.Cleanup(func() { _ = staticFiles.Close() })

	handler := newHandler("https://rustatian.me", staticFiles)
	wantCSP := httpserver.ContentSecurityPolicy()

	tests := []struct {
		name         string
		method       string
		target       string
		host         string
		wantStatus   int
		wantBody     string
		wantLocation string
		wantAllow    string
		wantCSP      string
	}{
		{
			name:       "GET live returns ok",
			method:     http.MethodGet,
			target:     "/live",
			host:       "rustatian.me",
			wantStatus: http.StatusOK,
			wantBody:   "ok\n",
		},
		{
			name:       "HEAD live returns empty body",
			method:     http.MethodHead,
			target:     "/live",
			host:       "rustatian.me",
			wantStatus: http.StatusOK,
			wantBody:   "",
		},
		{
			name:       "live bypasses www redirect",
			method:     http.MethodGet,
			target:     "/live",
			host:       "www.rustatian.me",
			wantStatus: http.StatusOK,
			wantBody:   "ok\n",
		},
		{
			name:       "POST live returns method not allowed",
			method:     http.MethodPost,
			target:     "/live",
			host:       "rustatian.me",
			wantStatus: http.StatusMethodNotAllowed,
			wantAllow:  "GET, HEAD",
		},
		{
			name:         "www non-live path redirects to apex",
			method:       http.MethodGet,
			target:       "/foo?x=1",
			host:         "www.rustatian.me",
			wantStatus:   http.StatusFound,
			wantLocation: "https://rustatian.me/foo?x=1",
		},
		{
			name:       "apex root serves page with strict self CSP",
			method:     http.MethodGet,
			target:     "/",
			host:       "rustatian.me",
			wantStatus: http.StatusOK,
			wantBody:   "<html>ok</html>",
			wantCSP:    wantCSP,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.target, nil)
			req.Host = tt.host
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusMethodNotAllowed && tt.wantStatus != http.StatusFound && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
			if got := rec.Header().Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
			if tt.wantAllow != "" {
				if got := rec.Header().Get("Allow"); got != tt.wantAllow {
					t.Errorf("Allow = %q, want %q", got, tt.wantAllow)
				}
			}
			if tt.wantCSP != "" {
				if got := rec.Header().Get("Content-Security-Policy"); got != tt.wantCSP {
					t.Errorf("Content-Security-Policy = %q, want %q", got, tt.wantCSP)
				}
			}
		})
	}
}
