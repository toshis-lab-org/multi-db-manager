package datasource

import (
	"context"
	"errors"
	"time"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	"gorm.io/gorm"
)

type Model struct {
	ID        string `gorm:"primaryKey;size:36"`
	Name      string `gorm:"not null"`
	Driver    string `gorm:"not null"`
	Host      string `gorm:"not null"`
	Port      string `gorm:"not null"`
	Database  string
	Username  string
	Password  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Model) TableName() string {
	return "data_sources"
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context) ([]domain.DataSource, error) {
	var models []Model
	if err := r.db.WithContext(ctx).Order("created_at asc").Find(&models).Error; err != nil {
		return nil, err
	}

	items := make([]domain.DataSource, 0, len(models))
	for _, model := range models {
		items = append(items, toDomain(model))
	}
	return items, nil
}

func (r *Repository) Get(ctx context.Context, id string) (domain.DataSource, error) {
	var model Model
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.DataSource{}, domain.ErrNotFound
		}
		return domain.DataSource{}, err
	}
	return toDomain(model), nil
}

func (r *Repository) Create(ctx context.Context, dataSource domain.DataSource) (domain.DataSource, error) {
	model := toModel(dataSource)
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return domain.DataSource{}, err
	}
	return toDomain(model), nil
}

func (r *Repository) Update(ctx context.Context, dataSource domain.DataSource) (domain.DataSource, error) {
	model := toModel(dataSource)
	result := r.db.WithContext(ctx).Model(&Model{}).Where("id = ?", dataSource.ID).Updates(map[string]any{
		"name":     model.Name,
		"driver":   model.Driver,
		"host":     model.Host,
		"port":     model.Port,
		"database": model.Database,
		"username": model.Username,
		"password": model.Password,
	})
	if result.Error != nil {
		return domain.DataSource{}, result.Error
	}
	if result.RowsAffected == 0 {
		return domain.DataSource{}, domain.ErrNotFound
	}
	return r.Get(ctx, dataSource.ID)
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&Model{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func toDomain(model Model) domain.DataSource {
	return domain.DataSource{
		ID:       model.ID,
		Name:     model.Name,
		Driver:   domain.Driver(model.Driver),
		Host:     model.Host,
		Port:     model.Port,
		Database: model.Database,
		Username: model.Username,
		Password: model.Password,
	}
}

func toModel(dataSource domain.DataSource) Model {
	return Model{
		ID:       dataSource.ID,
		Name:     dataSource.Name,
		Driver:   string(dataSource.Driver),
		Host:     dataSource.Host,
		Port:     dataSource.Port,
		Database: dataSource.Database,
		Username: dataSource.Username,
		Password: dataSource.Password,
	}
}
