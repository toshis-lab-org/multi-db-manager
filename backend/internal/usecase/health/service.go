package health

import domain "github.com/example/multi-db-manager/backend/internal/domain/health"

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetStatus() domain.Status {
	return domain.Status{
		Service: "multi-db-manager-api",
		OK:      true,
	}
}
