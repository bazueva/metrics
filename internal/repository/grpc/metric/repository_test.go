package metric

import (
	"context"
	"errors"
	"testing"

	models "github.com/bazueva/metrics/internal/model"
	pb "github.com/bazueva/metrics/proto"
	"github.com/bazueva/metrics/proto/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"
)

func TestNewRepository(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		addr    string
		wantErr string
	}{
		{
			name: "success",
			addr: "127.0.0.1:3200",
		},
		{
			name: "address resolution is not required",
			addr: "unavailable.invalid:3200",
		},
		{
			name:    "empty address",
			wantErr: "не указан адрес gRPC-сервера",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, err := NewRepository(tt.addr)

			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				assert.Nil(t, repo)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, repo)
			require.NotNil(t, repo.conn)

			t.Cleanup(func() {
				assert.NoError(t, repo.conn.Close())
			})

			assert.Equal(t, tt.addr, repo.addr)
			assert.NotNil(t, repo.client)
		})
	}
}

func TestRepository_SendBatchMetric(t *testing.T) {
	t.Parallel()

	addr := "127.0.0.1:3200"
	realIP := "127.0.0.1"

	metrics := []models.Metrics{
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
	}

	request := &pb.UpdateMetricsRequest{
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
	}

	ctxMatcher := mock.MatchedBy(func(ctx context.Context) bool {
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			return false
		}

		ips := md.Get("x-real-ip")
		return len(ips) == 1 && ips[0] == realIP
	})

	tests := []struct {
		name      string
		addr      string
		metrics   []models.Metrics
		request   *pb.UpdateMetricsRequest
		clientErr error
		wantErr   string
	}{
		{
			name:    "success",
			addr:    addr,
			metrics: metrics,
			request: request,
		},
		{
			name:    "local IP detection error",
			addr:    "127.0.0.1",
			metrics: metrics,
			wantErr: "не удалось определить локальный IP агента",
		},
		{
			name: "hydrate error",
			addr: addr,
			metrics: []models.Metrics{
				{
					ID:    "Alloc",
					MType: models.Gauge,
				},
			},
			wantErr: "не задано value метрики Alloc",
		},
		{
			name:      "client error",
			addr:      addr,
			metrics:   metrics,
			request:   request,
			clientErr: errors.New("grpc error"),
			wantErr:   "grpc error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := mocks.NewMockMetricsClient(t)

			if tt.request != nil {
				client.EXPECT().
					UpdateMetrics(ctxMatcher, tt.request).
					Return(nil, tt.clientErr)
			}

			repo := &repository{
				addr:   tt.addr,
				client: client,
			}

			err := repo.SendBatchMetric(tt.metrics)

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
		})
	}
}
