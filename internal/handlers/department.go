package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/Suryouman/testovoe_hitalent/internal/service"
)

type DepartmentHandler struct {
	svc *service.DepartmentService
}

func NewDepartmentHandler(svc *service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{svc: svc}
}

type createDepartmentRequest struct {
	Name     string `json:"name"     example:"IT"`
	ParentID *int64 `json:"parent_id" example:"1"`
}

// Create godoc
// @Summary     Создать подразделение
// @Tags        departments
// @Accept      json
// @Produce     json
// @Param       body body     createDepartmentRequest true "Данные подразделения"
// @Success     201  {object} models.Department
// @Failure     400  {object} map[string]string
// @Failure     404  {object} map[string]string
// @Failure     409  {object} map[string]string
// @Router      /departments/ [post]
func (h *DepartmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var req createDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	name, ok := validateField(req.Name)
	if !ok {
		writeError(w, http.StatusBadRequest, "name must be between 1 and 200 characters")
		return
	}
	d, err := h.svc.Create(r.Context(), name, req.ParentID)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

// Get godoc
// @Summary     Получить подразделение с поддеревом
// @Tags        departments
// @Produce     json
// @Param       id                path     int  true  "ID подразделения"
// @Param       depth             query    int  false "Глубина вложенности (0-5, по умолчанию 1)"
// @Param       include_employees query    bool false "Включить сотрудников (по умолчанию true)"
// @Success     200  {object} service.DepartmentTree
// @Failure     400  {object} map[string]string
// @Failure     404  {object} map[string]string
// @Router      /departments/{id} [get]
func (h *DepartmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	depth := 1
	if v := r.URL.Query().Get("depth"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "depth must be a non-negative integer")
			return
		}
		depth = n
	}
	if depth > 5 {
		depth = 5
	}

	includeEmployees := true
	if v := r.URL.Query().Get("include_employees"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "include_employees must be true or false")
			return
		}
		includeEmployees = b
	}

	tree, err := h.svc.GetTree(r.Context(), id, depth, includeEmployees)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	if tree == nil {
		writeError(w, http.StatusNotFound, "department not found")
		return
	}
	writeJSON(w, http.StatusOK, tree)
}

type updateDepartmentRequest struct {
	Name     *string `json:"name"      example:"Backend Team"`
	ParentID *int64  `json:"parent_id" example:"1"`
}

// Update godoc
// @Summary     Переименовать / переместить подразделение
// @Tags        departments
// @Accept      json
// @Produce     json
// @Param       id   path     int                     true "ID подразделения"
// @Param       body body     updateDepartmentRequest true "Поля для обновления (частичный update)"
// @Success     200  {object} models.Department
// @Failure     400  {object} map[string]string
// @Failure     404  {object} map[string]string
// @Failure     409  {object} map[string]string
// @Router      /departments/{id} [patch]
func (h *DepartmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "cannot read body")
		return
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(body, &raw); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	var newName *string
	if v, ok := raw["name"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			writeError(w, http.StatusBadRequest, "name must be a string")
			return
		}
		n, ok := validateField(s)
		if !ok {
			writeError(w, http.StatusBadRequest, "name must be between 1 and 200 characters")
			return
		}
		newName = &n
	}

	var newParentID *int64
	parentChanged := false
	if v, ok := raw["parent_id"]; ok {
		parentChanged = true
		if string(bytes.TrimSpace(v)) != "null" {
			var pid int64
			if err := json.Unmarshal(v, &pid); err != nil {
				writeError(w, http.StatusBadRequest, "parent_id must be an integer or null")
				return
			}
			newParentID = &pid
		}
	}

	d, err := h.svc.Update(r.Context(), id, newName, newParentID, parentChanged)
	if err != nil {
		handleServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// Delete godoc
// @Summary     Удалить подразделение
// @Tags        departments
// @Param       id                       path  int    true  "ID подразделения"
// @Param       mode                     query string true  "Режим удаления: cascade или reassign"
// @Param       reassign_to_department_id query int   false "Куда перенести (обязателен при mode=reassign)"
// @Success     204
// @Failure     400  {object} map[string]string
// @Failure     404  {object} map[string]string
// @Router      /departments/{id} [delete]
func (h *DepartmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		writeError(w, http.StatusBadRequest, "mode is required (cascade|reassign)")
		return
	}

	var reassignToID *int64
	if v := r.URL.Query().Get("reassign_to_department_id"); v != "" {
		toID, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "reassign_to_department_id must be an integer")
			return
		}
		reassignToID = &toID
	}

	if err := h.svc.Delete(r.Context(), id, mode, reassignToID); err != nil {
		handleServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
