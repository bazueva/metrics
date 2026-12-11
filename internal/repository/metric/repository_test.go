package metric

import (
	"net/http"
	"net/http/httptest"
	"testing"

	models "github.com/bazueva/metrics/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewRepository(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		addr    string
		wantErr bool
	}{
		{
			name: "success",
			addr: "http://localhost:8080",
		},
		{
			name: "address resolution is not required",
			addr: "http://unavailable.invalid:8080",
		},
		{
			name:    "empty address",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo, err := NewRepository(
				tt.addr,
				"secret",
				zap.NewNop(),
				nil,
			)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, repo)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, repo)

			assert.Equal(t, tt.addr, repo.addr)
			assert.Equal(t, "secret", repo.secretKey)
			assert.NotNil(t, repo.client)
			assert.Nil(t, repo.publicKey)
		})
	}
}

func TestRepository_SendBatchMetric(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/updates/", r.URL.Path)
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
				assert.Equal(t, "gzip", r.Header.Get("Content-Encoding"))
				assert.Equal(t, "127.0.0.1", r.Header.Get("X-Real-IP"))

				w.WriteHeader(http.StatusOK)
			},
		))
		defer server.Close()

		repo, err := NewRepository(
			server.URL,
			"",
			zap.NewNop(),
			nil,
		)
		require.NoError(t, err)

		err = repo.SendBatchMetric([]models.Metrics{
			{
				ID:    "Alloc",
				MType: models.Gauge,
				Value: new(10.5),
			},
		})

		require.NoError(t, err)
	})

	t.Run("local IP detection error", func(t *testing.T) {
		t.Parallel()

		repo, err := NewRepository(
			"http://[invalid",
			"",
			zap.NewNop(),
			nil,
		)
		require.NoError(t, err)

		err = repo.SendBatchMetric([]models.Metrics{
			{
				ID:    "Alloc",
				MType: models.Gauge,
				Value: new(10.5),
			},
		})

		require.EqualError(t, err,
			"не удалось определить локальный IP агента: parse \"http://[invalid\": missing ']' in host",
		)
	})

	t.Run("unexpected response status", func(t *testing.T) {
		t.Parallel()

		server := httptest.NewServer(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusForbidden)
			},
		))
		defer server.Close()

		repo, err := NewRepository(
			server.URL,
			"",
			zap.NewNop(),
			nil,
		)
		require.NoError(t, err)

		err = repo.SendBatchMetric([]models.Metrics{
			{
				ID:    "Alloc",
				MType: models.Gauge,
				Value: new(10.5),
			},
		})

		require.EqualError(t, err,
			"ошибка отправки метрик: статус - 403, ответ - ",
		)
	})
}
