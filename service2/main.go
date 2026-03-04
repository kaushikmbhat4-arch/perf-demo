package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

// User model
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// In-memory user store (simulates a database)
var users = map[string]User{
	"1": {ID: "1", Name: "Alice", Email: "alice@sap.com", Role: "admin"},
	"2": {ID: "2", Name: "Bob", Email: "bob@sap.com", Role: "developer"},
	"3": {ID: "3", Name: "Charlie", Email: "charlie@sap.com", Role: "perf-engineer"},
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", userByIDHandler)

	log.Println("User Service starting on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

// GET /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(HealthResponse{
		Status:  "ok",
		Service: "user-service",
		Version: "1.0.0",
	})
}

// GET /users → returns all users
func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Simulate DB query delay
	time.Sleep(time.Duration(rand.Intn(20)) * time.Millisecond)

	// Collect all users
	allUsers := make([]User, 0, len(users))
	for _, u := range users {
		allUsers = append(allUsers, u)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(allUsers)
}

// GET /users/{id} → returns single user
func userByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Extract ID from URL
	id := strings.TrimPrefix(r.URL.Path, "/users/")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "user id required"})
		return
	}

	// Simulate DB query delay
	time.Sleep(time.Duration(rand.Intn(15)) * time.Millisecond)

	user, exists := users[id]
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "user not found"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}
