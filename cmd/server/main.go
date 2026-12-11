package main

import (
	"context"
	"crypto/rsa"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os/signal"
	"syscall"
	"time"

	dbpkg "github.com/bazueva/metrics/db"
	"github.com/bazueva/metrics/internal/buildinfo"
	"github.com/bazueva/metrics/internal/crypto"
	"github.com/bazueva/metrics/internal/handler"
	grpc2 "github.com/bazueva/metrics/internal/handler/grpc"
	"github.com/bazueva/metrics/internal/logger"
	serverMiddleware "github.com/bazueva/metrics/internal/middleware/server"
	grpcMiddleware "github.com/bazueva/metrics/internal/middleware/server/grpc"
	"github.com/bazueva/metrics/internal/notifier"
	"github.com/bazueva/metrics/internal/repository/db/metrics"
	"github.com/bazueva/metrics/internal/repository/file"
	"github.com/bazueva/metrics/internal/storage"
	pb "github.com/bazueva/metrics/proto"
	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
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

	network, err := cfg.TrustedSubnet.Network()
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

	g, ctx := errgroup.WithContext(ctx)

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

	g.Go(func() error {
		return startServer(ctx, cfg, memStorage, db, privateKey, network)
	})

	g.Go(func() error {
		return startGRPCServer(ctx, cfg, memStorage, network)
	})

	if err := g.Wait(); err != nil {
		cfg.logger.Error("Ошибка работы серверов", zap.Error(err))
	}

	// Дожидаемся завершения периодического сохранения.
	<-saverDone

	// Сохраняем метрики после завершения работы HTTP- и gRPC-серверов.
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
	network *net.IPNet,
) error {
	auditNotifier := createNotifier(cfg)
	auditNotifier.Start()
	defer auditNotifier.Stop()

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
		With(serverMiddleware.CheckIP(network)).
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

	return runServer(
		ctx,
		func() error {
			cfg.logger.Info(
				"Сервер запущен",
				zap.String("addr", server.Addr),
			)

			err := server.ListenAndServe()
			if err == http.ErrServerClosed {
				return nil
			}

			return err
		},
		func(ctx context.Context) error {
			cfg.logger.Info("Остановка сервера...")

			if err := server.Shutdown(ctx); err != nil {
				_ = server.Close()
				return fmt.Errorf("ошибка остановки HTTP-сервера: %w", err)
			}

			return nil
		},
	)
}

func startGRPCServer(
	ctx context.Context,
	cfg config,
	memStorage *storage.MemStorage,
	network *net.IPNet,
) error {
	if cfg.GRPCAddress.Port == 0 {
		return nil
	}

	listener, err := net.Listen("tcp", cfg.GRPCAddress.String())
	if err != nil {
		return fmt.Errorf("ошибка открытия порта gRPC: %w", err)
	}
	defer listener.Close()

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcMiddleware.ServerLogger(cfg.logger),
			grpcMiddleware.CheckGRPCIP(network),
		),
	)

	pb.RegisterMetricsServer(server, grpc2.NewGRPCMetrics(memStorage))

	return runServer(
		ctx,
		func() error {
			cfg.logger.Info(
				"gRPC-сервер запущен",
				zap.String("addr", listener.Addr().String()),
			)

			err := server.Serve(listener)
			if err == grpc.ErrServerStopped {
				return nil
			}

			return err
		},
		func(ctx context.Context) error {
			cfg.logger.Info("Остановка gRPC-сервера...")

			stopOnTimeout := context.AfterFunc(ctx, server.Stop)
			defer stopOnTimeout()

			server.GracefulStop()

			return nil
		},
	)
}

func runServer(
	ctx context.Context,
	serve func() error,
	shutdown func(context.Context) error,
) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var g errgroup.Group

	g.Go(func() error {
		defer cancel()

		return serve()
	})

	g.Go(func() error {
		<-ctx.Done()

		shutdownCtx, shutdownCancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)
		defer shutdownCancel()

		return shutdown(shutdownCtx)
	})

	return g.Wait()
}
