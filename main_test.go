package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := newRouter()
	tests := []struct {
		name    string
		path    string
		message string
	}{
		{"health", "/ping", "pong"},
		{"path name", "/hello/Ryan", "Hello Ryan"},
		{"query override", "/hello/Ryan?name=Alex", "Hello Alex"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			var body struct {
				Message string `json:"message"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Message != test.message {
				t.Errorf("message = %q, want %q", body.Message, test.message)
			}
		})
	}
}
