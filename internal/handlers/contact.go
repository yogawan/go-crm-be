package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"go-crm-be/internal/models"

	"gorm.io/gorm"
)

type ContactHandler struct {
	DB *gorm.DB
}

func NewContactHandler(db *gorm.DB) *ContactHandler {
	return &ContactHandler{DB: db}
}

type createContactRequest struct {
	CompanyID *uint  `json:"company_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	JobTitle  string `json:"job_title"`
}

type updateContactRequest struct {
	CompanyID *uint   `json:"company_id"`
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Email     *string `json:"email"`
	Phone     *string `json:"phone"`
	JobTitle  *string `json:"job_title"`
}

// Create handles POST /api/v1/contacts
func (h *ContactHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createContactRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}

	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)
	req.Phone = strings.TrimSpace(req.Phone)
	req.JobTitle = strings.TrimSpace(req.JobTitle)

	details := make(map[string]string)
	if req.FirstName == "" {
		details["first_name"] = "first_name is required"
	}
	if req.LastName == "" {
		details["last_name"] = "last_name is required"
	}
	if !isValidEmail(req.Email) {
		details["email"] = "email must be a valid email address"
	}
	if req.CompanyID != nil && *req.CompanyID == 0 {
		details["company_id"] = "company_id must be a positive integer"
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}

	ctx := r.Context()
	var contact models.Contact

	err := h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if req.CompanyID != nil {
			var company models.Company
			if err := tx.First(&company, *req.CompanyID).Error; err != nil {
				return err
			}
		}

		contact = models.Contact{
			CompanyID: req.CompanyID,
			FirstName: req.FirstName,
			LastName:  req.LastName,
			Email:     req.Email,
			Phone:     req.Phone,
			JobTitle:  req.JobTitle,
		}

		if err := tx.Create(&contact).Error; err != nil {
			return err
		}

		return tx.Preload("Company").First(&contact, contact.ID).Error
	})
	if err != nil {
		handleDBError(w, err, "Company or Contact")
		return
	}

	writeData(w, http.StatusCreated, contact)
}

// List handles GET /api/v1/contacts
func (h *ContactHandler) List(w http.ResponseWriter, r *http.Request) {
	h.listContacts(w, r, nil)
}

// ListByCompany handles GET /api/v1/companies/{id}/contacts
func (h *ContactHandler) ListByCompany(w http.ResponseWriter, r *http.Request) {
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

	h.listContacts(w, r, &companyID)
}

func (h *ContactHandler) listContacts(w http.ResponseWriter, r *http.Request, scopedCompanyID *uint) {
	pg, errs := parsePagination(r)
	if len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}

	ctx := r.Context()
	query := h.DB.WithContext(ctx).Model(&models.Contact{})

	if scopedCompanyID != nil {
		query = query.Where("company_id = ?", *scopedCompanyID)
	} else if rawCompanyID := strings.TrimSpace(r.URL.Query().Get("company_id")); rawCompanyID != "" {
		cid, err := strconv.ParseUint(rawCompanyID, 10, 64)
		if err != nil || cid == 0 {
			writeValidationError(w, map[string]string{"company_id": "company_id must be a positive integer"})
			return
		}
		query = query.Where("company_id = ?", uint(cid))
	}

	if pg.Search != "" {
		pattern := escapeLike(pg.Search)
		query = query.Where(
			"LOWER(first_name) LIKE ? ESCAPE '\\' OR LOWER(last_name) LIKE ? ESCAPE '\\' OR LOWER(email) LIKE ? ESCAPE '\\' OR LOWER(job_title) LIKE ? ESCAPE '\\' OR LOWER(phone) LIKE ? ESCAPE '\\'",
			pattern, pattern, pattern, pattern, pattern,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		handleDBError(w, err, "Contact")
		return
	}

	var contacts []models.Contact
	if err := query.Preload("Company").
		Order("created_at DESC, id DESC").
		Limit(pg.Limit).
		Offset(pg.Offset).
		Find(&contacts).Error; err != nil {
		handleDBError(w, err, "Contact")
		return
	}

	writePaginated(w, contacts, pg.Page, pg.Limit, total)
}

// GetByID handles GET /api/v1/contacts/{id}
func (h *ContactHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var contact models.Contact
	if err := h.DB.WithContext(r.Context()).
		Preload("Company").
		Preload("Deals").
		Preload("Activities").
		First(&contact, id).Error; err != nil {
		handleDBError(w, err, "Contact")
		return
	}

	writeData(w, http.StatusOK, contact)
}

// Update handles PATCH /api/v1/contacts/{id}
func (h *ContactHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var req updateContactRequest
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
	if req.FirstName != nil {
		val := strings.TrimSpace(*req.FirstName)
		if val == "" {
			details["first_name"] = "first_name cannot be empty"
		} else {
			updates["first_name"] = val
		}
	}
	if req.LastName != nil {
		val := strings.TrimSpace(*req.LastName)
		if val == "" {
			details["last_name"] = "last_name cannot be empty"
		} else {
			updates["last_name"] = val
		}
	}
	if req.Email != nil {
		val := strings.TrimSpace(*req.Email)
		if !isValidEmail(val) {
			details["email"] = "email must be a valid email address"
		} else {
			updates["email"] = val
		}
	}
	if req.Phone != nil {
		updates["phone"] = strings.TrimSpace(*req.Phone)
	}
	if req.JobTitle != nil {
		updates["job_title"] = strings.TrimSpace(*req.JobTitle)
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
	var contact models.Contact

	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&contact, id).Error; err != nil {
			return err
		}
		if req.CompanyID != nil {
			var company models.Company
			if err := tx.First(&company, *req.CompanyID).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&contact).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Preload("Company").First(&contact, id).Error
	})
	if err != nil {
		handleDBError(w, err, "Contact or Company")
		return
	}

	writeData(w, http.StatusOK, contact)
}

// Delete handles DELETE /api/v1/contacts/{id}
func (h *ContactHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	ctx := r.Context()
	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var contact models.Contact
		if err := tx.First(&contact, id).Error; err != nil {
			return err
		}
		return tx.Delete(&contact).Error
	})
	if err != nil {
		handleDBError(w, err, "Contact")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
