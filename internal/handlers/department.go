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
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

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
