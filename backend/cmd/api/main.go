// Command api arranca el backend de Conciliación Claro.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"conciliacion-claro/backend/internal/api"
	"conciliacion-claro/backend/internal/auth"
	"conciliacion-claro/backend/internal/bancos"
	"conciliacion-claro/backend/internal/cargas"
	"conciliacion-claro/backend/internal/cierre"
	"conciliacion-claro/backend/internal/conciliacion"
	"conciliacion-claro/backend/internal/config"
	"conciliacion-claro/backend/internal/db"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(cfg.MigracionURL); err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	router := api.NewRouter(api.Deps{
		DB: pool,
		Auth: &auth.Handler{
			Store:        auth.PGStore{Pool: pool},
			Audit:        pool,
			CookieSegura: cfg.CookieSegura,
			LimitePorIP:  auth.NewLimiter(20, 15*time.Minute),
		},
		Bancos:       bancos.Handler{Store: bancos.Store{Pool: pool}},
		Cargas:       cargas.Handler{Store: cargas.Store{Pool: pool, Dir: cfg.CargasDir}},
		Conciliacion: conciliacion.Handler{Store: conciliacion.Store{Pool: pool}},
		Cierre:       cierre.Handler{Store: cierre.Store{Pool: pool}},
		Origenes:     cfg.Origenes,
		Proxies:      cfg.Proxies,
	})

	srv := &http.Server{
		Addr:              cfg.Host + ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("backend escuchando en %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
