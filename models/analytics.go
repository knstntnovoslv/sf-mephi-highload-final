package models

import (

)

type Statistics struct {
	RollingAverage float64 `json:"rolling_average"`
	ZScore         float64 `json:"z_score"`
}

type Analytics struct {
	CPU Statistics `json:"cpu"`
	RPS Statistics `json:"rps"`
	IsAnomaly bool
}

func NewAnalytics(cpu Statistics, rps Statistics, anomaly bool) *Analytics {
	return &Analytics{
		CPU: cpu,
		RPS: rps,
		IsAnomaly: anomaly,
	}
}

func NewStatistics(RollingAverage float64, ZScore float64) *Statistics {
	return &Statistics{
		RollingAverage: RollingAverage,
		ZScore: ZScore,
	}
}