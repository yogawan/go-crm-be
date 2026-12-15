package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-crm-be/internal/models"

	"gorm.io/gorm"
)

var validDealStages = map[string]bool{
	"lead":        true,
	"qualified":   true,
	"proposal":    true,
	"negotiation": true,
	"closed_won":  true,
	"closed_lost": true,
}

type DealHandler struct {
	DB *gorm.DB
}

func NewDealHandler(db *gorm.DB) *DealHandler {
	return &DealHandler{DB: db}
}

type createDealRequest struct {
	CompanyID         *uint      `json:"company_id"`
	ContactID         *uint      `json:"contact_id"`
	Title             string     `json:"title"`
	Value             float64    `json:"value"`
	Currency          string     `json:"currency"`
	Stage             string     `json:"stage"`
	ExpectedCloseDate *time.Time `json:"expected_close_date"`
}

type updateDealRequest struct {
	CompanyID         *uint      `json:"company_id"`
	ContactID         *uint      `json:"contact_id"`
	Title             *string    `json:"title"`
	Value             *float64   `json:"value"`
	Currency          *string    `json:"currency"`
	Stage             *string    `json:"stage"`
	ExpectedCloseDate *time.Time `json:"expected_close_date"`
}

type updateDealStageRequest struct {
	Stage string `json:"stage"`
}

func isValidStage(stage string) bool {
	return validDealStages[strings.ToLower(strings.TrimSpace(stage))]
}

// Create handles POST /api/v1/deals
func (h *DealHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createDealRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))
	if req.Currency == "" {
		req.Currency = "USD"
	}
	req.Stage = strings.ToLower(strings.TrimSpace(req.Stage))
	if req.Stage == "" {
		req.Stage = "lead"
	}

	details := make(map[string]string)
	if req.CompanyID == nil || *req.CompanyID == 0 {
		details["company_id"] = "company_id is required and must be a positive integer"
	}
	if req.Title == "" {
		details["title"] = "title is required"
	}
	if req.Value < 0 {
		details["value"] = "value cannot be negative"
	}
	if len(req.Currency) != 3 {
		details["currency"] = "currency must be a 3-letter ISO code"
	}
	if !isValidStage(req.Stage) {
		details["stage"] = "stage must be one of: lead, qualified, proposal, negotiation, closed_won, closed_lost"
	}
	if req.ContactID != nil && *req.ContactID == 0 {
		details["contact_id"] = "contact_id must be a positive integer"
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}

	ctx := r.Context()
	var deal models.Deal

	err := h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var company models.Company
		if err := tx.First(&company, *req.CompanyID).Error; err != nil {
			return err
		}
		if req.ContactID != nil {
			var contact models.Contact
			if err := tx.First(&contact, *req.ContactID).Error; err != nil {
				return err
			}
		}

		deal = models.Deal{
			CompanyID:         *req.CompanyID,
			ContactID:         req.ContactID,
			Title:             req.Title,
			Value:             req.Value,
			Currency:          req.Currency,
			Stage:             req.Stage,
			ExpectedCloseDate: req.ExpectedCloseDate,
		}

		if err := tx.Create(&deal).Error; err != nil {
			return err
		}

		return tx.Preload("Company").Preload("Contact").First(&deal, deal.ID).Error
	})
	if err != nil {
		handleDBError(w, err, "Deal, Company, or Contact")
		return
	}

	writeData(w, http.StatusCreated, deal)
}

// List handles GET /api/v1/deals
func (h *DealHandler) List(w http.ResponseWriter, r *http.Request) {
	h.listDeals(w, r, nil, nil)
}

// ListByCompany handles GET /api/v1/companies/{id}/deals
func (h *DealHandler) ListByCompany(w http.ResponseWriter, r *http.Request) {
	companyID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var company models.Company
	if err := h.DB.WithContext(r.Context()).First(&company, companyID).Error; err != nil {
		handleDBError(w, err, "Company")
		return
	}

	h.listDeals(w, r, &companyID, nil)
}

