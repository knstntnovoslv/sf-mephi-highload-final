package main

import (
	"final/handlers"
	"final/middlewares"
	"final/models"
	"final/services"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)


func main() {
	metricsBuffer := models.NewMetricsBuffer()

	metricsService := services.NewMetricsService(metricsBuffer, "localhost:6379")
	analyticsService := services.NewAnalyticsService(metricsBuffer)

	handlers := handlers.NewHandlers(metricsService, analyticsService)

	r := mux.NewRouter()
	r.HandleFunc("/api/metrics", handlers.AddMetric).Methods("POST")
	r.HandleFunc("/api/analytics", handlers.GetAnalytics).Methods("POST")
	r.Handle("/metrics", middlewares.MetricsHandler()).Methods("GET")

	var handler http.Handler = r
	handler = middlewares.MetricsMiddleware(handler)

	log.Println("Сервер запущен на порту :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}