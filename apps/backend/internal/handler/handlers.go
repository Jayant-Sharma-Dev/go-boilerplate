package handler

import (
	"github.com/Jayant-Sharma-Dev/go-boilerplate/internal/server"
	"github.com/Jayant-Sharma-Dev/go-boilerplate/internal/service"
)

type Handlers struct {
	Health  *HealthHandler
	OpenAPI *OpenAPIHandler
}

func NewHandlers(s *server.Server, services *service.Services) *Handlers {
	return &Handlers{
		Health:  NewHealthHandler(s),
		OpenAPI: NewOpenAPIHandler(s),
	}
}