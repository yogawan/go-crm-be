// ./internal/routes/routes.go
package routes

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"go-crm-be/docs"
	"go-crm-be/internal/handlers"

	"gorm.io/gorm"
)

// Setup registers all HTTP endpoints (system, API v1, and Scalar docs) and returns the root handler.
func Setup(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()

	// Scalar API Documentation (/docs & /docs/openapi.yaml)
	docs.RegisterRoutes(mux)

	healthHandler := handlers.NewHealthHandler(db)
	companyHandler := handlers.NewCompanyHandler(db)
	contactHandler := handlers.NewContactHandler(db)
	dealHandler := handlers.NewDealHandler(db)
	activityHandler := handlers.NewActivityHandler(db)

	// System endpoints
	mux.HandleFunc("GET /{$}", healthHandler.Root)
	mux.HandleFunc("GET /health", healthHandler.Health)
	mux.HandleFunc("GET /health/database", healthHandler.DatabaseHealth)

	// Companies
	mux.HandleFunc("POST /api/v1/companies", companyHandler.Create)
	mux.HandleFunc("GET /api/v1/companies", companyHandler.List)
	mux.HandleFunc("GET /api/v1/companies/{id}", companyHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/companies/{id}", companyHandler.Update)
	mux.HandleFunc("DELETE /api/v1/companies/{id}", companyHandler.Delete)
	mux.HandleFunc("GET /api/v1/companies/{id}/contacts", contactHandler.ListByCompany)
	mux.HandleFunc("GET /api/v1/companies/{id}/deals", dealHandler.ListByCompany)

	// Contacts
	mux.HandleFunc("POST /api/v1/contacts", contactHandler.Create)
	mux.HandleFunc("GET /api/v1/contacts", contactHandler.List)
	mux.HandleFunc("GET /api/v1/contacts/{id}", contactHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/contacts/{id}", contactHandler.Update)
	mux.HandleFunc("DELETE /api/v1/contacts/{id}", contactHandler.Delete)
	mux.HandleFunc("GET /api/v1/contacts/{id}/deals", dealHandler.ListByContact)
	mux.HandleFunc("GET /api/v1/contacts/{id}/activities", activityHandler.ListByContact)

	// Deals
	mux.HandleFunc("POST /api/v1/deals", dealHandler.Create)
	mux.HandleFunc("GET /api/v1/deals", dealHandler.List)
	mux.HandleFunc("GET /api/v1/deals/{id}", dealHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/deals/{id}", dealHandler.Update)
	mux.HandleFunc("DELETE /api/v1/deals/{id}", dealHandler.Delete)
	mux.HandleFunc("PATCH /api/v1/deals/{id}/stage", dealHandler.UpdateStage)
	mux.HandleFunc("GET /api/v1/deals/{id}/activities", activityHandler.ListByDeal)

	// Activities
	mux.HandleFunc("POST /api/v1/activities", activityHandler.Create)
	mux.HandleFunc("GET /api/v1/activities", activityHandler.List)
	mux.HandleFunc("GET /api/v1/activities/{id}", activityHandler.GetByID)
	mux.HandleFunc("PATCH /api/v1/activities/{id}", activityHandler.Update)
	mux.HandleFunc("DELETE /api/v1/activities/{id}", activityHandler.Delete)
	mux.HandleFunc("PATCH /api/v1/activities/{id}/complete", activityHandler.Complete)

	return recoveryMiddleware(mux)
}

// SetupRouter is an alias for Setup kept for compatibility with existing tests.
func SetupRouter(db *gorm.DB) http.Handler {
	return Setup(db)
}

func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered", "error", rec, "stack", string(debug.Stack()))
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"code":"INTERNAL_ERROR","message":"Internal server error"}}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
