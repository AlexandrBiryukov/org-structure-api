package repo

import (
	"errors"

	"org-structure-api/internal/model"

	"gorm.io/gorm"
)

type DepartmentRepo struct{ db *gorm.DB }

func NewDepartmentRepo(db *gorm.DB) *DepartmentRepo { return &DepartmentRepo{db: db} }

func (r *DepartmentRepo) Create(d *model.Department) error {
	return r.db.Create(d).Error
}

func (r *DepartmentRepo) GetByID(id int64) (*model.Department, error) {
	var d model.Department
	err := r.db.First(&d, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, gorm.ErrRecordNotFound
	}
	return &d, err
}

func (r *DepartmentRepo) Update(d *model.Department) error {
	return r.db.Save(d).Error
}

func (r *DepartmentRepo) DeleteByID(id int64) error {
	return r.db.Delete(&model.Department{}, id).Error
}

func (r *DepartmentRepo) ExistsByID(id int64) (bool, error) {
	var cnt int64
	err := r.db.Model(&model.Department{}).Where("id = ?", id).Count(&cnt).Error
	return cnt > 0, err
}

func (r *DepartmentRepo) MoveChildrenToParent(fromDept int64, newParent *int64) error {
	return r.db.Model(&model.Department{}).
		Where("parent_id = ?", fromDept).
		Update("parent_id", newParent).Error
}

// IsInSubtree checks whether deptID is inside subtree of potentialAncestor.
// We walk up from deptID via parent_id and see if we hit potentialAncestor.
func (r *DepartmentRepo) IsInSubtree(deptID int64, potentialAncestor int64) (bool, error) {
	cur := deptID
	for i := 0; i < 1000; i++ {
		d, err := r.GetByID(cur)
		if err != nil {
			return false, err
		}
		if d.ParentID == nil {
			return false, nil
		}
		if *d.ParentID == potentialAncestor {
			return true, nil
		}
		cur = *d.ParentID
	}
	return false, nil
}
