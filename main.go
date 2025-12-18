package main

import (
	"log"
	"net/http"

	"github.com/rifqimsk-dev/golang-api-employee/config"
	"github.com/rifqimsk-dev/golang-api-employee/handlers"
)

func main() {
	// init database
	config.InitDB()

	http.HandleFunc("/api/v1/employees", handlers.EmployeesHandler)

	log.Println("Server running at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
