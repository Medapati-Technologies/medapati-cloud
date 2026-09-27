// Package router wires HTTP routes to controller handlers and applies
// the middleware chain. This is the only place route paths are
// defined -- controllers know their own logic, not their own URLs.
package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/controller"
	"github.com/medapati-cloud/medapati-cloud/services/workflow/internal/middleware"
)

// NewRouter builds the full HTTP handler for the Workflow Service.
func NewRouter(workflowController *controller.WorkflowController, healthController *controller.HealthController) http.Handler {
	r := chi.NewRouter()

	// Order matters: Recovery must wrap everything so a panic in
	// Logging or Correlation is also caught, not just panics in
	// business handlers. Correlation runs before Logging so the
	// correlation ID is already available to log.
	r.Use(middleware.Recovery)
	r.Use(middleware.Correlation)
	r.Use(middleware.Logging)

	// Deliberately outside /api/v1 -- health is an operational
	// endpoint, not a versioned business resource, and orchestrators
	// probing it shouldn't need to know the current API version.
	r.Get("/health", healthController.Health)

	r.Route("/api/v1/workflows", func(wr chi.Router) {
		wr.Post("/", workflowController.Create)
		wr.Get("/", workflowController.List)

		wr.Route("/{id}", func(idr chi.Router) {
			idr.Get("/", workflowController.Get)
			idr.Get("/report", workflowController.Report)
			idr.Put("/", workflowController.Update)
			idr.Delete("/", workflowController.Delete)

			idr.Post("/execute", workflowController.Execute)
			idr.Post("/pause", workflowController.Pause)
			idr.Post("/resume", workflowController.Resume)
			idr.Post("/cancel", workflowController.Cancel)
		})
	})

	return r
}
