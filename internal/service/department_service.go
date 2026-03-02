package service

import (
	"errors"

	"org-structure-api/internal/model"
	"org-structure-api/internal/repo"

	"gorm.io/gorm"
)

type DepartmentService struct {
	depts *repo.DepartmentRepo
	emps  *repo.EmployeeRepo
	db    *gorm.DB
}

func NewDepartmentService(db *gorm.DB, d *repo.DepartmentRepo, e *repo.EmployeeRepo) *DepartmentService {
	return &DepartmentService{db: db, depts: d, emps: e}
}

func (s *DepartmentService) Create(name string, parentID *int64) (*model.Department, error) {
	name = trim(name)
	if !validateLen1to200(name) {
		return nil, ErrBadRequest
	}

	if parentID != nil {
		ok, err := s.depts.ExistsByID(*parentID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrNotFound
		}
	}

	d := &model.Department{Name: name, ParentID: parentID}
	if err := s.depts.Create(d); err != nil {
		return nil, ErrConflict
	}
	return d, nil
}

type DepartmentTreeResponse struct {
	Department model.Department          `json:"department"`
	Employees  []model.Employee          `json:"employees,omitempty"`
	Children   []DepartmentTreeResponse  `json:"children"`
}

func (s *DepartmentService) GetTree(id int64, depth int, includeEmployees bool) (*DepartmentTreeResponse, error) {
	if depth <= 0 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}

	root, err := s.depts.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	resp := &DepartmentTreeResponse{Department: *root}

	if includeEmployees {
		emps, err := s.emps.ListByDepartment(id)
		if err != nil {
			return nil, err
		}
		resp.Employees = emps
	}

	if depth == 1 {
		return resp, nil
	}

	var children []model.Department
	if err := s.db.Where("parent_id = ?", id).Order("created_at asc").Find(&children).Error; err != nil {
		return nil, err
	}

	for _, ch := range children {
		sub, err := s.GetTree(ch.ID, depth-1, includeEmployees)
		if err != nil {
			return nil, err
		}
		resp.Children = append(resp.Children, *sub)
	}

	return resp, nil
}

type PatchDepartmentInput struct {
	Name        *string `json:"name"`
	ParentID    *int64  `json:"parent_id"`
	HasParentID bool    `json:"-"`
}

func (s *DepartmentService) Patch(id int64, in PatchDepartmentInput) (*model.Department, error) {
	d, err := s.depts.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if in.Name != nil {
		n := trim(*in.Name)
		if !validateLen1to200(n) {
			return nil, ErrBadRequest
		}
		d.Name = n
	}

	if in.HasParentID {
		if in.ParentID != nil && *in.ParentID == id {
			return nil, ErrConflict
		}
		if in.ParentID != nil {
			ok, err := s.depts.ExistsByID(*in.ParentID)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, ErrNotFound
			}
			inSubtree, err := s.depts.IsInSubtree(*in.ParentID, id)
			if err != nil {
				return nil, err
			}
			if inSubtree {
				return nil, ErrConflict
			}
		}
		d.ParentID = in.ParentID
	}

	if err := s.depts.Update(d); err != nil {
		return nil, ErrConflict
	}
	return d, nil
}

func (s *DepartmentService) Delete(id int64, mode string, reassignTo *int64) error {
	_, err := s.depts.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	switch mode {
	case "cascade", "":
		return s.depts.DeleteByID(id)

	case "reassign":
		if reassignTo == nil {
			return ErrBadRequest
		}
		if *reassignTo == id {
			return ErrConflict
		}
		ok, err := s.depts.ExistsByID(*reassignTo)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNotFound
		}

		return s.db.Transaction(func(tx *gorm.DB) error {
			empRepo := repo.NewEmployeeRepo(tx)
			deptRepo := repo.NewDepartmentRepo(tx)

			if err := empRepo.ReassignEmployees(id, *reassignTo); err != nil {
				return err
			}
			// Move children to root (parent_id NULL) on reassign by default.
			// If you prefer moving to deleted department parent, adjust here.
			if err := deptRepo.MoveChildrenToParent(id, nil); err != nil {
				return err
			}
			if err := deptRepo.DeleteByID(id); err != nil {
				return err
			}
			return nil
		})

	default:
		return ErrBadRequest
	}
}
