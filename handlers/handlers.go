package handlers

import (
	"encoding/json"
	"final/models"
	"final/services"
	"log"
	"net/http"
)

type Handlers struct {
	metricsService *services.MetricsService
	analyticsService *services.AnalyticsService
}

func NewHandlers(
	metricsService *services.MetricsService, 
	analyticsService *services.AnalyticsService,
) *Handlers {
	return &Handlers{
		metricsService: metricsService,
		analyticsService: analyticsService,
	}
}

func (h *Handlers) AddMetric(w http.ResponseWriter, r *http.Request) {
	var metric models.Metric
	if err := json.NewDecoder(r.Body).Decode(&metric); err != nil {
		go log.Println("Cannot decode provided metric")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.metricsService.AddMetric(metric)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(metric); err != nil {
		go log.Println("Cannot encode new metric")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *Handlers) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	var metric models.Metric
	if err := json.NewDecoder(r.Body).Decode(&metric); err != nil {
		go log.Println("Cannot decode provided metric")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var analytics = h.analyticsService.GetAnalytics(metric)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(analytics); err != nil {
		go log.Println("Internal server error when get analytics")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}