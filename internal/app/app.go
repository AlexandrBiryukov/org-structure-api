package app

import (
	"net/http"

	"org-structure-api/internal/config"
	"org-structure-api/internal/db"
	"org-structure-api/internal/http/handler"
	"org-structure-api/internal/http/router"
	"org-structure-api/internal/repo"
	"org-structure-api/internal/service"
)

func Build(cfg config.Config) (http.Handler, error) {
	gdb, err := db.Connect(cfg.DSN)
	if err != nil {
		return nil, err
	}

	deptRepo := repo.NewDepartmentRepo(gdb)
	empRepo := repo.NewEmployeeRepo(gdb)

	deptSvc := service.NewDepartmentService(gdb, deptRepo, empRepo)
	empSvc := service.NewEmployeeService(deptRepo, empRepo)

	deptH := handler.NewDepartmentsHandler(deptSvc)
	empH := handler.NewEmployeesHandler(empSvc)

	return router.New(deptH, empH), nil
}
