package docs_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-crm-be/docs"
)

func TestScalarDocsEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	docs.RegisterRoutes(mux)

	tests := []struct {
		name        string
		path        string
		wantStatus  int
		wantType    string
		wantContain string
	}{
		{
			name:        "Scalar UI root",
			path:        "/docs",
			wantStatus:  http.StatusOK,
			wantType:    "text/html",
			wantContain: "@scalar/api-reference",
		},
		{
			name:        "Scalar UI trailing slash",
			path:        "/docs/",
			wantStatus:  http.StatusOK,
			wantType:    "text/html",
			wantContain: "Go CRM API Documentation",
		},
		{
			name:        "OpenAPI YAML specification",
			path:        "/docs/openapi.yaml",
			wantStatus:  http.StatusOK,
			wantType:    "application/yaml",
			wantContain: "/api/v1/companies",
		},
		{
			name:        "Introduction markdown",
			path:        "/docs/introduction.md",
			wantStatus:  http.StatusOK,
			wantType:    "text/markdown",
			wantContain: "Go CRM Backend API",
		},
		{
			name:        "Scalar JS config",
			path:        "/docs/app.js",
			wantStatus:  http.StatusOK,
			wantType:    "application/javascript",
			wantContain: "/docs/openapi.yaml",
		},
		{
			name:        "Scalar CSS",
			path:        "/docs/app.css",
			wantStatus:  http.StatusOK,
			wantType:    "text/css",
			wantContain: "--scalar-font",
		},
		{
			name:       "Unknown docs asset",
			path:       "/docs/unknown.txt",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}
			if tc.wantType != "" && !strings.Contains(rec.Header().Get("Content-Type"), tc.wantType) {
				t.Fatalf("expected Content-Type containing %q, got %q", tc.wantType, rec.Header().Get("Content-Type"))
			}
			if tc.wantContain != "" && !strings.Contains(rec.Body.String(), tc.wantContain) {
				t.Fatalf("expected body to contain %q", tc.wantContain)
			}
		})
	}
}
