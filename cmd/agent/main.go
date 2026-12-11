package main

import (
	"context"
	"crypto/rsa"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/bazueva/metrics/internal/agent"
	"github.com/bazueva/metrics/internal/agent/collector"
	"github.com/bazueva/metrics/internal/buildinfo"
	"github.com/bazueva/metrics/internal/crypto"
	models "github.com/bazueva/metrics/internal/model"
	grpcMetric "github.com/bazueva/metrics/internal/repository/grpc/metric"
	"github.com/bazueva/metrics/internal/repository/metric"
	"go.uber.org/zap"
)

var buildVersion string
var buildDate string
var buildCommit string

type metricSender interface {
	SendBatchMetric(metrics []models.Metrics) error
}

func main() {
	buildinfo.Print(buildVersion, buildDate, buildCommit)

	agentConfig, err := readConfig()
	if err != nil {
		panic(err)
	}

	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	defer logger.Sync()

	metricRepository, err := createMetricRepository(agentConfig, logger)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer stop()

	metricsAgent := agent.NewAgent(
		collector.NewCollector(),
		metricRepository,
		agentConfig.PollInterval,
		agentConfig.ReportInterval,
		agentConfig.RateLimit,
		logger,
	)

	metricsAgent.Run(ctx)
}

func createMetricRepository(
	cfg config,
	logger *zap.Logger,
) (metricSender, error) {
	if cfg.GRPCAddress.Port != 0 {
		return grpcMetric.NewRepository(cfg.GRPCAddress.String())
	}

	var publicKey *rsa.PublicKey

	if cfg.CryptoKey != "" {
		var err error

		publicKey, err = crypto.LoadPublicKey(cfg.CryptoKey)
		if err != nil {
			return nil, err
		}
	}

	return metric.NewRepository(
		fmt.Sprintf("http://%s", cfg.MetricServerAddr.String()),
		cfg.SecretKey,
		logger,
		publicKey,
	)
}
