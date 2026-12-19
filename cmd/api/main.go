// Command api — HTTP API wbsite: кабинет продавца и публичное read-API витрины.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"git.k.larek.tech/larek-tech/platform/go/cors"
	"git.k.larek.tech/larek-tech/platform/go/db"
	"git.k.larek.tech/larek-tech/platform/go/dotenv"
	"git.k.larek.tech/larek-tech/platform/go/obs"
	"git.k.larek.tech/larek-tech/platform/go/obs/log"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/auth"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/demo"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/s3"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/gateway/wb"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/httpapi"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/accounts"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/jobs"
	mediarepo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/media"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/overrides"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/reviews"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/tokens"
	mediasvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/media"
	productsvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/products"
	pubsvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/publishing"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/session"
	sitesvc "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/sites"
	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/usecase/syncing"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	_ = dotenv.Load()
	shutdown, err := obs.Init(ctx, obs.Config{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "obs init:", err)
		os.Exit(1)
	}
	defer shutdown(context.Background())

	pdb, err := db.Open(ctx, db.FromEnv("db"))
	if err != nil {
		log.L().Error(ctx, "db open", "err", err)
		os.Exit(1)
	}
	defer pdb.Close()
	closeVault, err := tokens.Init(ctx, pdb)
	if err != nil {
		log.L().Error(ctx, "vault init", "err", err)
		os.Exit(1)
	}
	defer closeVault()

	wbClients := wb.NewFactory(obs.HTTPClient())
	sessions := &session.Service{
		DB: pdb, Repo: accounts.New(pdb), Tokens: tokens.Store{}, Jobs: jobs.New(pdb),
		NewWB: func(token string, sandbox bool) session.WBClient { return wbClients.New(token, sandbox) },
	}
	// Свои картинки: хранилище S3 из окружения; без S3_* загрузка отвечает «недоступна».
	mediaSvc := &mediasvc.Service{Repo: mediarepo.New(pdb)}
	if cfg, ok := s3.FromEnv(); ok {
		mediaSvc.Store = s3.New(cfg, obs.HTTPClient())
	} else {
		log.L().Info(ctx, "S3 не настроен: загрузка картинок недоступна")
	}
	publisher := &pubsvc.Service{Tx: pdb, Repo: publishing.New(pdb), Jobs: jobs.New(pdb)}
	// Демо-магазин /s/demo для кнопки «Посмотреть демо»: создаётся и публикуется здесь,
	// повторный старт ничего не дублирует. Не вышло — API работает, демо отвечает 503.
	demoSeeder := &demo.Seeder{Tx: pdb, Accounts: accounts.New(pdb), Catalog: catalog.New(pdb),
		Overrides: overrides.New(pdb), Reviews: reviews.New(pdb), Publisher: publisher}
	if err := demoSeeder.Ensure(ctx); err != nil {
		log.L().Error(ctx, "demo", "err", err)
	}
	router := httpapi.New(httpapi.Deps{
		Sessions:       sessions,
		Catalog:        catalog.New(pdb),
		Products:       &productsvc.Service{Overrides: overrides.New(pdb), Catalog: catalog.New(pdb)},
		Reviews:        reviews.New(pdb),
		Sites:          &sitesvc.Service{Repo: sites.New(pdb)},
		Publishing:     publisher,
		Jobs:           jobs.New(pdb),
		Sync:           &syncing.Service{Accounts: accounts.New(pdb), Jobs: jobs.New(pdb)},
		Media:          mediaSvc,
		StorefrontBase: envOr("STOREFRONT_BASE", "https://wbsite.larek.tech"),
		AllowedOrigin:  auth.OriginMatcher(os.Getenv("CORS_ORIGINS")),
	})
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           cors.Middleware(obs.Middleware(router, obs.WithReady(pdb.Ping))),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()

	log.L().Info(ctx, "listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.L().Error(ctx, "http server", "err", err)
		os.Exit(1)
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
