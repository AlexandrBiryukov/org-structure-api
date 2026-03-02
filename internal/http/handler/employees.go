package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"org-structure-api/internal/http/render"
	"org-structure-api/internal/service"
)

type EmployeesHandler struct {
	svc *service.EmployeeService
}

func NewEmployeesHandler(svc *service.EmployeeService) *EmployeesHandler {
	return &EmployeesHandler{svc: svc}
}

type createEmployeeReq struct {
	FullName string  `json:"full_name"`
	Position string  `json:"position"`
	HiredAt  *string `json:"hired_at"`
}

func (h *EmployeesHandler) Create(w http.ResponseWriter, r *http.Request, deptIDStr string) {
	deptID, err := strconv.ParseInt(deptIDStr, 10, 64)
	if err != nil {
		render.Error(w, 400, "invalid_department_id")
		return
	}

	var req createEmployeeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Error(w, 400, "invalid_json")
		return
	}

	var hiredAt *time.Time
	if req.HiredAt != nil {
		t, err := time.Parse("2006-01-02", *req.HiredAt)
		if err != nil {
			render.Error(w, 400, "invalid_hired_at")
			return
		}
		hiredAt = &t
	}

	e, err := h.svc.Create(deptID, req.FullName, req.Position, hiredAt)
	if err != nil {
		switch err {
		case service.ErrNotFound:
			render.Error(w, 404, "department_not_found")
		case service.ErrBadRequest:
			render.Error(w, 400, "bad_request")
		default:
			render.Error(w, 500, "internal_error")
		}
		return
	}

	render.JSON(w, 201, e)
}
