package metric

import (
	"context"
	"fmt"
	"time"

	"github.com/bazueva/metrics/internal/helpers"
	models "github.com/bazueva/metrics/internal/model"
	pb "github.com/bazueva/metrics/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type repository struct {
	addr   string
	conn   *grpc.ClientConn
	client pb.MetricsClient
}

func NewRepository(addr string) (*repository, error) {
	if addr == "" {
		return nil, fmt.Errorf("не указан адрес gRPC-сервера")
	}

	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &repository{
		addr:   addr,
		conn:   conn,
		client: pb.NewMetricsClient(conn),
	}, nil
}

func (r *repository) SendBatchMetric(metrics []models.Metrics) error {
	ip, err := helpers.LocalIPForServer(r.addr)
	if err != nil {
		return fmt.Errorf("не удалось определить локальный IP агента: %w", err)
	}

	req, err := hydrateMetricsToProtoRequest(metrics)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	ctx = metadata.AppendToOutgoingContext(
		ctx,
		"x-real-ip",
		ip.String(),
	)

	_, err = r.client.UpdateMetrics(ctx, req)

	return err
}
