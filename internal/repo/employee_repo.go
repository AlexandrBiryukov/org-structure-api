package repo

import (
	"org-structure-api/internal/model"

	"gorm.io/gorm"
)

type EmployeeRepo struct{ db *gorm.DB }

func NewEmployeeRepo(db *gorm.DB) *EmployeeRepo { return &EmployeeRepo{db: db} }

func (r *EmployeeRepo) Create(e *model.Employee) error {
	return r.db.Create(e).Error
}

func (r *EmployeeRepo) ListByDepartment(deptID int64) ([]model.Employee, error) {
	var items []model.Employee
	err := r.db.Where("department_id = ?", deptID).
		Order("created_at asc").
		Find(&items).Error
	return items, err
}

func (r *EmployeeRepo) ReassignEmployees(fromDept, toDept int64) error {
	return r.db.Model(&model.Employee{}).
		Where("department_id = ?", fromDept).
		Update("department_id", toDept).Error
}
