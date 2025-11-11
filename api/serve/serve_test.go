package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFaviconRoute(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/favicon.ico", nil)
	router.ServeHTTP(w, req)

	if w.Code != 204 {
		t.Errorf("Unexpected GET /favicon.ico: %d", w.Code)
	}
}

func TestHealthRoute(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("Unexpected GET /api/v1/health code: %d", w.Code)
	}

	if w.Body.String() != "{\"ok\":true}" {
		t.Error("Not expected GET /api/v1/health body: " + w.Body.String())
	}
}

func TestGetValidation(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/transactions", nil)
	router.ServeHTTP(w, req)

	if w.Code != 422 {
		t.Errorf("Unexpected GET /api/v1/health code: %d", w.Code)
	}
}

func TestPostValidation(t *testing.T) {
	router := setupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/transactions", nil)
	router.ServeHTTP(w, req)

	if w.Code != 422 {
		t.Errorf("Unexpected GET /api/v1/health code: %d", w.Code)
	}
}