// ListByContact handles GET /api/v1/contacts/{id}/deals
func (h *DealHandler) ListByContact(w http.ResponseWriter, r *http.Request) {
	contactID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var contact models.Contact
	if err := h.DB.WithContext(r.Context()).First(&contact, contactID).Error; err != nil {
		handleDBError(w, err, "Contact")
		return
	}

	h.listDeals(w, r, nil, &contactID)
}

func (h *DealHandler) listDeals(w http.ResponseWriter, r *http.Request, scopedCompanyID, scopedContactID *uint) {
	pg, errs := parsePagination(r)
	if len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}

	q := r.URL.Query()
	ctx := r.Context()
	query := h.DB.WithContext(ctx).Model(&models.Deal{})

	if scopedCompanyID != nil {
		query = query.Where("company_id = ?", *scopedCompanyID)
	} else if rawCompanyID := strings.TrimSpace(q.Get("company_id")); rawCompanyID != "" {
		cid, err := strconv.ParseUint(rawCompanyID, 10, 64)
		if err != nil || cid == 0 {
			writeValidationError(w, map[string]string{"company_id": "company_id must be a positive integer"})
			return
		}
		query = query.Where("company_id = ?", uint(cid))
	}

	if scopedContactID != nil {
		query = query.Where("contact_id = ?", *scopedContactID)
	} else if rawContactID := strings.TrimSpace(q.Get("contact_id")); rawContactID != "" {
		cid, err := strconv.ParseUint(rawContactID, 10, 64)
		if err != nil || cid == 0 {
			writeValidationError(w, map[string]string{"contact_id": "contact_id must be a positive integer"})
			return
		}
		query = query.Where("contact_id = ?", uint(cid))
	}

	if stage := strings.ToLower(strings.TrimSpace(q.Get("stage"))); stage != "" {
		if !isValidStage(stage) {
			writeValidationError(w, map[string]string{"stage": "invalid deal stage"})
			return
		}
		query = query.Where("LOWER(stage) = ?", stage)
	}

	if minValRaw := strings.TrimSpace(q.Get("min_value")); minValRaw != "" {
		minVal, err := strconv.ParseFloat(minValRaw, 64)
		if err != nil {
			writeValidationError(w, map[string]string{"min_value": "min_value must be a number"})
			return
		}
		query = query.Where("value >= ?", minVal)
	}

	if maxValRaw := strings.TrimSpace(q.Get("max_value")); maxValRaw != "" {
		maxVal, err := strconv.ParseFloat(maxValRaw, 64)
		if err != nil {
			writeValidationError(w, map[string]string{"max_value": "max_value must be a number"})
			return
		}
		query = query.Where("value <= ?", maxVal)
	}

	if pg.Search != "" {
		pattern := escapeLike(pg.Search)
		query = query.Where("LOWER(title) LIKE ? ESCAPE '\\'", pattern)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		handleDBError(w, err, "Deal")
		return
	}

	var deals []models.Deal
	if err := query.Preload("Company").
		Preload("Contact").
		Order("created_at DESC, id DESC").
		Limit(pg.Limit).
		Offset(pg.Offset).
		Find(&deals).Error; err != nil {
		handleDBError(w, err, "Deal")
		return
	}

	writePaginated(w, deals, pg.Page, pg.Limit, total)
}

// GetByID handles GET /api/v1/deals/{id}
func (h *DealHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var deal models.Deal
	if err := h.DB.WithContext(r.Context()).
		Preload("Company").
		Preload("Contact").
		Preload("Activities").
		First(&deal, id).Error; err != nil {
		handleDBError(w, err, "Deal")
		return
	}

	writeData(w, http.StatusOK, deal)
}

