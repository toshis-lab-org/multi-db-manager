package settings

import (
	"context"
	"fmt"

	domain "github.com/example/multi-db-manager/backend/internal/domain/settings"
)

type Service struct {
	repository domain.Repository
}

func NewService(repository domain.Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) Get(ctx context.Context) (domain.Settings, error) {
	return s.repository.Get(ctx)
}

func (s *Service) Update(ctx context.Context, settings domain.Settings) (domain.Settings, error) {
	if settings.Language == "" {
		current, err := s.repository.Get(ctx)
		if err != nil {
			return domain.Settings{}, err
		}
		settings.Language = current.Language
	}
	if settings.Language != domain.LocaleJapanese && settings.Language != domain.LocaleEnglish {
		return domain.Settings{}, fmt.Errorf("unsupported language: %s", settings.Language)
	}
	if settings.Theme == "" {
		current, err := s.repository.Get(ctx)
		if err != nil {
			return domain.Settings{}, err
		}
		settings.Theme = current.Theme
	}
	if settings.Theme != domain.ThemeLight && settings.Theme != domain.ThemeDark {
		return domain.Settings{}, fmt.Errorf("unsupported theme: %s", settings.Theme)
	}
	return s.repository.Update(ctx, settings)
}
