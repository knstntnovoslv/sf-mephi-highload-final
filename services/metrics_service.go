package services

import (
	"context"
	"encoding/json"
	"final/models"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type MetricsService struct {
	redis  *redis.Client
	buffer *models.MetricsBuffer
	ctx context.Context
}

func NewMetricsService(buffer *models.MetricsBuffer, addr string) *MetricsService {
	ctx := context.Background()

	return &MetricsService{
		buffer: buffer,
		redis: redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: "",
			DB:       0,
		}),
		ctx: ctx,
	}
}

func (s *MetricsService) AddMetric(metric models.Metric) {
	s.buffer.Add(metric)
	key := fmt.Sprintf("metric:%d", metric.Timestamp)
	data, _ := json.Marshal(metric)
	s.redis.Set(s.ctx, key, data, 5*time.Minute)
}