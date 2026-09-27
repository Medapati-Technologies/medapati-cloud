package routes

import (
	"net/http"

	impacthealth "impact/handler"
	"impact/internal/handlers"
	"impact/repository"
)

func RegisterRoutes(handler *handlers.ImpactHandler, impactRepository *repository.ImpactRepository) {
	http.HandleFunc("/health", impacthealth.HealthHandler)
	http.HandleFunc("/api/v1/impact/analyze", impacthealth.AnalyzeImpactHandlerWithRepository(impactRepository))
	http.HandleFunc("/api/v1/impact/", impacthealth.GetImpactHandlerWithRepository(impactRepository))

	http.HandleFunc("/impact", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handler.CreateImpact(w, r)
		case http.MethodGet:
			handler.GetAllImpacts(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	http.HandleFunc("/impact/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetImpact(w, r)
		case http.MethodDelete:
			handler.DeleteImpact(w, r)
		default:
			http.NotFound(w, r)
		}
	})
}
