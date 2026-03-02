package router

import (
	"net/http"
	"strings"

	"org-structure-api/internal/http/handler"
)

type Router struct {
	depts *handler.DepartmentsHandler
	emps  *handler.EmployeesHandler
}

func New(depts *handler.DepartmentsHandler, emps *handler.EmployeesHandler) http.Handler {
	return &Router{depts: depts, emps: emps}
}

func (rt *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := strings.Trim(req.URL.Path, "/")
	parts := []string{}
	if path != "" {
		parts = strings.Split(path, "/")
	}

	if req.Method == http.MethodPost && len(parts) == 1 && parts[0] == "departments" {
		rt.depts.Create(w, req)
		return
	}

	if len(parts) == 2 && parts[0] == "departments" {
		rt.depts.ByID(w, req, parts[1])
		return
	}

	if req.Method == http.MethodPost && len(parts) == 3 && parts[0] == "departments" && parts[2] == "employees" {
		rt.emps.Create(w, req, parts[1])
		return
	}

	http.NotFound(w, req)
}
