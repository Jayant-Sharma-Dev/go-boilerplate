package repository

import "github.com/Jayant-Sharma-Dev/go-tasker/internal/server"

type Repositories struct{}

func NewRepositories(s *server.Server) *Repositories {
	return &Repositories{}
}