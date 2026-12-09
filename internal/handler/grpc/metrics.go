package grpc

import (
	"context"
	"strings"

	"github.com/bazueva/metrics/internal/handler"
	models "github.com/bazueva/metrics/internal/model"
	pb "github.com/bazueva/metrics/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCMetrics struct {
	pb.UnimplementedMetricsServer
	storage handler.Storage
}

func NewGRPCMetrics(storage handler.Storage) *GRPCMetrics {
	return &GRPCMetrics{storage: storage}
}

func (h *GRPCMetrics) UpdateMetrics(
	_ context.Context,
	req *pb.UpdateMetricsRequest,
) (*pb.UpdateMetricsResponse, error) {
	batch := req.GetMetrics()
	if len(batch) == 0 {
		return nil, status.Error(codes.InvalidArgument, "метрики не переданы")
	}

	metrics := make([]models.Metrics, 0, len(batch))
	for _, m := range batch {
		id := strings.TrimSpace(m.GetId())
		if id == "" {
			return nil, status.Error(codes.InvalidArgument, "metric id is required")
		}

		metric := models.Metrics{ID: id}
		switch m.GetType() {
		case pb.Metric_GAUGE:
			metric.MType, metric.Value = models.Gauge, new(m.GetValue())
		case pb.Metric_COUNTER:
			metric.MType, metric.Delta = models.Counter, new(m.GetDelta())
		default:
			return nil, status.Error(codes.InvalidArgument, "unknown metric type")
		}
		metrics = append(metrics, metric)
	}

	if err := h.storage.UpdatesMetrics(metrics); err != nil {
		return nil, status.Error(codes.Internal, "failed to save metrics")
	}

	return &pb.UpdateMetricsResponse{}, nil
}
