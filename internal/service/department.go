package service

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Suryouman/testovoe_hitalent/internal/models"
	"github.com/Suryouman/testovoe_hitalent/internal/repository"
)

// AppError is a domain error with an associated HTTP status code.
// Handlers use errors.As to unwrap it and return the right HTTP response.
type AppError struct {
	Status  int
	Message string
}

func (e *AppError) Error() string { return e.Message }

func errNotFound(msg string) *AppError   { return &AppError{http.StatusNotFound, msg} }
func errConflict(msg string) *AppError   { return &AppError{http.StatusConflict, msg} }
func errBadRequest(msg string) *AppError { return &AppError{http.StatusBadRequest, msg} }

// DepartmentTree is the response shape for GET /departments/{id}.
type DepartmentTree struct {
	models.Department
	Employees []models.Employee `json:"employees,omitempty"`
	Children  []*DepartmentTree `json:"children,omitempty"`
}

type DepartmentService struct {
	deps repository.DepartmentRepo
	emps repository.EmployeeRepo
}

func NewDepartmentService(deps repository.DepartmentRepo, emps repository.EmployeeRepo) *DepartmentService {
	return &DepartmentService{deps: deps, emps: emps}
}

func (s *DepartmentService) Create(ctx context.Context, name string, parentID *int64) (*models.Department, error) {
	if parentID != nil {
		p, err := s.deps.GetByID(ctx, *parentID)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, errNotFound("parent not found")
		}
	}
	dup, err := s.deps.ExistsSibling(ctx, name, parentID, 0)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, errConflict("department with this name already exists in this parent")
	}
	d := &models.Department{Name: name, ParentID: parentID}
	if err := s.deps.Create(ctx, d); err != nil {
		if errors.Is(err, repository.ErrDuplicateName) {
			return nil, errConflict("department with this name already exists in this parent")
		}
		return nil, err
	}
	return d, nil
}

// GetTree loads the subtree in 2 queries (recursive CTE + bulk employee fetch)
// and assembles the result in memory.
func (s *DepartmentService) GetTree(ctx context.Context, rootID int64, depth int, includeEmployees bool) (*DepartmentTree, error) {
	depts, err := s.deps.GetSubtree(ctx, rootID, depth)
	if err != nil {
		return nil, err
	}
	if len(depts) == 0 {
		return nil, nil
	}

	empsByDep := make(map[int64][]models.Employee)
	if includeEmployees {
		ids := make([]int64, len(depts))
		for i, d := range depts {
			ids[i] = d.ID
		}
		emps, err := s.emps.ListByDepartmentIDs(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, e := range emps {
			empsByDep[e.DepartmentID] = append(empsByDep[e.DepartmentID], e)
		}
	}

	return buildTreeFromFlat(depts, rootID, empsByDep), nil
}

// buildTreeFromFlat assembles a DepartmentTree from a flat slice sorted by level then id.
func buildTreeFromFlat(all []models.Department, rootID int64, empsByDep map[int64][]models.Employee) *DepartmentTree {
	nodes := make(map[int64]*DepartmentTree, len(all))
	for _, d := range all {
		d := d
		nodes[d.ID] = &DepartmentTree{
			Department: d,
			Employees:  empsByDep[d.ID],
		}
	}
	for _, d := range all {
		if d.ID == rootID || d.ParentID == nil {
			continue
		}
		if parent, ok := nodes[*d.ParentID]; ok {
			parent.Children = append(parent.Children, nodes[d.ID])
		}
	}
	return nodes[rootID]
}

func (s *DepartmentService) Update(ctx context.Context, id int64, newName *string, newParentID *int64, parentChanged bool) (*models.Department, error) {
	d, err := s.deps.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errNotFound("department not found")
	}

	finalName := d.Name
	if newName != nil {
		finalName = *newName
	}

	finalParent := d.ParentID
	if parentChanged {
		finalParent = newParentID
	}

	if parentChanged && newParentID != nil {
		if *newParentID == id {
			return nil, errConflict("department cannot be its own parent")
		}
		p, err := s.deps.GetByID(ctx, *newParentID)
		if err != nil {
			return nil, err
		}
		if p == nil {
			return nil, errNotFound("parent not found")
		}
		inside, err := s.deps.IsInSubtree(ctx, id, *newParentID)
		if err != nil {
			return nil, err
		}
		if inside {
			return nil, errConflict("new parent is a descendant of this department")
		}
	}

	nameChanged := newName != nil && *newName != d.Name
	if nameChanged || parentChanged {
		dup, err := s.deps.ExistsSibling(ctx, finalName, finalParent, id)
		if err != nil {
			return nil, err
		}
		if dup {
			return nil, errConflict("department with this name already exists in this parent")
		}
	}

	d.Name = finalName
	d.ParentID = finalParent
	if err := s.deps.Update(ctx, d); err != nil {
		if errors.Is(err, repository.ErrDuplicateName) {
			return nil, errConflict("department with this name already exists in this parent")
		}
		return nil, err
	}
	return d, nil
}

func (s *DepartmentService) Delete(ctx context.Context, id int64, mode string, reassignToID *int64) error {
	d, err := s.deps.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if d == nil {
		return errNotFound("department not found")
	}

	switch mode {
	case "cascade":
		return s.deps.DeleteCascade(ctx, id)
	case "reassign":
		if reassignToID == nil {
			return errBadRequest("reassign_to_department_id is required")
		}
		if *reassignToID == id {
			return errBadRequest("reassign target must differ from deleted department")
		}
		target, err := s.deps.GetByID(ctx, *reassignToID)
		if err != nil {
			return err
		}
		if target == nil {
			return errNotFound("reassign target not found")
		}
		return s.deps.DeleteWithReassign(ctx, id, *reassignToID)
	default:
		return errBadRequest("mode must be cascade or reassign")
	}
}

func (s *DepartmentService) CreateEmployee(ctx context.Context, depID int64, fullName, position string, hiredAt *time.Time) (*models.Employee, error) {
	d, err := s.deps.GetByID(ctx, depID)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errNotFound("department not found")
	}
	e := &models.Employee{
		DepartmentID: depID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}
	if err := s.emps.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}
