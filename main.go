// Command spareroom runs the SpareRoom control panel.
//
// It is a control plane only: it never sits in the path of a backup or
// restore, so stopping it must never stop backups. See docs/PLAN.md.
package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Sparklysparkspark/SpareRoom/internal/app"
	"github.com/Sparklysparkspark/SpareRoom/internal/htpasswd"
	"github.com/Sparklysparkspark/SpareRoom/internal/store"
	"github.com/Sparklysparkspark/SpareRoom/internal/web"
)

// Built by `npm run build` in ui/. The Dockerfile builds it before this.
//
//go:embed all:ui/build
var uiBuild embed.FS

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	addr := env("SPAREROOM_ADDR", ":8080")
	dataDir := env("SPAREROOM_DATA", "/data")

	site, err := fs.Sub(uiBuild, "ui/build")
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dataDir, "state.json"))
	if err != nil {
		log.Fatalf("reading saved state: %v", err)
	}

	a := &app.App{
		Store:       st,
		Logins:      &htpasswd.File{Path: env("SPAREROOM_HTPASSWD", "/logins/.htpasswd")},
		Incoming:    env("SPAREROOM_INCOMING", "/incoming"),
		BackrestURL: env("BACKREST_URL", "http://host.docker.internal:9898"),
		RestoreDir:  env("SPAREROOM_RESTORE_DIR", "/data/restore-tests"),
		ExtraHosts:  strings.Fields(strings.ToLower(os.Getenv("SPAREROOM_HOSTNAMES"))),
	}

	mux := http.NewServeMux()
	mux.Handle("/", web.Handler(site))
	a.Register(mux)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go a.Run(ctx, 30*time.Minute)
	go func() {
		log.Printf("SpareRoom listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
