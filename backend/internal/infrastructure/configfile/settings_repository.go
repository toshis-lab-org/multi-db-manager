package configfile

import (
	"context"

	settingsdomain "github.com/example/multi-db-manager/backend/internal/domain/settings"
)

type SettingsRepository struct {
	store *Store
}

func NewSettingsRepository(store *Store) *SettingsRepository {
	return &SettingsRepository{store: store}
}

func (r *SettingsRepository) Get(ctx context.Context) (settingsdomain.Settings, error) {
	return r.store.GetSettings(ctx)
}

func (r *SettingsRepository) Update(ctx context.Context, settings settingsdomain.Settings) (settingsdomain.Settings, error) {
	return r.store.UpdateSettings(ctx, settings)
}
