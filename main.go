package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"P2-GRADED-CHALLENGE-1-VINZRYYY/app"
	"P2-GRADED-CHALLENGE-1-VINZRYYY/database"
	"P2-GRADED-CHALLENGE-1-VINZRYYY/repository"
	"P2-GRADED-CHALLENGE-1-VINZRYYY/service"

	_ "P2-GRADED-CHALLENGE-1-VINZRYYY/docs"

	_ "github.com/joho/godotenv/autoload"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Employee Management API
// @version 1.0
// @description This is a RESTful API for managing employee records.
// @host localhost:8080
// @BasePath /
func main() {
	// Initialize database
	db := database.InitDatabase()
	defer db.Close()


	// Initialize layers
	repo := repository.NewEmployeeRepository(db)
	svc := service.NewEmployeeService(repo)
	h := app.NewEmployeeHandler(svc)

	// Set up routes
	mux := http.NewServeMux()

	// Swagger documentation
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	mux.HandleFunc("POST /employees", h.CreateEmployee)
	mux.HandleFunc("GET /employees", h.GetAllEmployees)
	mux.HandleFunc("GET /employees/{id}", h.GetEmployeeByID)
	mux.HandleFunc("PUT /employees/{id}", h.UpdateEmployee)
	mux.HandleFunc("DELETE /employees/{id}", h.DeleteEmployee)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server is running on port %s\n", port)
	fmt.Printf("Swagger UI available at http://localhost:%s/swagger/index.html\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

