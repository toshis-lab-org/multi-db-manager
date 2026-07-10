package datasource

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("data source not found")

type Driver string

const (
	DriverMySQL      Driver = "mysql"
	DriverPostgreSQL Driver = "postgresql"
	DriverMongoDB    Driver = "mongodb"
	DriverSQLite     Driver = "sqlite"
	DriverRedis      Driver = "redis"
)

type DataSource struct {
	ID       string
	Name     string
	Driver   Driver
	Host     string
	Port     string
	Database string
	Username string
	Password string
}

type Repository interface {
	List(ctx context.Context) ([]DataSource, error)
	Get(ctx context.Context, id string) (DataSource, error)
	Create(ctx context.Context, dataSource DataSource) (DataSource, error)
	Update(ctx context.Context, dataSource DataSource) (DataSource, error)
	Delete(ctx context.Context, id string) error
}

type ConnectionTester interface {
	Test(ctx context.Context, dataSource DataSource) error
}

type SummaryItem struct {
	Label       string
	Value       string
	Description string
}

type SummarySection struct {
	Title string
	Items []SummaryItem
}

type DataSourceSummary struct {
	Kind          DataSourceKind
	Driver        Driver
	Name          string
	Database      string
	CurrentUser   string
	ServerVersion string
	ServerTime    string
	Sections      []SummarySection
}

type DataSourceInspector interface {
	GetSummary(ctx context.Context, dataSource DataSource) (DataSourceSummary, error)
}

type QueryColumn struct {
	Name         string
	DatabaseType string
}

type QueryResult struct {
	Columns      []QueryColumn
	Rows         []map[string]any
	AffectedRows int64
	DurationMS   int64
}

type QueryExecutor interface {
	Execute(ctx context.Context, dataSource DataSource, query string) (QueryResult, error)
}

type DataSourceKind string

const (
	DataSourceKindRelational DataSourceKind = "relational"
	DataSourceKindDocument   DataSourceKind = "document"
	DataSourceKindKeyValue   DataSourceKind = "keyValue"
	DataSourceKindWideColumn DataSourceKind = "wideColumn"
	DataSourceKindSearch     DataSourceKind = "search"
)

type ObjectKind string

const (
	ObjectKindTable      ObjectKind = "table"
	ObjectKindView       ObjectKind = "view"
	ObjectKindCollection ObjectKind = "collection"
	ObjectKindDocument   ObjectKind = "document"
	ObjectKindKey        ObjectKind = "key"
	ObjectKindHash       ObjectKind = "hash"
	ObjectKindBucket     ObjectKind = "bucket"
	ObjectKindKeyspace   ObjectKind = "keyspace"
	ObjectKindIndex      ObjectKind = "index"
)

type DataShape string

const (
	DataShapeTabular    DataShape = "tabular"
	DataShapeDocument   DataShape = "document"
	DataShapeKeyValue   DataShape = "keyValue"
	DataShapeStream     DataShape = "stream"
	DataShapeGraph      DataShape = "graph"
	DataShapeTimeSeries DataShape = "timeSeries"
)

const (
	DatabaseObjectTypeTable = ObjectKindTable
	DatabaseObjectTypeView  = ObjectKindView
)

type DatabaseObjectType = ObjectKind

type DataObject struct {
	Namespace   string
	Schema      string
	Name        string
	Kind        ObjectKind
	Type        ObjectKind
	DisplayName string
	Labels      map[string]string
}

type DatabaseObject = DataObject

type ObjectField struct {
	Path                string
	Name                string
	DisplayName         string
	DataType            string
	DatabaseType        string
	IsIndexed           bool
	IsKey               bool
	IsPrimary           bool
	IsSingleColumnIndex bool
	IsUniqueCursorKey   bool
}

type DatabaseObjectColumn = ObjectField

type ObjectStructureField struct {
	Path         string
	Name         string
	DisplayName  string
	DataType     string
	DatabaseType string
	Nullable     bool
	DefaultValue string
	Position     int
}

