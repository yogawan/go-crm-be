package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-crm-be/internal/models"
	"go-crm-be/internal/routes"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestServer(t *testing.T) (http.Handler, *gorm.DB) {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite db: %v", err)
	}

	if err := db.AutoMigrate(
		&models.Company{},
		&models.Contact{},
		&models.Deal{},
		&models.Activity{},
	); err != nil {
		t.Fatalf("failed to migrate test models: %v", err)
	}

	return routes.SetupRouter(db), db
}

func performRequest(router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	var reqBody *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reqBody = bytes.NewReader(b)
	} else {
		reqBody = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCompanyCRUDAndValidation(t *testing.T) {
	router, _ := setupTestServer(t)

	// 1. Create company
	createPayload := map[string]any{
		"name":     "Acme Corp",
		"industry": "Technology",
		"website":  "https://acme.example.com",
		"phone":    "+1-555-0100",
		"email":    "hello@acme.example.com",
		"address":  "100 Market St",
	}
	res := performRequest(router, http.MethodPost, "/api/v1/companies", createPayload)
	if res.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", res.Code, res.Body.String())
	}

	var created struct {
		Data models.Company `json:"data"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode create response: %v", err)
	}
	if created.Data.ID == 0 || created.Data.Name != "Acme Corp" {
		t.Fatalf("unexpected created company: %+v", created.Data)
	}

	// 2. Get companies
	res = performRequest(router, http.MethodGet, "/api/v1/companies", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", res.Code)
	}

	// 3. Get company by ID
	res = performRequest(router, http.MethodGet, fmt.Sprintf("/api/v1/companies/%d", created.Data.ID), nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", res.Code)
	}

	// 4. Update company
	updatePayload := map[string]any{
		"industry": "Enterprise Software",
		"phone":    "+1-555-0199",
	}
	res = performRequest(router, http.MethodPatch, fmt.Sprintf("/api/v1/companies/%d", created.Data.ID), updatePayload)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on update, got %d: %s", res.Code, res.Body.String())
	}

	var updated struct {
		Data models.Company `json:"data"`
	}
	_ = json.Unmarshal(res.Body.Bytes(), &updated)
	if updated.Data.Industry != "Enterprise Software" || updated.Data.Name != "Acme Corp" {
		t.Fatalf("expected partial update to preserve name and update industry, got %+v", updated.Data)
	}

	// 5. Delete company
	res = performRequest(router, http.MethodDelete, fmt.Sprintf("/api/v1/companies/%d", created.Data.ID), nil)
	if res.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content, got %d", res.Code)
	}

	// 6. Resource not found after delete
	res = performRequest(router, http.MethodGet, fmt.Sprintf("/api/v1/companies/%d", created.Data.ID), nil)
	if res.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found after delete, got %d", res.Code)
	}
}

func TestInvalidRequestValidationAndNotFound(t *testing.T) {
	router, _ := setupTestServer(t)

	// Missing required name and invalid email/website
	res := performRequest(router, http.MethodPost, "/api/v1/companies", map[string]any{
		"name":    "",
		"email":   "not-an-email",
		"website": "ftp://invalid",
	})
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request, got %d: %s", res.Code, res.Body.String())
	}

	// Invalid path ID
	res = performRequest(router, http.MethodGet, "/api/v1/companies/abc", nil)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for non-numeric id, got %d", res.Code)
	}

	// Non-existent resource ID
	res = performRequest(router, http.MethodGet, "/api/v1/companies/99999", nil)
	if res.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found, got %d", res.Code)
	}
}

func TestCompaniesPaginationAndSearch(t *testing.T) {
	router, db := setupTestServer(t)

	for i := 1; i <= 15; i++ {
		db.Create(&models.Company{
			Name:     fmt.Sprintf("Company %02d", i),
			Industry: "Logistics",
		})
	}

	res := performRequest(router, http.MethodGet, "/api/v1/companies?page=2&limit=5&search=Company", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", res.Code, res.Body.String())
	}

	var paged struct {
		Data []models.Company `json:"data"`
		Meta struct {
			Page       int   `json:"page"`
			Limit      int   `json:"limit"`
			Total      int64 `json:"total"`
			TotalPages int   `json:"total_pages"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &paged); err != nil {
		t.Fatalf("failed to unmarshal paginated response: %v", err)
	}

	if len(paged.Data) != 5 {
		t.Fatalf("expected 5 items on page 2, got %d", len(paged.Data))
	}
	if paged.Meta.Page != 2 || paged.Meta.Limit != 5 || paged.Meta.Total != 15 || paged.Meta.TotalPages != 3 {
		t.Fatalf("unexpected pagination meta: %+v", paged.Meta)
	}
}

func TestRelationshipsDealsStagesAndActivities(t *testing.T) {
	router, _ := setupTestServer(t)

	// Create Company
	compRes := performRequest(router, http.MethodPost, "/api/v1/companies", map[string]any{"name": "Globex"})
	var compWrap struct{ Data models.Company }
	_ = json.Unmarshal(compRes.Body.Bytes(), &compWrap)

	// Create Contact under Company
	contRes := performRequest(router, http.MethodPost, "/api/v1/contacts", map[string]any{
		"company_id": compWrap.Data.ID,
		"first_name": "Hank",
		"last_name":  "Scorpio",
		"email":      "hank@globex.example.com",
	})
	if contRes.Code != http.StatusCreated {
		t.Fatalf("expected 201 for contact, got %d", contRes.Code)
	}
	var contWrap struct{ Data models.Contact }
	_ = json.Unmarshal(contRes.Body.Bytes(), &contWrap)

	// Create Deal
	dealRes := performRequest(router, http.MethodPost, "/api/v1/deals", map[string]any{
		"company_id": compWrap.Data.ID,
		"contact_id": contWrap.Data.ID,
		"title":      "Annual Platform License",
		"value":      25000,
		"currency":   "USD",
		"stage":      "qualified",
	})
	if dealRes.Code != http.StatusCreated {
		t.Fatalf("expected 201 for deal, got %d", dealRes.Code)
	}
	var dealWrap struct{ Data models.Deal }
	_ = json.Unmarshal(dealRes.Body.Bytes(), &dealWrap)

	// Update Deal Stage
	stageRes := performRequest(router, http.MethodPatch, fmt.Sprintf("/api/v1/deals/%d/stage", dealWrap.Data.ID), map[string]any{
		"stage": "proposal",
	})
	if stageRes.Code != http.StatusOK {
		t.Fatalf("expected 200 on deal stage update, got %d", stageRes.Code)
	}

	// Create & Complete Activity
	actRes := performRequest(router, http.MethodPost, "/api/v1/activities", map[string]any{
		"contact_id": contWrap.Data.ID,
		"deal_id":    dealWrap.Data.ID,
		"type":       "call",
		"subject":    "Discovery Call",
	})
	if actRes.Code != http.StatusCreated {
		t.Fatalf("expected 201 for activity, got %d", actRes.Code)
	}
	var actWrap struct{ Data models.Activity }
	_ = json.Unmarshal(actRes.Body.Bytes(), &actWrap)

	compActRes := performRequest(router, http.MethodPatch, fmt.Sprintf("/api/v1/activities/%d/complete", actWrap.Data.ID), nil)
	if compActRes.Code != http.StatusOK {
		t.Fatalf("expected 200 on activity complete, got %d", compActRes.Code)
	}

	// Check Database Health endpoint
	healthRes := performRequest(router, http.MethodGet, "/health/database", nil)
	if healthRes.Code != http.StatusOK {
		t.Fatalf("expected 200 on /health/database, got %d", healthRes.Code)
	}
}
