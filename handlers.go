package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strconv"
)

type API struct {
	store *Store
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	employee, ok := a.store.EmployeeByEmail(body.Email)
	if !ok {
		writeErr(w, http.StatusUnauthorized, "no account for that email address")
		return
	}

	given := hashPassword(body.Password)
	if subtle.ConstantTimeCompare([]byte(given), []byte(employee.PasswordHash)) != 1 {
		writeErr(w, http.StatusUnauthorized, "wrong password")
		return
	}

	token, err := Sign(claimsFor(employee))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not issue a token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"token":       token,
		"expires_in":  int(tokenTTL.Seconds()),
		"employee_id": employee.ID,
		"company_id":  employee.CompanyID,
		"role":        employee.Role,
	})
}

func (a *API) whoami(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, actorFrom(r.Context()))
}

type Emp struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	CompanyID  string `json:"companyID"`
	EmployeeID string `json:"employeeId"`
}

func (a *API) listEmployees(w http.ResponseWriter, r *http.Request) {
	companyID := r.PathValue("companyId")

	employees := a.store.EmployeesByCompany(companyID)

	emps := make([]Emp, len(employees))

	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "limit must be a number")
			return
		}
		if limit < len(employees) {
			employees = employees[:limit]
		}
	}

	for _, e := range employees {
		emps = append(emps, Emp{e.Name, e.Email, e.CompanyID, e.ID})
	}

	writeJSON(w, http.StatusOK, emps)
}

func (a *API) getEmployee(w http.ResponseWriter, r *http.Request) {
	employeeID := r.PathValue("employeeId")

	employee, ok := a.store.EmployeeByID(employeeID)
	if !ok {
		writeErr(w, http.StatusNotFound, "employee not found")
		return
	}

	writeJSON(w, http.StatusOK, employee)
}

func (a *API) patchEmployee(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	employeeID := r.PathValue("employeeId")

	employee, ok := a.store.EmployeeByID(employeeID)
	if !ok {
		writeErr(w, http.StatusNotFound, "employee not found")
		return
	}

	if actor.Role == RoleEmployee && actor.EmployeeID != employee.ID {
		writeErr(w, http.StatusForbidden, "you can only edit your own record")
		return
	}

	updated := *employee
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	a.store.SaveEmployee(&updated)
	writeJSON(w, http.StatusOK, updated)
}

func (a *API) runPayroll(w http.ResponseWriter, r *http.Request) {
	actor := actorFrom(r.Context())
	companyID := r.PathValue("companyId")

	if actor.Role == RoleEmployee {
		writeErr(w, http.StatusForbidden, "employees cannot run payroll")
		return
	}

	run := a.store.RunPayroll(companyID, actor.EmployeeID)
	writeJSON(w, http.StatusOK, run)
}
