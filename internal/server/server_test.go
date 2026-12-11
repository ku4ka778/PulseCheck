package server

import (
    "net/http"
    "net/http/httptest"
    "testing"
    "encoding/json"
    "github.com/ku4ka778/PulseCheck/internal/config"
)

func TestHealthHandler(t *testing.T){
    req := httptest.NewRequest(http.MethodGet, "/health", nil)
    rec := httptest.NewRecorder()

    srv := New(config.Config{
        HTTPAddr: ":8080",
    })    
    srv.Handler.ServeHTTP(rec, req)

    if rec.Code != http.StatusOK {
        t.Errorf("expected status %d, got %d",
            http.StatusOK, rec.Code)
    }
    
    if got := rec.Header().Get("Content-Type"); got != "application/json" {
        t.Errorf("expected Content-Type application/json, got %q", got)
    }

    var got healthResponse

    if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
        t.Fatal(err)
    }

    if got.Status != "ok" {
        t.Errorf("expected status %q, got %q", "ok", got.Status)
    }
    if got.Service != "pulsecheck" {
        t.Errorf("expected service %q, got %q", "pulsecheck", got.Service)
    }
    if got.Version != "0.1.0" {
        t.Errorf("expected version %q, got %q", "0.1.0", got.Version)
    }
}

func TestHealthHandlerMethodNotAllowed(t *testing.T) {
    req := httptest.NewRequest(http.MethodPost, "/health", nil)
    rec := httptest.NewRecorder()

    srv := New(config.Config{
        HTTPAddr: ":8080",
    })    
    srv.Handler.ServeHTTP(rec, req)

    if rec.Code != http.StatusMethodNotAllowed {
        t.Errorf("expected status %d, got %d",
        http.StatusMethodNotAllowed, rec.Code)
    }

    if allow := rec.Header().Get("Allow") ; allow != "GET, HEAD" {
        t.Errorf("expected Allow %q, got %q", "GET, HEAD", allow)
    }
}

func TestHealthHandlerMethodNotFound(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
    rec := httptest.NewRecorder()

    srv := New(config.Config{
        HTTPAddr: ":8080",
    })    
    srv.Handler.ServeHTTP(rec, req)

    if rec.Code != http.StatusNotFound {
        t.Errorf("expected status %d, got %d",
        http.StatusNotFound, rec.Code)
    }
}
