package services

import (
	"final/middlewares"
	"final/models"
	"math"
)

type AnalyticsService struct {
	buffer *models.MetricsBuffer
}

func NewAnalyticsService(buffer *models.MetricsBuffer) *AnalyticsService {

	return &AnalyticsService{
		buffer: buffer,
	}
}

var window = 50

func (a *AnalyticsService) GetAnalytics(currentMetrics models.Metric) *models.Analytics {
	var CPUs = a.buffer.GetCPUs()
	var RPSs = a.buffer.GetRPSs()

	var cpuZScore = getZScore(currentMetrics.CPU, CPUs)
	var cpuRollingAverage = getRollingAverage(CPUs)

	var rpsZScore = getZScore(currentMetrics.RPS, RPSs)
	var rpsRollingAverage = getRollingAverage(RPSs)

	var CPUStatistics = models.NewStatistics(cpuRollingAverage, cpuZScore)
	var rpsStatistics = models.NewStatistics(rpsRollingAverage, rpsZScore)

	isAnomaly := math.Abs(cpuZScore) > 2.0 || math.Abs(rpsZScore) > 2.0

	if isAnomaly {
		middlewares.AnomalyCounter.Inc()
	}

	var analytics = models.NewAnalytics(*CPUStatistics, *rpsStatistics, isAnomaly)
	return analytics
}

func getRollingAverage(values []float64) float64 {
	start := 0
	if len(values) > window {
		start = len(values) - window
	}

	sum := 0.0
	count := 0
	for i := start; i < len(values); i++ {
		sum += values[i]
		count++
	}

	if count == 0 {
		return 0
	}

	return sum / float64(count)
}

func getZScore(currentValue float64, values []float64) float64 {
	start := 0
	if len(values) > window {
		start = len(values) - window
	}

	var sum float64
	count := 0
	for i := start; i < len(values); i++ {
		sum += values[i]
		count++
	}

	if count == 0 {
		return 0
	}

	mean := sum / float64(count)

	var variance float64
	for i := start; i < len(values); i++ {
		diff := values[i] - mean
		variance += diff * diff
	}
	variance /= float64(count)
	stdDev := math.Sqrt(variance)

	if stdDev == 0 {
		return 0
	}

	zScore := (currentValue - mean) / stdDev
	return zScore
}

