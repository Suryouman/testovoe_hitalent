package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/Suryouman/testovoe_hitalent/internal/models"
)

var _ EmployeeRepo = (*EmployeeRepository)(nil)

type EmployeeRepository struct {
	pg *gorm.DB
}

func NewEmployeeRepo(pg *gorm.DB) *EmployeeRepository {
	return &EmployeeRepository{pg: pg}
}

func (r *EmployeeRepository) Create(ctx context.Context, e *models.Employee) error {
	return r.pg.WithContext(ctx).Create(e).Error
}

func (r *EmployeeRepository) ListByDepartmentIDs(ctx context.Context, depIDs []int64) ([]models.Employee, error) {
	var out []models.Employee
	err := r.pg.WithContext(ctx).
		Where("department_id IN ?", depIDs).
		Order("department_id ASC, created_at ASC, id ASC").
		Find(&out).Error
	return out, err
}
