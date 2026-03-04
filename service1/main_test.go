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

func TestCalculateAdd(t *testing.T) {
	req := httptest.NewRequest("GET", "/calculate?op=add&a=10&b=5", nil)
	w := httptest.NewRecorder()
	calculateHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 got %d", w.Code)
	}
}

func TestCalculateDivideByZero(t *testing.T) {
	req := httptest.NewRequest("GET", "/calculate?op=divide&a=10&b=0", nil)
	w := httptest.NewRecorder()
	calculateHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 got %d", w.Code)
	}
}

func TestCalculateMissingParams(t *testing.T) {
	req := httptest.NewRequest("GET", "/calculate", nil)
	w := httptest.NewRecorder()
	calculateHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 got %d", w.Code)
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

func BenchmarkCalculateAdd(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/calculate?op=add&a=10&b=5", nil)
		w := httptest.NewRecorder()
		calculateHandler(w, req)
	}
}

func BenchmarkCalculateMultiply(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/calculate?op=multiply&a=10&b=5", nil)
		w := httptest.NewRecorder()
		calculateHandler(w, req)
	}
}
