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
	"syscall"
	"time"

	"github.com/Sparklysparkspark/SpareRoom/internal/web"
)

// Built by `npm run build` in ui/. The Dockerfile builds it before this.
//
//go:embed all:ui/build
var uiBuild embed.FS

func main() {
	addr := os.Getenv("SPAREROOM_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	site, err := fs.Sub(uiBuild, "ui/build")
	if err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           web.Handler(site),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
