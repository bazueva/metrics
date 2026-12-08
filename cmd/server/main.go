package main

import (
	"context"
	"crypto/rsa"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os/signal"
	"syscall"
	"time"

	dbpkg "github.com/bazueva/metrics/db"
	"github.com/bazueva/metrics/internal/buildinfo"
	"github.com/bazueva/metrics/internal/crypto"
	"github.com/bazueva/metrics/internal/handler"
	"github.com/bazueva/metrics/internal/logger"
	serverMiddleware "github.com/bazueva/metrics/internal/middleware/server"
	"github.com/bazueva/metrics/internal/notifier"
	"github.com/bazueva/metrics/internal/repository/db/metrics"
	"github.com/bazueva/metrics/internal/repository/file"
	"github.com/bazueva/metrics/internal/storage"
	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
)

var buildVersion string
var buildDate string
var buildCommit string

func main() {
	buildinfo.Print(buildVersion, buildDate, buildCommit)

	cfg, err := readConfig()
	if err != nil {
		panic(err)
	}

	cfg.logger, err = zap.NewProduction()
	if err != nil {
		panic(err)
	}

	defer cfg.logger.Sync()

	if cfg.PprofPort > 0 {
		go func() {
			if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.PprofPort), nil); err != nil {
				cfg.logger.Error("Ошибка pprof сервера", zap.Error(err))
			}
		}()
	}

	db, err := sql.Open("pgx", cfg.DatabaseDSN)
	if err != nil {
		panic(err)
	}
	db.SetMaxIdleConns(20)
	defer db.Close()

	if cfg.DatabaseDSN != "" {
		if err := dbpkg.RunMigrations(db); err != nil {
			log.Fatal("Migration failed:", err)
		}
	}

	var memStorageRepository storage.Repository
	switch {
	case cfg.DatabaseDSN != "":
		memStorageRepository = metrics.NewRepository(db, cfg.logger)
	case cfg.FileStoragePath != "":
		memStorageRepository = file.NewRepository(cfg.FileStoragePath)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer stop()

	memStorage := storage.NewMemStorage(
		memStorageRepository,
		cfg.LoadMetricsFromFile,
		cfg.logger,
		cfg.StoreInterval,
	)
	saverDone := memStorage.RunSaver(ctx)

	var privateKey *rsa.PrivateKey

	if cfg.CryptoKey != "" {
		privateKey, err = crypto.LoadPrivateKey(cfg.CryptoKey)
		if err != nil {
			log.Fatal(err)
		}
	}

	startServer(ctx, cfg, memStorage, db, privateKey)

	// Дожидаемся завершения периодического сохранения.
	<-saverDone

	// Сохраняем метрики после завершения HTTP-запросов.
	if err = memStorage.Save(); err != nil {
		cfg.logger.Error("Ошибка финального сохранения метрик", zap.Error(err))
	}

	cfg.logger.Info("Программа завершена")
}

func createNotifier(cfg config) *notifier.Notifier {
	subscribers := make([]notifier.Subscriber, 0, 2)

	if cfg.AuditFile != "" {
		subscribers = append(
			subscribers,
			notifier.NewFileSubscriber(cfg.AuditFile),
		)
	}

	if cfg.AuditURL != "" {
		subscribers = append(
			subscribers,
			notifier.NewHTTPSubscriber(cfg.AuditURL, cfg.logger),
		)
	}

	auditNotifier := notifier.NewNotifier(subscribers, cfg.logger)

	return auditNotifier
}

func startServer(
	ctx context.Context,
	cfg config,
	memStorage *storage.MemStorage,
	db *sql.DB,
	privateKey *rsa.PrivateKey,
) {
	auditNotifier := createNotifier(cfg)
	auditNotifier.Start()

	httpHandler := handler.NewHandler(memStorage, cfg.logger, db, auditNotifier)

	router := chi.NewRouter()
	router.Use(logger.ServerLogger(cfg.logger))

	var requestMiddlewares chi.Middlewares
	if privateKey != nil {
		requestMiddlewares = append(requestMiddlewares, serverMiddleware.DecryptRequest(privateKey))
	}
	requestMiddlewares = append(requestMiddlewares,
		serverMiddleware.UnpackGzip(cfg.logger),
		serverMiddleware.ResponseGzip(),
	)
	if cfg.SecretKey != "" {
		requestMiddlewares = append(requestMiddlewares, serverMiddleware.CheckSignData(cfg.SecretKey, cfg.logger))
	}

	updates := router.
		With(serverMiddleware.CheckIP(cfg.TrustedSubnet.Network)).
		With(requestMiddlewares...)
	updates.Post("/update/{metricType}/{metricName}/{metricValue}", httpHandler.UpdateHandler)
	updates.Post("/update", httpHandler.UpdateMetricHandler)
	updates.Post("/update/", httpHandler.UpdateMetricHandler)
	updates.Post("/updates/", httpHandler.UpdatesMetricHandler)

	reads := router.With(requestMiddlewares...)
	reads.Get("/value/{metricType}/{metricName}", httpHandler.GetMetricHandler)
	reads.Get("/", httpHandler.GetAllMetricsHandler)
	reads.Post("/value/", httpHandler.ValueMetricHandler)
	reads.Get("/ping", httpHandler.PingHandler)

	server := &http.Server{
		Addr:    cfg.ServerAddr.String(),
		Handler: router,
	}

	go func() {
		cfg.logger.Info("Сервер запущен", zap.String("addr", cfg.ServerAddr.String()))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			cfg.logger.Error("Ошибка сервера", zap.Error(err))
		}
	}()

	<-ctx.Done()
	cfg.logger.Info("Остановка сервера...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		cfg.logger.Error("Ошибка остановки сервера", zap.Error(err))
	}

	auditNotifier.Stop()
}
