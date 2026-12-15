package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-crm-be/internal/models"

	"gorm.io/gorm"
)

var validActivityTypes = map[string]bool{
	"call":    true,
	"email":   true,
	"meeting": true,
	"task":    true,
	"note":    true,
}

type ActivityHandler struct {
	DB *gorm.DB
}

func NewActivityHandler(db *gorm.DB) *ActivityHandler {
	return &ActivityHandler{DB: db}
}

type createActivityRequest struct {
	ContactID   *uint      `json:"contact_id"`
	DealID      *uint      `json:"deal_id"`
	Type        string     `json:"type"`
	Subject     string     `json:"subject"`
	Description string     `json:"description"`
	DueAt       *time.Time `json:"due_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type updateActivityRequest struct {
	ContactID   *uint      `json:"contact_id"`
	DealID      *uint      `json:"deal_id"`
	Type        *string    `json:"type"`
	Subject     *string    `json:"subject"`
	Description *string    `json:"description"`
	DueAt       *time.Time `json:"due_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

func isValidActivityType(t string) bool {
	return validActivityTypes[strings.ToLower(strings.TrimSpace(t))]
}

// Create handles POST /api/v1/activities
func (h *ActivityHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createActivityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}

	req.Type = strings.ToLower(strings.TrimSpace(req.Type))
	req.Subject = strings.TrimSpace(req.Subject)
	req.Description = strings.TrimSpace(req.Description)

	details := make(map[string]string)
	if !isValidActivityType(req.Type) {
		details["type"] = "type must be one of: call, email, meeting, task, note"
	}
	if req.Subject == "" {
		details["subject"] = "subject is required"
	}
	if req.ContactID != nil && *req.ContactID == 0 {
		details["contact_id"] = "contact_id must be a positive integer"
	}
	if req.DealID != nil && *req.DealID == 0 {
		details["deal_id"] = "deal_id must be a positive integer"
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}

	ctx := r.Context()
	var activity models.Activity

	err := h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.ContactID != nil {
			var contact models.Contact
			if err := tx.First(&contact, *req.ContactID).Error; err != nil {
				return err
			}
		}
		if req.DealID != nil {
			var deal models.Deal
			if err := tx.First(&deal, *req.DealID).Error; err != nil {
				return err
			}
		}

		activity = models.Activity{
			ContactID:   req.ContactID,
			DealID:      req.DealID,
			Type:        req.Type,
			Subject:     req.Subject,
			Description: req.Description,
			DueAt:       req.DueAt,
			CompletedAt: req.CompletedAt,
		}

		if err := tx.Create(&activity).Error; err != nil {
			return err
		}

		return tx.Preload("Contact").Preload("Deal").First(&activity, activity.ID).Error
	})
	if err != nil {
		handleDBError(w, err, "Activity, Contact, or Deal")
		return
	}

	writeData(w, http.StatusCreated, activity)
}

// List handles GET /api/v1/activities
func (h *ActivityHandler) List(w http.ResponseWriter, r *http.Request) {
	h.listActivities(w, r, nil, nil)
}

// ListByContact handles GET /api/v1/contacts/{id}/activities
func (h *ActivityHandler) ListByContact(w http.ResponseWriter, r *http.Request) {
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

	h.listActivities(w, r, &contactID, nil)
}

// ListByDeal handles GET /api/v1/deals/{id}/activities
func (h *ActivityHandler) ListByDeal(w http.ResponseWriter, r *http.Request) {
	dealID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var deal models.Deal
	if err := h.DB.WithContext(r.Context()).First(&deal, dealID).Error; err != nil {
		handleDBError(w, err, "Deal")
		return
	}

	h.listActivities(w, r, nil, &dealID)
}

