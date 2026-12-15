package handlers

import (
	"net/http"
	"strings"

	"go-crm-be/internal/models"

	"gorm.io/gorm"
)

type CompanyHandler struct {
	DB *gorm.DB
}

func NewCompanyHandler(db *gorm.DB) *CompanyHandler {
	return &CompanyHandler{DB: db}
}

type createCompanyRequest struct {
	Name     string `json:"name"`
	Industry string `json:"industry"`
	Website  string `json:"website"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Address  string `json:"address"`
}

type updateCompanyRequest struct {
	Name     *string `json:"name"`
	Industry *string `json:"industry"`
	Website  *string `json:"website"`
	Phone    *string `json:"phone"`
	Email    *string `json:"email"`
	Address  *string `json:"address"`
}

// Create handles POST /api/v1/companies
func (h *CompanyHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createCompanyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Industry = strings.TrimSpace(req.Industry)
	req.Website = strings.TrimSpace(req.Website)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.TrimSpace(req.Email)
	req.Address = strings.TrimSpace(req.Address)

	details := make(map[string]string)
	if req.Name == "" {
		details["name"] = "name is required"
	}
	if !isValidEmail(req.Email) {
		details["email"] = "email must be a valid email address"
	}
	if !isValidURL(req.Website) {
		details["website"] = "website must be a valid http or https URL"
	}
	if len(details) > 0 {
		writeValidationError(w, details)
		return
	}

	company := models.Company{
		Name:     req.Name,
		Industry: req.Industry,
		Website:  req.Website,
		Phone:    req.Phone,
		Email:    req.Email,
		Address:  req.Address,
	}

	if err := h.DB.WithContext(r.Context()).Create(&company).Error; err != nil {
		handleDBError(w, err, "Company")
		return
	}

	writeData(w, http.StatusCreated, company)
}

// List handles GET /api/v1/companies
func (h *CompanyHandler) List(w http.ResponseWriter, r *http.Request) {
	pg, errs := parsePagination(r)
	if len(errs) > 0 {
		writeValidationError(w, errs)
		return
	}

	ctx := r.Context()
	query := h.DB.WithContext(ctx).Model(&models.Company{})

	if pg.Search != "" {
		pattern := escapeLike(pg.Search)
		query = query.Where(
			"LOWER(name) LIKE ? ESCAPE '\\' OR LOWER(industry) LIKE ? ESCAPE '\\' OR LOWER(email) LIKE ? ESCAPE '\\' OR LOWER(website) LIKE ? ESCAPE '\\'",
			pattern, pattern, pattern, pattern,
		)
	}

	if industry := strings.TrimSpace(r.URL.Query().Get("industry")); industry != "" {
		query = query.Where("LOWER(industry) = ?", strings.ToLower(industry))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		handleDBError(w, err, "Company")
		return
	}

	var companies []models.Company
	if err := query.Order("created_at DESC, id DESC").
		Limit(pg.Limit).
		Offset(pg.Offset).
		Find(&companies).Error; err != nil {
		handleDBError(w, err, "Company")
		return
	}

	writePaginated(w, companies, pg.Page, pg.Limit, total)
}

// GetByID handles GET /api/v1/companies/{id}
func (h *CompanyHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var company models.Company
	if err := h.DB.WithContext(r.Context()).
		Preload("Contacts").
		Preload("Deals").
		First(&company, id).Error; err != nil {
		handleDBError(w, err, "Company")
		return
	}

	writeData(w, http.StatusOK, company)
}

// Update handles PATCH /api/v1/companies/{id}
func (h *CompanyHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	var req updateCompanyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error(), nil)
		return
	}

	details := make(map[string]string)
	updates := make(map[string]any)

	if req.Name != nil {
		val := strings.TrimSpace(*req.Name)
		if val == "" {
			details["name"] = "name cannot be empty"
		} else {
			updates["name"] = val
		}
	}
	if req.Industry != nil {
		updates["industry"] = strings.TrimSpace(*req.Industry)
	}
	if req.Website != nil {
		val := strings.TrimSpace(*req.Website)
		if !isValidURL(val) {
			details["website"] = "website must be a valid http or https URL"
		} else {
			updates["website"] = val
		}
	}
	if req.Phone != nil {
		updates["phone"] = strings.TrimSpace(*req.Phone)
	}
	if req.Email != nil {
		val := strings.TrimSpace(*req.Email)
		if !isValidEmail(val) {
			details["email"] = "email must be a valid email address"
		} else {
			updates["email"] = val
		}
	}
	if req.Address != nil {
		updates["address"] = strings.TrimSpace(*req.Address)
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
	var company models.Company
	if err := h.DB.WithContext(ctx).First(&company, id).Error; err != nil {
		handleDBError(w, err, "Company")
		return
	}

	if err := h.DB.WithContext(ctx).Model(&company).Updates(updates).Error; err != nil {
		handleDBError(w, err, "Company")
		return
	}

	if err := h.DB.WithContext(ctx).First(&company, id).Error; err != nil {
		handleDBError(w, err, "Company")
		return
	}

	writeData(w, http.StatusOK, company)
}

// Delete handles DELETE /api/v1/companies/{id}
func (h *CompanyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
		return
	}

	ctx := r.Context()
	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var company models.Company
		if err := tx.First(&company, id).Error; err != nil {
			return err
		}
		return tx.Delete(&company).Error
	})
	if err != nil {
		handleDBError(w, err, "Company")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
