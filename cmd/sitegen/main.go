// Command sitegen builds the static rustatian.me website and can optionally serve it locally.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rustatian/rustatian.me/internal/ghdata"
	"github.com/rustatian/rustatian.me/internal/site"
)

func main() {
	outDir := flag.String("out", "dist", "output directory for the generated site")
	publicDir := flag.String("public", "public", "static public directory to copy into the output")
	fetchGitHub := flag.Bool("fetch-github", false, "fetch GitHub profile and contributions using GITHUB_TOKEN")
	serveAddr := flag.String("serve", "", "serve the generated output on this address (for example 0.0.0.0:4173)")
	flag.Parse()

	var snap *ghdata.Snapshot
	if *fetchGitHub {
		client := &http.Client{Timeout: 30 * time.Second}
		var err error
		snap, err = ghdata.Fetch(client, ghdata.DefaultAPI, os.Getenv("GITHUB_TOKEN"))
		if err != nil {
			fmt.Fprintln(os.Stderr, "sitegen: fetch github:", err)
			os.Exit(1)
		}
	}

	if err := site.Build(site.Options{
		OutDir:    *outDir,
		PublicDir: *publicDir,
		Snapshot:  snap,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "sitegen:", err)
		os.Exit(1)
	}

	if *serveAddr == "" {
		return
	}

	fmt.Printf("Serving %s on http://%s\n", *outDir, *serveAddr)
	srv := &http.Server{
		Addr:              *serveAddr,
		Handler:           staticHandler(*outDir),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "sitegen: serve:", err)
		os.Exit(1)
	}
}

// staticHandler mirrors CloudFront's IndexFunction and 404 CustomErrorResponse for local preview.
func staticHandler(dir string) http.Handler {
	fileServer := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := filepath.Clean("/" + r.URL.Path)
		target := filepath.Join(dir, clean)
		if info, err := os.Stat(target); err == nil && info.IsDir() {
			target = filepath.Join(target, "index.html")
		}
		if _, err := os.Stat(target); errors.Is(err, fs.ErrNotExist) && !strings.Contains(filepath.Base(clean), ".") {
			if _, err2 := os.Stat(filepath.Join(dir, clean, "index.html")); err2 == nil {
				fileServer.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			if body, readErr := os.ReadFile(filepath.Join(dir, "404", "index.html")); readErr == nil {
				_, _ = w.Write(body)
			}
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}
