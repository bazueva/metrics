package metric

import (
	"testing"

	models "github.com/bazueva/metrics/internal/model"
	pb "github.com/bazueva/metrics/proto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHydrateMetricsToProtoRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		metrics []models.Metrics
		want    *pb.UpdateMetricsRequest
		wantErr string
	}{
		{
			name: "success",
			metrics: []models.Metrics{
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
			want: &pb.UpdateMetricsRequest{
				Metrics: []*pb.Metric{
					{
						Id:    "Alloc",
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
		},
		{
			name: "zero metric values",
			metrics: []models.Metrics{
				{
					ID:    "Alloc",
					MType: models.Gauge,
					Value: new(float64(0)),
				},
				{
					ID:    "PollCount",
					MType: models.Counter,
					Delta: new(int64(0)),
				},
			},
			want: &pb.UpdateMetricsRequest{
				Metrics: []*pb.Metric{
					{
						Id:    "Alloc",
						Type:  pb.Metric_GAUGE,
						Value: 0,
					},
					{
						Id:    "PollCount",
						Type:  pb.Metric_COUNTER,
						Delta: 0,
					},
				},
			},
		},
		{
			name: "empty metrics",
			want: &pb.UpdateMetricsRequest{
				Metrics: []*pb.Metric{},
			},
		},
		{
			name: "gauge without value",
			metrics: []models.Metrics{
				{
					ID:    "Alloc",
					MType: models.Gauge,
				},
			},
			wantErr: "не задано value метрики Alloc",
		},
		{
			name: "counter without delta",
			metrics: []models.Metrics{
				{
					ID:    "PollCount",
					MType: models.Counter,
				},
			},
			wantErr: "не задано delta метрики PollCount",
		},
		{
			name: "unknown metric type",
			metrics: []models.Metrics{
				{
					ID:    "Unknown",
					MType: "unknown",
				},
			},
			wantErr: "неизвестный тип метрики: unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := hydrateMetricsToProtoRequest(tt.metrics)

			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				assert.Nil(t, got)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
