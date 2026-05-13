package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/Suryouman/testovoe_hitalent/internal/models"
)

var _ DepartmentRepo = (*DepartmentRepository)(nil)

type DepartmentRepository struct {
	pg *gorm.DB
}

func NewDepartmentRepo(pg *gorm.DB) *DepartmentRepository {
	return &DepartmentRepository{pg: pg}
}

func (r *DepartmentRepository) GetByID(ctx context.Context, id int64) (*models.Department, error) {
	var d models.Department
	err := r.pg.WithContext(ctx).First(&d, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &d, err
}

func (r *DepartmentRepository) Create(ctx context.Context, d *models.Department) error {
	err := r.pg.WithContext(ctx).Create(d).Error
	if err != nil && isUniqueViolation(err) {
		return ErrDuplicateName
	}
	return err
}

func (r *DepartmentRepository) Update(ctx context.Context, d *models.Department) error {
	err := r.pg.WithContext(ctx).Save(d).Error
	if err != nil && isUniqueViolation(err) {
		return ErrDuplicateName
	}
	return err
}

func (r *DepartmentRepository) DeleteCascade(ctx context.Context, id int64) error {
	return r.pg.WithContext(ctx).Delete(&models.Department{}, id).Error
}

// DeleteWithReassign moves direct children and employees to toID, then deletes id.
// All three steps run in a single transaction.
func (r *DepartmentRepository) DeleteWithReassign(ctx context.Context, id, toID int64) error {
	return r.pg.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tr := &DepartmentRepository{pg: tx}
		if err := tr.reassignEmployees(ctx, id, toID); err != nil {
			return err
		}
		if err := tr.reassignChildren(ctx, id, toID); err != nil {
			return err
		}
		return tr.DeleteCascade(ctx, id)
	})
}

func (r *DepartmentRepository) reassignEmployees(ctx context.Context, srcID, dstID int64) error {
	return r.pg.WithContext(ctx).Model(&models.Employee{}).
		Where("department_id = ?", srcID).
		Update("department_id", dstID).Error
}

func (r *DepartmentRepository) reassignChildren(ctx context.Context, srcID, dstID int64) error {
	return r.pg.WithContext(ctx).Model(&models.Department{}).
		Where("parent_id = ?", srcID).
		Update("parent_id", dstID).Error
}

// GetSubtree returns all departments in the subtree rooted at rootID up to maxDepth levels deep.
// Uses a recursive CTE — O(1) queries regardless of tree size.
func (r *DepartmentRepository) GetSubtree(ctx context.Context, rootID int64, maxDepth int) ([]models.Department, error) {
	const q = `
		WITH RECURSIVE tree AS (
			SELECT *, 0 AS lvl FROM departments WHERE id = ?
			UNION ALL
			SELECT d.*, t.lvl + 1 FROM departments d
			JOIN tree t ON d.parent_id = t.id
			WHERE t.lvl < ?
		)
		SELECT id, name, parent_id, created_at FROM tree ORDER BY lvl, id`
	var out []models.Department
	return out, r.pg.WithContext(ctx).Raw(q, rootID, maxDepth).Scan(&out).Error
}

func (r *DepartmentRepository) ExistsSibling(ctx context.Context, name string, parentID *int64, excludeID int64) (bool, error) {
	q := r.pg.WithContext(ctx).Model(&models.Department{}).Where("name = ?", name)
	if parentID == nil {
		q = q.Where("parent_id IS NULL")
	} else {
		q = q.Where("parent_id = ?", *parentID)
	}
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

// IsInSubtree reports whether candidateID is a descendant of ancestorID.
// Uses a recursive CTE that walks up the parent chain — O(1) queries.
func (r *DepartmentRepository) IsInSubtree(ctx context.Context, ancestorID, candidateID int64) (bool, error) {
	if ancestorID == candidateID {
		return true, nil
	}
	const q = `
		WITH RECURSIVE ancestors AS (
			SELECT id, parent_id FROM departments WHERE id = ?
			UNION ALL
			SELECT d.id, d.parent_id FROM departments d
			JOIN ancestors a ON d.id = a.parent_id
		)
		SELECT EXISTS(SELECT 1 FROM ancestors WHERE id = ?)`
	var exists bool
	return exists, r.pg.WithContext(ctx).Raw(q, candidateID, ancestorID).Scan(&exists).Error
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