// Update handles PATCH /api/v1/deals/{id}
func (h *DealHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var req updateDealRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}

	details := make(map[string]string)
	updates := make(map[string]any)

	if req.CompanyID != nil {
		if *req.CompanyID == 0 {
			details["company_id"] = "company_id must be a positive integer"
		} else {
			updates["company_id"] = *req.CompanyID
		}
	}
	if req.ContactID != nil {
		if *req.ContactID == 0 {
			details["contact_id"] = "contact_id must be a positive integer"
		} else {
			updates["contact_id"] = *req.ContactID
		}
	}
	if req.Title != nil {
		val := strings.TrimSpace(*req.Title)
		if val == "" {
			details["title"] = "title cannot be empty"
		} else {
			updates["title"] = val
		}
	}
	if req.Value != nil {
		if *req.Value < 0 {
			details["value"] = "value cannot be negative"
		} else {
			updates["value"] = *req.Value
		}
	}
	if req.Currency != nil {
		val := strings.ToUpper(strings.TrimSpace(*req.Currency))
		if len(val) != 3 {
			details["currency"] = "currency must be a 3-letter ISO code"
		} else {
			updates["currency"] = val
		}
	}
	if req.Stage != nil {
		val := strings.ToLower(strings.TrimSpace(*req.Stage))
		if !isValidStage(val) {
			details["stage"] = "stage must be one of: lead, qualified, proposal, negotiation, closed_won, closed_lost"
		} else {
			updates["stage"] = val
		}
	}
	if req.ExpectedCloseDate != nil {
		updates["expected_close_date"] = *req.ExpectedCloseDate
	}

	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}
	if len(updates) == 0 {
		writeError(w, http.StatusBadRequest, "EMPTY_UPDATE", "At least one updatable field must be provided", nil)
		return
	}

	ctx := r.Context()
	var deal models.Deal

	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&deal, id).Error; err != nil {
			return err
		}
		if req.CompanyID != nil {
			var company models.Company
			if err := tx.First(&company, *req.CompanyID).Error; err != nil {
				return err
			}
		}
		if req.ContactID != nil {
			var contact models.Contact
			if err := tx.First(&contact, *req.ContactID).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&deal).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Preload("Company").Preload("Contact").First(&deal, id).Error
	})
	if err != nil {
		handleDBError(w, err, "Deal, Company, or Contact")
		return
	}

	writeData(w, http.StatusOK, deal)
}

// UpdateStage handles PATCH /api/v1/deals/{id}/stage
func (h *DealHandler) UpdateStage(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var req updateDealStageRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}

	stage := strings.ToLower(strings.TrimSpace(req.Stage))
	if !isValidStage(stage) {
		writeValidationError(w, map[string]string{
			"stage": "stage must be one of: lead, qualified, proposal, negotiation, closed_won, closed_lost",
		})
		return
	}

	ctx := r.Context()
	var deal models.Deal

	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&deal, id).Error; err != nil {
			return err
		}
		previousStage := deal.Stage
		if err := tx.Model(&deal).Update("stage", stage).Error; err != nil {
			return err
		}

		if previousStage != stage {
			now := time.Now().UTC()
			auditActivity := models.Activity{
				ContactID:   deal.ContactID,
				DealID:      &deal.ID,
				Type:        "note",
				Subject:     fmt.Sprintf("Deal stage changed from %s to %s", previousStage, stage),
				Description: fmt.Sprintf("Automated stage transition log: %s -> %s", previousStage, stage),
				CompletedAt: &now,
			}
			if err := tx.Create(&auditActivity).Error; err != nil {
				return err
			}
		}

		return tx.Preload("Company").Preload("Contact").First(&deal, id).Error
	})
	if err != nil {
		handleDBError(w, err, "Deal")
		return
	}

	writeData(w, http.StatusOK, deal)
}

// Delete handles DELETE /api/v1/deals/{id}
func (h *DealHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	ctx := r.Context()
	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var deal models.Deal
		if err := tx.First(&deal, id).Error; err != nil {
			return err
		}
		return tx.Delete(&deal).Error
	})
	if err != nil {
		handleDBError(w, err, "Deal")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
