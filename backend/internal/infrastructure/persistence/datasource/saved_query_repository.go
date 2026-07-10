package datasource

import (
	"context"
	"time"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	"gorm.io/gorm"
)

type SavedQueryModel struct {
	ID           string `gorm:"primaryKey;size:36"`
	DataSourceID string `gorm:"not null;index"`
	Name         string `gorm:"not null"`
	SQL          string `gorm:"not null;column:sql"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (SavedQueryModel) TableName() string {
	return "saved_queries"
}

type SavedQueryRepository struct {
	db *gorm.DB
}

func NewSavedQueryRepository(db *gorm.DB) *SavedQueryRepository {
	return &SavedQueryRepository{db: db}
}

func (r *SavedQueryRepository) ListByDataSourceID(ctx context.Context, dataSourceID string) ([]domain.SavedQuery, error) {
	var models []SavedQueryModel
	if err := r.db.WithContext(ctx).
		Where("data_source_id = ?", dataSourceID).
		Order("updated_at desc").
		Find(&models).Error; err != nil {
		return nil, err
	}

	items := make([]domain.SavedQuery, 0, len(models))
	for _, model := range models {
		items = append(items, savedQueryToDomain(model))
	}
	return items, nil
}

func (r *SavedQueryRepository) Create(ctx context.Context, savedQuery domain.SavedQuery) (domain.SavedQuery, error) {
	model := savedQueryToModel(savedQuery)
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return domain.SavedQuery{}, err
	}
	return savedQueryToDomain(model), nil
}

func savedQueryToDomain(model SavedQueryModel) domain.SavedQuery {
	return domain.SavedQuery{
		ID:           model.ID,
		DataSourceID: model.DataSourceID,
		Name:         model.Name,
		SQL:          model.SQL,
		CreatedAt:    model.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt:    model.UpdatedAt.Format(time.RFC3339Nano),
	}
}

func savedQueryToModel(savedQuery domain.SavedQuery) SavedQueryModel {
	return SavedQueryModel{
		ID:           savedQuery.ID,
		DataSourceID: savedQuery.DataSourceID,
		Name:         savedQuery.Name,
		SQL:          savedQuery.SQL,
	}
}