type DatabaseObjectStructureColumn = ObjectStructureField

type ObjectIndex struct {
	Name    string
	Columns []string
	Unique  bool
	Primary bool
}

type DatabaseObjectStructureIndex = ObjectIndex

type ObjectKey struct {
	Name              string
	Type              string
	Columns           []string
	ReferencedSchema  string
	ReferencedObject  string
	ReferencedColumns []string
}

type DatabaseObjectStructureKey = ObjectKey

type ObjectCapabilities struct {
	DataShapes              []DataShape
	SupportsFields          bool
	SupportsIndexes         bool
	SupportsKeys            bool
	SupportsSchemaInference bool
	SupportsCursorPaging    bool
	SupportsOffsetPaging    bool
}

type ObjectStructure struct {
	Object       DataObject
	Fields       []ObjectStructureField
	Columns      []ObjectStructureField
	Indexes      []ObjectIndex
	Keys         []ObjectKey
	Capabilities ObjectCapabilities
}

type ObjectDataResultRequest struct {
	Object        DataObject
	PageSize      int
	Offset        int
	SortColumn    string
	SortDirection string
	Cursor        string
	Direction     string
}

type ObjectDataResult struct {
	Shape          DataShape
	Fields         []ObjectField
	Columns        []ObjectField
	Rows           []map[string]any
	PageSize       int
	Offset         int
	PagingStrategy string
	SortColumn     string
	SortDirection  string
	CanGoNext      bool
	CanGoPrevious  bool
	NextCursor     string
	PreviousCursor string
}

type DatabaseObjectStructure = ObjectStructure

type ObjectBrowser interface {
	ListObjects(ctx context.Context, dataSource DataSource) ([]DataObject, error)
	GetObjectStructure(ctx context.Context, dataSource DataSource, object DataObject) (ObjectStructure, error)
	GetObjectDataResult(ctx context.Context, dataSource DataSource, request ObjectDataResultRequest) (ObjectDataResult, error)
}

type RedisKeySearchMode string

const (
	RedisKeySearchModeExact    RedisKeySearchMode = "exact"
	RedisKeySearchModePrefix   RedisKeySearchMode = "prefix"
	RedisKeySearchModeContains RedisKeySearchMode = "contains"
	RedisKeySearchModeSuffix   RedisKeySearchMode = "suffix"
	RedisKeySearchModePattern  RedisKeySearchMode = "pattern"
)

type RedisKeySearchRequest struct {
	Mode      RedisKeySearchMode
	Query     string
	Cursor    string
	PageSize  int
	TimeoutMS int
}

type RedisKeyRow struct {
	Key         string
	Type        string
	TTLSeconds  int64
	MemoryBytes int64
}

type RedisKeySearchResult struct {
	Rows        []RedisKeyRow
	Cursor      string
	CanGoNext   bool
	TimedOut    bool
	ScannedHint int64
	Warnings    []string
}

type RedisKeyDetailRequest struct {
	Key       string
	TimeoutMS int
}

type RedisKeyDetail struct {
	Key         string
	Type        string
	TTLSeconds  int64
	MemoryBytes int64
	Value       any
	Truncated   bool
	Warnings    []string
}

type RedisBrowser interface {
	SearchKeys(ctx context.Context, dataSource DataSource, request RedisKeySearchRequest) (RedisKeySearchResult, error)
	GetKeyDetail(ctx context.Context, dataSource DataSource, request RedisKeyDetailRequest) (RedisKeyDetail, error)
}

type SavedQuery struct {
	ID           string
	DataSourceID string
	Name         string
	SQL          string
	CreatedAt    string
	UpdatedAt    string
}

type SavedQueryRepository interface {
	ListByDataSourceID(ctx context.Context, dataSourceID string) ([]SavedQuery, error)
	Create(ctx context.Context, savedQuery SavedQuery) (SavedQuery, error)
}
