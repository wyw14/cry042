package main

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/wyw14/cry042/internal/application"
	"github.com/wyw14/cry042/internal/config"
	"github.com/wyw14/cry042/internal/domain"
	"github.com/wyw14/cry042/internal/middleware"
	"github.com/wyw14/cry042/internal/repository"
	"github.com/wyw14/cry042/internal/service"
	httptransport "github.com/wyw14/cry042/internal/transport/http"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()
	log, _ := zap.NewProduction()
	defer log.Sync()
	root, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	pool, err := pgxpool.New(root, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database", zap.Error(err))
	}
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	now := time.Now().UTC()
	_ = repo.SaveTemplate(root, domain.Template{ID: "brand", Version: 1, Name: "品牌日更", EditableFields: map[string]bool{"text": true, "image": true}, LockedValues: map[string]string{"footer": "品牌声明"}, Scenes: []string{"daily"}, Published: true, CreatedAt: now})
	_ = repo.SaveAsset(root, domain.Asset{ID: "asset-demo", Name: "演示图", MediaType: "image/png", License: "internal", LicenseExpiresAt: now.AddDate(1, 0, 0), Width: 1920, Height: 1080})
	studio := application.NewStudio(repo, service.Clock{}, &service.IDs{}, service.LocalPackageWriter{Root: cfg.ExportDir})
	router := httptransport.New(studio, func() error {
		ctx, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		return pool.Ping(ctx)
	}, middleware.RequestContext(cfg.Timeout), middleware.Recovery(log))
	server := http.Server{Addr: cfg.Addr, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("serve", zap.Error(err))
		}
	}()
	<-root.Done()
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	_ = server.Shutdown(ctx)
}
