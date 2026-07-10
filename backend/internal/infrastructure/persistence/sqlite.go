package persistence

import (
	"path/filepath"

	datasourcepersistence "github.com/example/multi-db-manager/backend/internal/infrastructure/persistence/datasource"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func OpenSQLite(dsn string) (*gorm.DB, error) {
	return gorm.Open(sqlite.Open(dsn), &gorm.Config{})
}

func OpenConfiguredSQLite(dsn string) (*gorm.DB, error) {
	if dir := filepath.Dir(dsn); dir != "." {
		if err := ensureDir(dir); err != nil {
			return nil, err
		}
	}

	db, err := OpenSQLite(dsn)
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(&datasourcepersistence.Model{}, &datasourcepersistence.SavedQueryModel{}); err != nil {
		return nil, err
	}
	return db, nil
}
