// Command server serves the generated static rustatian.me site on Cloud Run.
package main

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rustatian/rustatian.me/internal/httpserver"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{ReplaceAttr: cloudLogAttr})))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	port := cmp.Or(os.Getenv("PORT"), "8080")
	siteDir := cmp.Or(os.Getenv("SITE_DIR"), "/srv/dist")
	publicOrigin := cmp.Or(os.Getenv("PUBLIC_ORIGIN"), "https://rustatian.me")

	staticFiles, err := httpserver.StaticHandler(siteDir)
	if err != nil {
		return err
	}
	defer func() { _ = staticFiles.Close() }()

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Handler:           newHandler(publicOrigin, staticFiles),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpServer.Serve(ln)
	}()
	slog.Info("listening", "addr", ln.Addr().String(), "site_dir", siteDir)

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutErr := httpServer.Shutdown(shutCtx)
		serveErr := <-errCh
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}
		return errors.Join(shutErr, serveErr)
	}
}

func newHandler(publicOrigin string, app http.Handler) http.Handler {
	redirected := httpserver.RedirectWWW(publicOrigin, app)
	mux := http.NewServeMux()
	// Register /live outside RedirectWWW so Cloud Run probes on any Host header succeed.
	mux.HandleFunc("/live", handleLive)
	mux.Handle("/", redirected)
	return mux
}

func handleLive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte("ok\n"))
	}
}

// cloudLogAttr maps Go slog level and message keys to Cloud Logging structured fields.
// See https://cloud.google.com/logging/docs/structured-logging#special-payload-fields.
func cloudLogAttr(_ []string, a slog.Attr) slog.Attr {
	switch a.Key {
	case slog.LevelKey:
		a.Key = "severity"
		if lvl, ok := a.Value.Any().(slog.Level); ok && lvl == slog.LevelWarn {
			a.Value = slog.StringValue("WARNING")
		}
	case slog.MessageKey:
		a.Key = "message"
	}
	return a
}
