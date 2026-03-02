package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"org-structure-api/internal/http/render"
	"org-structure-api/internal/service"
)

type DepartmentsHandler struct {
	svc *service.DepartmentService
}

func NewDepartmentsHandler(svc *service.DepartmentService) *DepartmentsHandler {
	return &DepartmentsHandler{svc: svc}
}

type createDepartmentReq struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

func (h *DepartmentsHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createDepartmentReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		render.Error(w, 400, "invalid_json")
		return
	}

	d, err := h.svc.Create(req.Name, req.ParentID)
	if err != nil {
		writeSvcErr(w, err)
		return
	}
	render.JSON(w, 201, d)
}

func (h *DepartmentsHandler) ByID(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		render.Error(w, 400, "invalid_id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		depth := 1
		if v := r.URL.Query().Get("depth"); v != "" {
			if n, e := strconv.Atoi(v); e == nil {
				depth = n
			}
		}
		includeEmployees := true
		if v := r.URL.Query().Get("include_employees"); v != "" {
			if b, e := strconv.ParseBool(v); e == nil {
				includeEmployees = b
			}
		}

		resp, err := h.svc.GetTree(id, depth, includeEmployees)
		if err != nil {
			writeSvcErr(w, err)
			return
		}
		render.JSON(w, 200, resp)

	case http.MethodPatch:
		raw := map[string]json.RawMessage{}
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			render.Error(w, 400, "invalid_json")
			return
		}

		var in service.PatchDepartmentInput

		if v, ok := raw["name"]; ok {
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				render.Error(w, 400, "invalid_name")
				return
			}
			in.Name = &s
		}

		if v, ok := raw["parent_id"]; ok {
			in.HasParentID = true
			if string(v) == "null" {
				in.ParentID = nil
			} else {
				var pid int64
				if err := json.Unmarshal(v, &pid); err != nil {
					render.Error(w, 400, "invalid_parent_id")
					return
				}
				in.ParentID = &pid
			}
		}

		updated, err := h.svc.Patch(id, in)
		if err != nil {
			writeSvcErr(w, err)
			return
		}
		render.JSON(w, 200, updated)

	case http.MethodDelete:
		mode := r.URL.Query().Get("mode")
		var reassignTo *int64
		if mode == "reassign" {
			v := r.URL.Query().Get("reassign_to_department_id")
			if v == "" {
				render.Error(w, 400, "reassign_to_department_id_required")
				return
			}
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				render.Error(w, 400, "invalid_reassign_to_department_id")
				return
			}
			reassignTo = &n
		}

		if err := h.svc.Delete(id, mode, reassignTo); err != nil {
			writeSvcErr(w, err)
			return
		}
		render.NoContent(w)

	default:
		http.NotFound(w, r)
	}
}

func writeSvcErr(w http.ResponseWriter, err error) {
	switch err {
	case service.ErrNotFound:
		render.Error(w, 404, "not_found")
	case service.ErrConflict:
		render.Error(w, 409, "conflict")
	case service.ErrBadRequest:
		render.Error(w, 400, "bad_request")
	default:
		render.Error(w, 500, "internal_error")
	}
}
