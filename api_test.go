package main

import (
	"strings"
	"testing"
)

func TestLoginReturnsAToken(t *testing.T) {
	api, _ := newAPI(t)

	status, body := call(t, api, "POST", "/auth/login", "",
		`{"email":"jane@acme.test","password":"password"}`)

	if status != 200 {
		t.Fatalf("want 200, got %d: %s", status, body)
	}
	if !strings.Contains(body, `"token"`) {
		t.Fatalf("want a token in the response, got: %s", body)
	}
}

func TestLoginRejectsAWrongPassword(t *testing.T) {
	api, _ := newAPI(t)

	status, body := call(t, api, "POST", "/auth/login", "",
		`{"email":"jane@acme.test","password":"hunter2"}`)

	if status != 401 {
		t.Fatalf("want 401, got %d: %s", status, body)
	}
}

func TestAnonymousRequestsAreRejected(t *testing.T) {
	api, _ := newAPI(t)

	status, _ := call(t, api, "GET", "/companies/c_acme/employees/e_jane", "", "")

	if status != 401 {
		t.Fatalf("no token should be 401, got %d", status)
	}
}

func TestEmployeeCanReadTheirOwnRecord(t *testing.T) {
	api, store := newAPI(t)
	jane := tokenFor(t, store, "e_jane")

	status, body := call(t, api, "GET", "/companies/c_acme/employees/e_jane", jane, "")

	if status != 200 {
		t.Fatalf("want 200, got %d: %s", status, body)
	}
	if !strings.Contains(body, "Jane Doe") {
		t.Fatalf("want Jane's record, got: %s", body)
	}
}

func TestCompanyAdminCanListTheirOwnCompany(t *testing.T) {
	api, store := newAPI(t)
	alice := tokenFor(t, store, "e_alice")

	status, body := call(t, api, "GET", "/companies/c_acme/employees", alice, "")

	if status != 200 {
		t.Fatalf("want 200, got %d: %s", status, body)
	}
	for _, id := range []string{"e_jane", "e_john", "e_alice"} {
		if !strings.Contains(body, id) {
			t.Fatalf("want %s in the company listing, got: %s", id, body)
		}
	}
}

func TestEmployeeCanFixTheirOwnPhoneNumber(t *testing.T) {
	api, store := newAPI(t)
	jane := tokenFor(t, store, "e_jane")

	status, body := call(t, api, "PATCH", "/companies/c_acme/employees/e_jane", jane,
		`{"phone":"+1 555 0199"}`)

	if status != 200 {
		t.Fatalf("want 200, got %d: %s", status, body)
	}

	updated, _ := store.EmployeeByID("e_jane")
	if updated.Phone != "+1 555 0199" {
		t.Fatalf("phone should have been updated, got %q", updated.Phone)
	}
}

func TestCompanyAdminCanAdjustAReportsSalary(t *testing.T) {
	api, store := newAPI(t)
	alice := tokenFor(t, store, "e_alice")

	status, body := call(t, api, "PATCH", "/companies/c_acme/employees/e_jane", alice,
		`{"salary_cents":7000000}`)

	if status != 200 {
		t.Fatalf("want 200, got %d: %s", status, body)
	}

	updated, _ := store.EmployeeByID("e_jane")
	if updated.SalaryCents != 7_000_000 {
		t.Fatalf("salary should have been updated, got %d", updated.SalaryCents)
	}
}

func TestCompanyAdminCanRunTheirOwnPayroll(t *testing.T) {
	api, store := newAPI(t)
	alice := tokenFor(t, store, "e_alice")

	status, body := call(t, api, "POST", "/companies/c_acme/payroll", alice, "")

	if status != 200 {
		t.Fatalf("want 200, got %d: %s", status, body)
	}

	runs := store.PayrollRuns()
	if len(runs) != 1 {
		t.Fatalf("want 1 payroll run, got %d", len(runs))
	}
	if runs[0].Employees != 3 {
		t.Fatalf("Acme has 3 employees, paid %d", runs[0].Employees)
	}
}
