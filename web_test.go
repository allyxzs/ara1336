package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1336"`) ||
		!strings.Contains(rec.Body.String(), `"porta":13360`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndRoute(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Fernando Pessoa") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"city":"recife","theme":"sea","stops":3,"minutes":120}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/route", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"city":"recife"`) ||
		!strings.Contains(rec.Body.String(), "story_pt") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/route", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/route",
		strings.NewReader(`{"city":"paris"}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("unknown city should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/route", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET route should 405")
	}
}

func TestPageServed(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1336") ||
		!strings.Contains(rec.Body.String(), "timeline") {
		t.Fatal("page not served")
	}
}
