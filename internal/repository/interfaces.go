package repository

import (
	"context"

	"github.com/Suryouman/testovoe_hitalent/internal/models"
)

type DepartmentRepo interface {
	GetByID(ctx context.Context, id int64) (*models.Department, error)
	Create(ctx context.Context, d *models.Department) error
	Update(ctx context.Context, d *models.Department) error
	DeleteCascade(ctx context.Context, id int64) error
	DeleteWithReassign(ctx context.Context, id, toID int64) error
	GetSubtree(ctx context.Context, rootID int64, maxDepth int) ([]models.Department, error)
	ExistsSibling(ctx context.Context, name string, parentID *int64, excludeID int64) (bool, error)
	IsInSubtree(ctx context.Context, ancestorID, candidateID int64) (bool, error)
}

type EmployeeRepo interface {
	Create(ctx context.Context, e *models.Employee) error
	ListByDepartmentIDs(ctx context.Context, depIDs []int64) ([]models.Employee, error)
}
