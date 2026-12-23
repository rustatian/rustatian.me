// Command sitegen builds the static rustatian.me website and can optionally serve it locally.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/rustatian/rustatian.me/internal/ghdata"
	"github.com/rustatian/rustatian.me/internal/httpserver"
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

	staticFiles, err := httpserver.StaticHandler(*outDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sitegen: serve:", err)
		os.Exit(1)
	}
	defer func() { _ = staticFiles.Close() }()

	fmt.Printf("Serving %s on http://%s\n", *outDir, *serveAddr)
	srv := &http.Server{
		Addr:              *serveAddr,
		Handler:           staticFiles,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "sitegen: serve:", err)
		os.Exit(1)
	}
}
