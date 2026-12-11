package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/bazueva/metrics/internal/handler/mocks"
	models "github.com/bazueva/metrics/internal/model"
	pb "github.com/bazueva/metrics/proto"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGRPCMetrics_UpdateMetrics(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		request        *pb.UpdateMetricsRequest
		storageMetrics []models.Metrics
		storageErr     error
		want           *pb.UpdateMetricsResponse
		wantCode       codes.Code
	}{
		{
			name: "success",
			request: &pb.UpdateMetricsRequest{
				Metrics: []*pb.Metric{
					{
						Id:    " Alloc ",
						Type:  pb.Metric_GAUGE,
						Value: 12.5,
					},
					{
						Id:    "PollCount",
						Type:  pb.Metric_COUNTER,
						Delta: 10,
					},
				},
			},
			storageMetrics: []models.Metrics{
				{
					ID:    "Alloc",
					MType: models.Gauge,
					Value: new(float64(12.5)),
				},
				{
					ID:    "PollCount",
					MType: models.Counter,
					Delta: new(int64(10)),
				},
			},
			want:     &pb.UpdateMetricsResponse{},
			wantCode: codes.OK,
		},
		{
			name:     "empty batch",
			request:  &pb.UpdateMetricsRequest{},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "empty metric ID",
			request: &pb.UpdateMetricsRequest{
				Metrics: []*pb.Metric{
					{
						Type:  pb.Metric_GAUGE,
						Value: 12.5,
					},
				},
			},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "whitespace metric ID",
			request: &pb.UpdateMetricsRequest{
				Metrics: []*pb.Metric{
					{
						Id:    "   ",
						Type:  pb.Metric_GAUGE,
						Value: 12.5,
					},
				},
			},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "unknown metric type",
			request: &pb.UpdateMetricsRequest{
				Metrics: []*pb.Metric{
					{
						Id:    "Alloc",
						Type:  pb.Metric_GAUGE,
						Value: 12.5,
					},
					{
						Id:   "unknown",
						Type: pb.Metric_MType(100),
					},
				},
			},
			wantCode: codes.InvalidArgument,
		},
		{
			name: "storage error",
			request: &pb.UpdateMetricsRequest{
				Metrics: []*pb.Metric{
					{
						Id:    "Alloc",
						Type:  pb.Metric_GAUGE,
						Value: 12.5,
					},
				},
			},
			storageMetrics: []models.Metrics{
				{
					ID:    "Alloc",
					MType: models.Gauge,
					Value: new(float64(12.5)),
				},
			},
			storageErr: errors.New("storage error"),
			wantCode:   codes.Internal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			storage := mocks.NewMockStorage(t)

			if tt.storageMetrics != nil {
				storage.EXPECT().
					UpdatesMetrics(tt.storageMetrics).
					Return(tt.storageErr)
			}

			h := NewGRPCMetrics(storage)

			response, err := h.UpdateMetrics(context.Background(), tt.request)

			assert.Equal(t, tt.wantCode, status.Code(err))
			assert.Equal(t, tt.want, response)
		})
	}
}
