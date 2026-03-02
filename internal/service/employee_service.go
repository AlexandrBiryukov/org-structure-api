package service

import (
	"time"

	"org-structure-api/internal/model"
	"org-structure-api/internal/repo"
)

type EmployeeService struct {
	depts *repo.DepartmentRepo
	emps  *repo.EmployeeRepo
}

func NewEmployeeService(d *repo.DepartmentRepo, e *repo.EmployeeRepo) *EmployeeService {
	return &EmployeeService{depts: d, emps: e}
}

func (s *EmployeeService) Create(deptID int64, fullName, position string, hiredAt *time.Time) (*model.Employee, error) {
	fullName = trim(fullName)
	position = trim(position)

	if !validateLen1to200(fullName) || !validateLen1to200(position) {
		return nil, ErrBadRequest
	}

	ok, err := s.depts.ExistsByID(deptID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrNotFound
	}

	e := &model.Employee{
		DepartmentID: deptID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}

	if err := s.emps.Create(e); err != nil {
		return nil, err
	}
	return e, nil
}
