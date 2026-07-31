package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"sync"
	"time"
)

const (
	RoleEmployee      = "employee"
	RoleManager       = "manager"
	RoleCompanyAdmin  = "company_admin"
	RolePlatformAdmin = "platform_admin"
)

const (
	CompanyAcme     = "c_acme"
	CompanyGlobex   = "c_globex"
	CompanyPlatform = "c_platform"
)

type Employee struct {
	ID           string `json:"id"`
	CompanyID    string `json:"company_id"`
	ManagerID    string `json:"manager_id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	Title        string `json:"title"`
	Role         string `json:"role"`
	SalaryCents  int64  `json:"salary_cents"`
	BankAccount  string `json:"bank_account"`
	PasswordHash string `json:"password_hash"`
	ResetToken   string `json:"reset_token"`
}

type PayrollRun struct {
	ID         string    `json:"id"`
	CompanyID  string    `json:"company_id"`
	RunBy      string    `json:"run_by"`
	Employees  int       `json:"employees"`
	TotalCents int64     `json:"total_cents"`
	At         time.Time `json:"at"`
}

type Store struct {
	mu        sync.RWMutex
	employees map[string]*Employee
	runs      []*PayrollRun
}

func NewStore() *Store {
	s := &Store{employees: map[string]*Employee{}}
	s.seed()
	return s
}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func (s *Store) seed() {
	pw := hashPassword("password")

	people := []*Employee{
		{ID: "e_jane", CompanyID: CompanyAcme, ManagerID: "e_john", Name: "Jane Doe", Email: "jane@acme.test", Phone: "+1 555 0101", Title: "Logistics Analyst", Role: RoleEmployee, SalaryCents: 6_200_000, BankAccount: "0112233445", PasswordHash: pw, ResetToken: "rst_jane_9f2c"},
		{ID: "e_john", CompanyID: CompanyAcme, ManagerID: "e_alice", Name: "John Smith", Email: "john@acme.test", Phone: "+1 555 0102", Title: "Operations Manager", Role: RoleManager, SalaryCents: 9_800_000, BankAccount: "0223344556", PasswordHash: pw},
		{ID: "e_alice", CompanyID: CompanyAcme, Name: "Alice Brown", Email: "alice@acme.test", Phone: "+1 555 0103", Title: "Head of People", Role: RoleCompanyAdmin, SalaryCents: 15_000_000, BankAccount: "0334455667", PasswordHash: pw},

		{ID: "e_bob", CompanyID: CompanyGlobex, ManagerID: "e_carol", Name: "Bob Jones", Email: "bob@globex.test", Phone: "+1 555 0201", Title: "Fleet Coordinator", Role: RoleEmployee, SalaryCents: 7_100_000, BankAccount: "0445566778", PasswordHash: pw, ResetToken: "rst_bob_4a81"},
		{ID: "e_carol", CompanyID: CompanyGlobex, ManagerID: "e_dave", Name: "Carol White", Email: "carol@globex.test", Phone: "+1 555 0202", Title: "Fleet Manager", Role: RoleManager, SalaryCents: 10_400_000, BankAccount: "0556677889", PasswordHash: pw},
		{ID: "e_dave", CompanyID: CompanyGlobex, Name: "Dave Miller", Email: "dave@globex.test", Phone: "+1 555 0203", Title: "Finance Director", Role: RoleCompanyAdmin, SalaryCents: 18_000_000, BankAccount: "0667788990", PasswordHash: pw},

		{ID: "e_sam", CompanyID: CompanyPlatform, Name: "Sam Taylor", Email: "sam@payroll.test", Phone: "+1 555 0301", Title: "Support Engineer", Role: RolePlatformAdmin, PasswordHash: pw},
	}

	for _, e := range people {
		s.employees[e.ID] = e
	}
}

func (s *Store) EmployeeByID(id string) (*Employee, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.employees[id]
	return e, ok
}

func (s *Store) EmployeeByEmail(email string) (*Employee, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.employees {
		if e.Email == email {
			return e, true
		}
	}
	return nil, false
}

func (s *Store) EmployeesByCompany(companyID string) []*Employee {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*Employee
	for _, e := range s.employees {
		if e.CompanyID == companyID {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) SaveEmployee(e *Employee) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.employees[e.ID] = e
}

func (s *Store) RunPayroll(companyID, runBy string) *PayrollRun {
	s.mu.Lock()
	defer s.mu.Unlock()

	run := &PayrollRun{
		CompanyID: companyID,
		RunBy:     runBy,
		At:        time.Now(),
	}
	for _, e := range s.employees {
		if e.CompanyID == companyID {
			run.Employees++
			run.TotalCents += e.SalaryCents
		}
	}
	run.ID = fmt.Sprintf("run_%s_%d", companyID, len(s.runs)+1)
	s.runs = append(s.runs, run)
	return run
}

func (s *Store) PayrollRuns() []*PayrollRun {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]*PayrollRun(nil), s.runs...)
}
