package services

import (
	"license-api/module/frontweb/ports"
	"license-api/module/frontweb/repositories"
)

type Service struct {
	repo ports.Repository
}

func New(repo *repositories.Repository) *Service {
	return &Service{repo: repo}
}
