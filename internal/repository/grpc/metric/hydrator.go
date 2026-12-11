package metric

import (
	"fmt"

	models "github.com/bazueva/metrics/internal/model"
	pb "github.com/bazueva/metrics/proto"
)

func hydrateMetricsToProtoRequest(metrics []models.Metrics) (*pb.UpdateMetricsRequest, error) {
	req := &pb.UpdateMetricsRequest{
		Metrics: make([]*pb.Metric, 0, len(metrics)),
	}

	for _, m := range metrics {
		metric := &pb.Metric{
			Id: m.ID,
		}

		switch m.MType {
		case models.Gauge:
			if m.Value == nil {
				return nil, fmt.Errorf("не задано value метрики %s", m.ID)
			}

			metric.Type = pb.Metric_GAUGE
			metric.Value = *m.Value

		case models.Counter:
			if m.Delta == nil {
				return nil, fmt.Errorf("не задано delta метрики %s", m.ID)
			}

			metric.Type = pb.Metric_COUNTER
			metric.Delta = *m.Delta

		default:
			return nil, fmt.Errorf("неизвестный тип метрики: %s", m.MType)
		}

		req.Metrics = append(req.Metrics, metric)
	}

	return req, nil
}
