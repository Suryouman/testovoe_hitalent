package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Suryouman/testovoe_hitalent/internal/service"
)

type EmployeeHandler struct {
	svc *service.DepartmentService
}

func NewEmployeeHandler(svc *service.DepartmentService) *EmployeeHandler {
	return &EmployeeHandler{svc: svc}
}

type createEmployeeRequest struct {
	FullName string  `json:"full_name" example:"Иван Иванов"`
	Position string  `json:"position"  example:"Go Developer"`
	HiredAt  *string `json:"hired_at"  example:"2024-05-01"`
}

// Create godoc
// @Summary     Добавить сотрудника в подразделение
// @Tags        employees
// @Accept      json
// @Produce     json
// @Param       id   path     int                   true "ID подразделения"
// @Param       body body     createEmployeeRequest true "Данные сотрудника"
// @Success     201  {object} models.Employee
// @Failure     400  {object} map[string]string
// @Failure     404  {object} map[string]string
// @Router      /departments/{id}/employees/ [post]
func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	depID, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid department ID")
		return
	}

	var req createEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	fn, ok := validateField(req.FullName)
	if !ok {
		writeError(w, http.StatusBadRequest, "full_name must be between 1 and 200 characters")
		return
	}
	pos, ok := validateField(req.Position)
	if !ok {
		writeError(w, http.StatusBadRequest, "position must be between 1 and 200 characters")
		return
	}

	var hiredAt *time.Time
	if req.HiredAt != nil && *req.HiredAt != "" {
		t, err := time.Parse("2006-01-02", *req.HiredAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "hired_at must be in YYYY-MM-DD format")
			return
		}
		hiredAt = &t
	}

	e, err := h.svc.CreateEmployee(r.Context(), depID, fn, pos, hiredAt)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}
