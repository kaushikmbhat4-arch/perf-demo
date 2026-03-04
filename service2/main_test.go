package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// ───── Unit Tests ─────

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 got %d", w.Code)
	}
}

func TestGetAllUsers(t *testing.T) {
	req := httptest.NewRequest("GET", "/users", nil)
	w := httptest.NewRecorder()
	usersHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 got %d", w.Code)
	}
}

func TestGetUserByID(t *testing.T) {
	req := httptest.NewRequest("GET", "/users/1", nil)
	w := httptest.NewRecorder()
	userByIDHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 got %d", w.Code)
	}
}

func TestGetUserNotFound(t *testing.T) {
	req := httptest.NewRequest("GET", "/users/999", nil)
	w := httptest.NewRecorder()
	userByIDHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404 got %d", w.Code)
	}
}

// ───── Benchmarks ─────

func BenchmarkHealthHandler(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		healthHandler(w, req)
	}
}

func BenchmarkGetAllUsers(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/users", nil)
		w := httptest.NewRecorder()
		usersHandler(w, req)
	}
}

func BenchmarkGetUserByID(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/users/1", nil)
		w := httptest.NewRecorder()
		userByIDHandler(w, req)
	}
}
