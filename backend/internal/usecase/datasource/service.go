package datasource

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
)

var ErrInvalidInput = errors.New("invalid data source input")

type Service struct {
	repository           domain.Repository
	savedQueryRepository domain.SavedQueryRepository
	tester               domain.ConnectionTester
	inspector            domain.DataSourceInspector
	executor             domain.QueryExecutor
	objectBrowser        domain.ObjectBrowser
	redisBrowser         domain.RedisBrowser
}

func NewService(
	repository domain.Repository,
	savedQueryRepository domain.SavedQueryRepository,
	tester domain.ConnectionTester,
	inspector domain.DataSourceInspector,
	executor domain.QueryExecutor,
	objectBrowser domain.ObjectBrowser,
	redisBrowser domain.RedisBrowser,
) *Service {
	return &Service{
		repository:           repository,
		savedQueryRepository: savedQueryRepository,
		tester:               tester,
		inspector:            inspector,
		executor:             executor,
		objectBrowser:        objectBrowser,
		redisBrowser:         redisBrowser,
	}
}

func (s *Service) List(ctx context.Context) ([]domain.DataSource, error) {
	return s.repository.List(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (domain.DataSource, error) {
	return s.repository.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, dataSource domain.DataSource) (domain.DataSource, error) {
	if dataSource.ID == "" {
		id, err := newID()
		if err != nil {
			return domain.DataSource{}, err
		}
		dataSource.ID = id
	}
	normalized, err := normalize(dataSource)
	if err != nil {
		return domain.DataSource{}, err
	}
	return s.repository.Create(ctx, normalized)
}

func (s *Service) Update(ctx context.Context, dataSource domain.DataSource) (domain.DataSource, error) {
	if strings.TrimSpace(dataSource.ID) == "" {
		return domain.DataSource{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	normalized, err := normalize(dataSource)
	if err != nil {
		return domain.DataSource{}, err
	}
	return s.repository.Update(ctx, normalized)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	return s.repository.Delete(ctx, id)
}

func (s *Service) TestConnection(ctx context.Context, dataSource domain.DataSource) error {
	normalized, err := normalizeConnectionInput(dataSource)
	if err != nil {
		return err
	}
	return s.tester.Test(ctx, normalized)
}

func (s *Service) GetSummary(ctx context.Context, dataSourceID string) (domain.DataSourceSummary, error) {
	if strings.TrimSpace(dataSourceID) == "" {
		return domain.DataSourceSummary{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}

	dataSource, err := s.repository.Get(ctx, dataSourceID)
	if err != nil {
		return domain.DataSourceSummary{}, err
	}
	normalized, err := normalizeConnectionInput(dataSource)
	if err != nil {
		return domain.DataSourceSummary{}, err
	}
	return s.inspector.GetSummary(ctx, normalized)
}

func (s *Service) ExecuteQuery(ctx context.Context, dataSourceID string, query string) (domain.QueryResult, error) {
	if strings.TrimSpace(dataSourceID) == "" {
		return domain.QueryResult{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return domain.QueryResult{}, fmt.Errorf("%w: query is required", ErrInvalidInput)
	}

	dataSource, err := s.repository.Get(ctx, dataSourceID)
	if err != nil {
		return domain.QueryResult{}, err
	}
	normalized, err := normalizeConnectionInput(dataSource)
	if err != nil {
		return domain.QueryResult{}, err
	}
	return s.executor.Execute(ctx, normalized, query)
}

func (s *Service) ListObjects(ctx context.Context, dataSourceID string) ([]domain.DatabaseObject, error) {
	if strings.TrimSpace(dataSourceID) == "" {
		return nil, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}

	dataSource, err := s.repository.Get(ctx, dataSourceID)
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeConnectionInput(dataSource)
	if err != nil {
		return nil, err
	}
	return s.objectBrowser.ListObjects(ctx, normalized)
}

func (s *Service) ListDataObjects(ctx context.Context, dataSourceID string) ([]domain.DataObject, error) {
	return s.ListObjects(ctx, dataSourceID)
}

func (s *Service) GetObjectStructure(
	ctx context.Context,
	dataSourceID string,
	object domain.DatabaseObject,
) (domain.DatabaseObjectStructure, error) {
	if strings.TrimSpace(dataSourceID) == "" {
		return domain.DatabaseObjectStructure{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	object = normalizeObjectInput(object)
	if object.Name == "" {
		return domain.DatabaseObjectStructure{}, fmt.Errorf("%w: object name is required", ErrInvalidInput)
	}
	if !isSupportedObjectKind(object.Kind) {
		return domain.DatabaseObjectStructure{}, fmt.Errorf("%w: unsupported object type", ErrInvalidInput)
	}

	dataSource, err := s.repository.Get(ctx, dataSourceID)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	normalized, err := normalizeConnectionInput(dataSource)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	return s.objectBrowser.GetObjectStructure(ctx, normalized, object)
}

func (s *Service) GetObjectDataResult(
	ctx context.Context,
	dataSourceID string,
	request domain.ObjectDataResultRequest,
) (domain.ObjectDataResult, error) {
	if strings.TrimSpace(dataSourceID) == "" {
		return domain.ObjectDataResult{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	request.Object = normalizeObjectInput(request.Object)
	request.SortColumn = strings.TrimSpace(request.SortColumn)
	request.SortDirection = strings.ToLower(strings.TrimSpace(request.SortDirection))
	request.Direction = strings.ToLower(strings.TrimSpace(request.Direction))
	if request.Object.Name == "" {
		return domain.ObjectDataResult{}, fmt.Errorf("%w: object name is required", ErrInvalidInput)
	}
	if !isSupportedObjectKind(request.Object.Kind) {
		return domain.ObjectDataResult{}, fmt.Errorf("%w: unsupported object type", ErrInvalidInput)
	}
	if request.PageSize <= 0 {
		request.PageSize = 50
	}
	if request.PageSize > 500 {
		request.PageSize = 500
	}
	if request.Offset < 0 {
		request.Offset = 0
	}
	if request.SortDirection != "" && request.SortDirection != "asc" && request.SortDirection != "desc" {
		return domain.ObjectDataResult{}, fmt.Errorf("%w: unsupported sort direction", ErrInvalidInput)
	}
	if request.Direction != "" && request.Direction != "next" && request.Direction != "previous" {
		return domain.ObjectDataResult{}, fmt.Errorf("%w: unsupported page direction", ErrInvalidInput)
	}

	dataSource, err := s.repository.Get(ctx, dataSourceID)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	normalized, err := normalizeConnectionInput(dataSource)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	return s.objectBrowser.GetObjectDataResult(ctx, normalized, request)
}

func (s *Service) SearchRedisKeys(
	ctx context.Context,
	dataSourceID string,
	request domain.RedisKeySearchRequest,
) (domain.RedisKeySearchResult, error) {
	if strings.TrimSpace(dataSourceID) == "" {
		return domain.RedisKeySearchResult{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	request.Query = strings.TrimSpace(request.Query)
	request.Mode = domain.RedisKeySearchMode(strings.TrimSpace(string(request.Mode)))
	request.Cursor = strings.TrimSpace(request.Cursor)
	if request.Mode == "" {
		request.Mode = domain.RedisKeySearchModePrefix
	}
	if request.PageSize != 100 && request.PageSize != 500 && request.PageSize != 1000 {
		request.PageSize = 100
	}
	if request.TimeoutMS <= 0 {
		request.TimeoutMS = 3000
	}
	if request.TimeoutMS < 500 {
		request.TimeoutMS = 500
	}
	if request.TimeoutMS > 30000 {
		request.TimeoutMS = 30000
	}
	if request.Mode != domain.RedisKeySearchModeExact &&
		request.Mode != domain.RedisKeySearchModePrefix &&
		request.Mode != domain.RedisKeySearchModeContains &&
		request.Mode != domain.RedisKeySearchModeSuffix &&
		request.Mode != domain.RedisKeySearchModePattern {
		return domain.RedisKeySearchResult{}, fmt.Errorf("%w: unsupported Redis key search mode", ErrInvalidInput)
	}
	if request.Mode != domain.RedisKeySearchModePattern && request.Query == "" {
		return domain.RedisKeySearchResult{}, fmt.Errorf("%w: query is required", ErrInvalidInput)
	}

	dataSource, err := s.repository.Get(ctx, dataSourceID)
	if err != nil {
		return domain.RedisKeySearchResult{}, err
	}
	normalized, err := normalizeConnectionInput(dataSource)
	if err != nil {
		return domain.RedisKeySearchResult{}, err
	}
	if normalized.Driver != domain.DriverRedis {
		return domain.RedisKeySearchResult{}, fmt.Errorf("%w: data source is not Redis", ErrInvalidInput)
	}
	return s.redisBrowser.SearchKeys(ctx, normalized, request)
}

func (s *Service) GetRedisKeyDetail(
	ctx context.Context,
	dataSourceID string,
	request domain.RedisKeyDetailRequest,
) (domain.RedisKeyDetail, error) {
	if strings.TrimSpace(dataSourceID) == "" {
		return domain.RedisKeyDetail{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	request.Key = strings.TrimSpace(request.Key)
	if request.Key == "" {
		return domain.RedisKeyDetail{}, fmt.Errorf("%w: key is required", ErrInvalidInput)
	}
	if request.TimeoutMS <= 0 {
		request.TimeoutMS = 3000
	}
	if request.TimeoutMS < 500 {
		request.TimeoutMS = 500
	}
	if request.TimeoutMS > 30000 {
		request.TimeoutMS = 30000
	}

	dataSource, err := s.repository.Get(ctx, dataSourceID)
	if err != nil {
		return domain.RedisKeyDetail{}, err
	}
	normalized, err := normalizeConnectionInput(dataSource)
	if err != nil {
		return domain.RedisKeyDetail{}, err
	}
	if normalized.Driver != domain.DriverRedis {
		return domain.RedisKeyDetail{}, fmt.Errorf("%w: data source is not Redis", ErrInvalidInput)
	}
	return s.redisBrowser.GetKeyDetail(ctx, normalized, request)
}

func normalizeObjectInput(object domain.DataObject) domain.DataObject {
	object.Namespace = strings.TrimSpace(object.Namespace)
	object.Schema = strings.TrimSpace(object.Schema)
	object.Name = strings.TrimSpace(object.Name)
	object.Kind = domain.ObjectKind(strings.TrimSpace(string(object.Kind)))
	object.Type = domain.ObjectKind(strings.TrimSpace(string(object.Type)))
	object.DisplayName = strings.TrimSpace(object.DisplayName)

	if object.Namespace == "" {
		object.Namespace = object.Schema
	}
	if object.Schema == "" {
		object.Schema = object.Namespace
	}
	if object.Kind == "" {
		object.Kind = object.Type
	}
	if object.Type == "" {
		object.Type = object.Kind
	}
	if object.DisplayName == "" {
		object.DisplayName = object.Name
	}
	return object
}

func isSupportedObjectKind(kind domain.ObjectKind) bool {
	return kind == domain.ObjectKindTable ||
		kind == domain.ObjectKindView ||
		kind == domain.ObjectKindCollection
}

func (s *Service) ListSavedQueries(ctx context.Context, dataSourceID string) ([]domain.SavedQuery, error) {
	if strings.TrimSpace(dataSourceID) == "" {
		return nil, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	if _, err := s.repository.Get(ctx, dataSourceID); err != nil {
		return nil, err
	}
	return s.savedQueryRepository.ListByDataSourceID(ctx, dataSourceID)
}

func (s *Service) SaveQuery(ctx context.Context, dataSourceID string, name string, query string) (domain.SavedQuery, error) {
	dataSourceID = strings.TrimSpace(dataSourceID)
	name = strings.TrimSpace(name)
	query = strings.TrimSpace(query)
	if dataSourceID == "" {
		return domain.SavedQuery{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	if query == "" {
		return domain.SavedQuery{}, fmt.Errorf("%w: query is required", ErrInvalidInput)
	}
	if name == "" {
		name = firstQueryLine(query)
	}
	if _, err := s.repository.Get(ctx, dataSourceID); err != nil {
		return domain.SavedQuery{}, err
	}
	id, err := newID()
	if err != nil {
		return domain.SavedQuery{}, err
	}
	return s.savedQueryRepository.Create(ctx, domain.SavedQuery{
		ID:           id,
		DataSourceID: dataSourceID,
		Name:         name,
		SQL:          query,
	})
}

func normalizeConnectionInput(dataSource domain.DataSource) (domain.DataSource, error) {
	dataSource.Driver = domain.Driver(strings.TrimSpace(string(dataSource.Driver)))
	dataSource.Host = strings.TrimSpace(dataSource.Host)
	dataSource.Port = strings.TrimSpace(dataSource.Port)
	dataSource.Database = strings.TrimSpace(dataSource.Database)
	dataSource.Username = strings.TrimSpace(dataSource.Username)

	if !isSupportedDriver(dataSource.Driver) {
		return domain.DataSource{}, fmt.Errorf("%w: unsupported driver", ErrInvalidInput)
	}
	if dataSource.Driver == domain.DriverSQLite {
		if dataSource.Database == "" {
			return domain.DataSource{}, fmt.Errorf("%w: database file path is required", ErrInvalidInput)
		}
		return dataSource, nil
	}
	if dataSource.Host == "" {
		return domain.DataSource{}, fmt.Errorf("%w: host is required", ErrInvalidInput)
	}
	if dataSource.Port == "" {
		return domain.DataSource{}, fmt.Errorf("%w: port is required", ErrInvalidInput)
	}

	return dataSource, nil
}

func normalize(dataSource domain.DataSource) (domain.DataSource, error) {
	dataSource.ID = strings.TrimSpace(dataSource.ID)
	dataSource.Name = strings.TrimSpace(dataSource.Name)
	dataSource.Driver = domain.Driver(strings.TrimSpace(string(dataSource.Driver)))
	dataSource.Host = strings.TrimSpace(dataSource.Host)
	dataSource.Port = strings.TrimSpace(dataSource.Port)
	dataSource.Database = strings.TrimSpace(dataSource.Database)
	dataSource.Username = strings.TrimSpace(dataSource.Username)

	if dataSource.Name == "" {
		return domain.DataSource{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if !isSupportedDriver(dataSource.Driver) {
		return domain.DataSource{}, fmt.Errorf("%w: unsupported driver", ErrInvalidInput)
	}
	if dataSource.Driver == domain.DriverSQLite {
		if dataSource.Database == "" {
			return domain.DataSource{}, fmt.Errorf("%w: database file path is required", ErrInvalidInput)
		}
		return dataSource, nil
	}
	if dataSource.Host == "" {
		return domain.DataSource{}, fmt.Errorf("%w: host is required", ErrInvalidInput)
	}
	if dataSource.Port == "" {
		return domain.DataSource{}, fmt.Errorf("%w: port is required", ErrInvalidInput)
	}

	return dataSource, nil
}

func isSupportedDriver(driver domain.Driver) bool {
	return driver == domain.DriverMySQL ||
		driver == domain.DriverPostgreSQL ||
		driver == domain.DriverMongoDB ||
		driver == domain.DriverSQLite ||
		driver == domain.DriverRedis
}

func newID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(bytes[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:32]), nil
}

func firstQueryLine(query string) string {
	for _, line := range strings.Split(query, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			if len(trimmed) > 80 {
				return trimmed[:80]
			}
			return trimmed
		}
	}
	return "Untitled query"
}
