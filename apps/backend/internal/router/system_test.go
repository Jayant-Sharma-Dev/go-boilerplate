package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Jayant-Sharma-Dev/go-boilerplate/internal/handler"
	"github.com/labstack/echo/v4"
)

func TestRootRedirectsToDocs(t *testing.T) {
	router := echo.New()
	registerSystemRoutes(router, &handler.Handlers{})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusFound {
		t.Fatalf("expected status %d, got %d", http.StatusFound, response.Code)
	}
	if location := response.Header().Get("Location"); location != "/docs" {
		t.Fatalf("expected redirect to /docs, got %q", location)
	}
}