func (h *ActivityHandler) listActivities(w http.ResponseWriter, r *http.Request, scopedContactID, scopedDealID *uint) {
	pg, errs := parsePagination(r)
	if len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}

	q := r.URL.Query()
	ctx := r.Context()
	query := h.DB.WithContext(ctx).Model(&models.Activity{})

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

	if scopedDealID != nil {
		query = query.Where("deal_id = ?", *scopedDealID)
	} else if rawDealID := strings.TrimSpace(q.Get("deal_id")); rawDealID != "" {
		did, err := strconv.ParseUint(rawDealID, 10, 64)
		if err != nil || did == 0 {
			writeValidationError(w, map[string]string{"deal_id": "deal_id must be a positive integer"})
			return
		}
		query = query.Where("deal_id = ?", uint(did))
	}

	if actType := strings.ToLower(strings.TrimSpace(q.Get("type"))); actType != "" {
		if !isValidActivityType(actType) {
			writeValidationError(w, map[string]string{"type": "invalid activity type"})
			return
		}
		query = query.Where("LOWER(type) = ?", actType)
	}

	if completedRaw := strings.ToLower(strings.TrimSpace(q.Get("completed"))); completedRaw != "" {
		switch completedRaw {
		case "true", "1":
			query = query.Where("completed_at IS NOT NULL")
		case "false", "0":
			query = query.Where("completed_at IS NULL")
		default:
			writeValidationError(w, map[string]string{"completed": "completed must be true or false"})
			return
		}
	}

	if pg.Search != "" {
		pattern := escapeLike(pg.Search)
		query = query.Where(
			"LOWER(subject) LIKE ? ESCAPE '\\' OR LOWER(description) LIKE ? ESCAPE '\\'",
			pattern, pattern,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		handleDBError(w, err, "Activity")
		return
	}

	var activities []models.Activity
	if err := query.Preload("Contact").
		Preload("Deal").
		Order("created_at DESC, id DESC").
		Limit(pg.Limit).
		Offset(pg.Offset).
		Find(&activities).Error; err != nil {
		handleDBError(w, err, "Activity")
		return
	}

	writePaginated(w, activities, pg.Page, pg.Limit, total)
}

// GetByID handles GET /api/v1/activities/{id}
func (h *ActivityHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var activity models.Activity
	if err := h.DB.WithContext(r.Context()).
		Preload("Contact").
		Preload("Deal").
		First(&activity, id).Error; err != nil {
		handleDBError(w, err, "Activity")
		return
	}

	writeData(w, http.StatusOK, activity)
}

// Update handles PATCH /api/v1/activities/{id}
func (h *ActivityHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var req updateActivityRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}

	details := make(map[string]string)
	updates := make(map[string]any)

	if req.ContactID != nil {
		if *req.ContactID == 0 {
			details["contact_id"] = "contact_id must be a positive integer"
		} else {
			updates["contact_id"] = *req.ContactID
		}
	}
	if req.DealID != nil {
		if *req.DealID == 0 {
			details["deal_id"] = "deal_id must be a positive integer"
		} else {
			updates["deal_id"] = *req.DealID
		}
	}
	if req.Type != nil {
		val := strings.ToLower(strings.TrimSpace(*req.Type))
		if !isValidActivityType(val) {
			details["type"] = "type must be one of: call, email, meeting, task, note"
		} else {
			updates["type"] = val
		}
	}
	if req.Subject != nil {
		val := strings.TrimSpace(*req.Subject)
		if val == "" {
			details["subject"] = "subject cannot be empty"
		} else {
			updates["subject"] = val
		}
	}
	if req.Description != nil {
		updates["description"] = strings.TrimSpace(*req.Description)
	}
	if req.DueAt != nil {
		updates["due_at"] = *req.DueAt
	}
	if req.CompletedAt != nil {
		updates["completed_at"] = *req.CompletedAt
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
	var activity models.Activity

	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&activity, id).Error; err != nil {
			return err
		}
		if req.ContactID != nil {
			var contact models.Contact
			if err := tx.First(&contact, *req.ContactID).Error; err != nil {
				return err
			}
		}
		if req.DealID != nil {
			var deal models.Deal
			if err := tx.First(&deal, *req.DealID).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&activity).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Preload("Contact").Preload("Deal").First(&activity, id).Error
	})
	if err != nil {
		handleDBError(w, err, "Activity, Contact, or Deal")
		return
	}

	writeData(w, http.StatusOK, activity)
}

// Complete handles PATCH /api/v1/activities/{id}/complete
func (h *ActivityHandler) Complete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	now := time.Now().UTC()
	ctx := r.Context()
	var activity models.Activity

	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&activity, id).Error; err != nil {
			return err
		}
		if err := tx.Model(&activity).Update("completed_at", now).Error; err != nil {
			return err
		}
		return tx.Preload("Contact").Preload("Deal").First(&activity, id).Error
	})
	if err != nil {
		handleDBError(w, err, "Activity")
		return
	}

	writeData(w, http.StatusOK, activity)
}

// Delete handles DELETE /api/v1/activities/{id}
func (h *ActivityHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	ctx := r.Context()
	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var activity models.Activity
		if err := tx.First(&activity, id).Error; err != nil {
			return err
		}
		return tx.Delete(&activity).Error
	})
	if err != nil {
		handleDBError(w, err, "Activity")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
