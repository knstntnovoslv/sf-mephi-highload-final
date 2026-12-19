package models

import "sync"

type Metric struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	RPS       float64 `json:"rps"`
}

type MetricsBuffer struct {
	mu      sync.RWMutex
	metrics []Metric
}

func NewMetricsBuffer() *MetricsBuffer {
	return &MetricsBuffer{
		metrics: make([]Metric, 0, 0),
	}
}

func (buffer *MetricsBuffer) Add(metric Metric) {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()

	buffer.metrics = append(buffer.metrics, metric)
}

func (buffer *MetricsBuffer) GetCPUs() []float64 {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()

	var cpus = make([]float64, 0 ,0)

	for i := 0; i < len(buffer.metrics); i++ {
		cpus = append(cpus, buffer.metrics[i].CPU)
	}

	return cpus
}

func (buffer *MetricsBuffer) GetRPSs() []float64 {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()

	var rpss = make([]float64, 0 ,0)

	for i := 0; i < len(buffer.metrics); i++ {
		rpss = append(rpss, buffer.metrics[i].RPS)
	}

	return rpss
}