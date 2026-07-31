package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	api := &API{store: NewStore()}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8088"
	}

	log.Printf("payroll api listening on %s", addr)
	if err := http.ListenAndServe(addr, RequestLog(Router(api))); err != nil {
		log.Fatal(err)
	}
}

func Router(api *API) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", api.health)
	mux.HandleFunc("POST /auth/login", api.login)

	protected := http.NewServeMux()
	protected.HandleFunc("GET /whoami", api.whoami)
	protected.HandleFunc("GET /companies/{companyId}/employees", api.listEmployees)
	protected.HandleFunc("GET /companies/{companyId}/employees/{employeeId}", api.getEmployee)
	protected.HandleFunc("PATCH /companies/{companyId}/employees/{employeeId}", api.patchEmployee)
	protected.HandleFunc("POST /companies/{companyId}/payroll", api.runPayroll)

	mux.Handle("/", Authenticate(protected))
	return mux
}
