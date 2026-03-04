package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

// Response structures
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

type CalcResponse struct {
	Operation string  `json:"operation"`
	NumA      float64 `json:"num_a"`
	NumB      float64 `json:"num_b"`
	Result    float64 `json:"result"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func main() {
	fmt.Println("hello")
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/calculate", calculateHandler)

	log.Println("Calculator Service starting on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

// GET /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(HealthResponse{
		Status:  "ok",
		Service: "calculator-service",
		Version: "1.0.0",
	})
}

// GET /calculate?op=add&a=10&b=5
func calculateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Parse query params
	op := r.URL.Query().Get("op")
	aStr := r.URL.Query().Get("a")
	bStr := r.URL.Query().Get("b")

	// Validate
	if op == "" || aStr == "" || bStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: "missing parameters: op, a, b required",
		})
		return
	}

	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid value for a"})
		return
	}

	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "invalid value for b"})
		return
	}

	// Simulate some processing time (realistic)
	time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)

	var result float64
	switch op {
	case "add":
		result = a + b
	case "subtract":
		result = a - b
	case "multiply":
		result = a * b
	case "divide":
		if b == 0 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "division by zero"})
			return
		}
		result = a / b
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error: "invalid op. Use: add, subtract, multiply, divide",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(CalcResponse{
		Operation: op,
		NumA:      a,
		NumB:      b,
		Result:    result,
	})
}
