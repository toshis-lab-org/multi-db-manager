package configfile

import (
	"context"

	datasourcedomain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
)

type DataSourceRepository struct {
	store *Store
}

func NewDataSourceRepository(store *Store) *DataSourceRepository {
	return &DataSourceRepository{store: store}
}

func (r *DataSourceRepository) List(ctx context.Context) ([]datasourcedomain.DataSource, error) {
	return r.store.List(ctx)
}

func (r *DataSourceRepository) Get(ctx context.Context, id string) (datasourcedomain.DataSource, error) {
	return r.store.Get(ctx, id)
}

func (r *DataSourceRepository) Create(ctx context.Context, dataSource datasourcedomain.DataSource) (datasourcedomain.DataSource, error) {
	return r.store.Create(ctx, dataSource)
}

func (r *DataSourceRepository) Update(ctx context.Context, dataSource datasourcedomain.DataSource) (datasourcedomain.DataSource, error) {
	return r.store.Update(ctx, dataSource)
}

func (r *DataSourceRepository) Delete(ctx context.Context, id string) error {
	return r.store.Delete(ctx, id)
}
