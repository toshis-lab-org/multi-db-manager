package datasource

import (
	"errors"
	"fmt"
	"net/http"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	usecase "github.com/example/multi-db-manager/backend/internal/usecase/datasource"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *usecase.Service
}

func NewHandler(service *usecase.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(group *echo.Group) {
	group.GET("/data-sources", h.List)
	group.POST("/data-sources", h.Create)
	group.POST("/data-sources/test-connection", h.TestConnection)
	group.GET("/data-sources/:id", h.Get)
	group.PUT("/data-sources/:id", h.Update)
	group.DELETE("/data-sources/:id", h.Delete)
	group.GET("/data-sources/:id/summary", h.GetSummary)
	group.GET("/data-sources/:id/objects", h.ListObjects)
	group.GET("/data-sources/:id/data-objects", h.ListObjects)
	group.GET("/data-sources/:id/object-structure", h.GetObjectStructure)
	group.GET("/data-sources/:id/data-object-structure", h.GetObjectStructure)
	group.POST("/data-sources/:id/object-data", h.GetObjectDataResult)
	group.POST("/data-sources/:id/data-object-records", h.GetObjectDataResult)
	group.POST("/data-sources/:id/redis/keys", h.SearchRedisKeys)
	group.GET("/data-sources/:id/redis/key", h.GetRedisKeyDetail)
	group.POST("/data-sources/:id/query", h.ExecuteQuery)
	group.GET("/data-sources/:id/saved-queries", h.ListSavedQueries)
	group.POST("/data-sources/:id/saved-queries", h.SaveQuery)
}

type request struct {
	Name     string `json:"name"`
	Driver   string `json:"driver"`
	Host     string `json:"host"`
	Port     string `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type response struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Driver   string `json:"driver"`
	Host     string `json:"host"`
	Port     string `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type testConnectionResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

type queryRequest struct {
	SQL string `json:"sql"`
}

type savedQueryRequest struct {
	Name string `json:"name"`
	SQL  string `json:"sql"`
}

type dataSourceSummaryItemResponse struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

type dataSourceSummarySectionResponse struct {
	Title string                          `json:"title"`
	Items []dataSourceSummaryItemResponse `json:"items"`
}

type dataSourceSummaryResponse struct {
	Kind          string                             `json:"kind"`
	Driver        string                             `json:"driver"`
	Name          string                             `json:"name"`
	Database      string                             `json:"database"`
	CurrentUser   string                             `json:"currentUser"`
	ServerVersion string                             `json:"serverVersion"`
	ServerTime    string                             `json:"serverTime"`
	Sections      []dataSourceSummarySectionResponse `json:"sections"`
}

type databaseObjectResponse struct {
	Namespace   string            `json:"namespace"`
	Schema      string            `json:"schema"`
	Name        string            `json:"name"`
	Kind        string            `json:"kind"`
	Type        string            `json:"type"`
	DisplayName string            `json:"displayName"`
	Labels      map[string]string `json:"labels"`
}

type objectDataResultRequest struct {
	Namespace     string `json:"namespace"`
	Schema        string `json:"schema"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	Type          string `json:"type"`
	PageSize      int    `json:"pageSize"`
	Offset        int    `json:"offset"`
	SortColumn    string `json:"sortColumn"`
	SortDirection string `json:"sortDirection"`
	Cursor        string `json:"cursor"`
	Direction     string `json:"direction"`
}

type redisKeySearchRequest struct {
	Mode      string `json:"mode"`
	Query     string `json:"query"`
	Cursor    string `json:"cursor"`
	PageSize  int    `json:"pageSize"`
	TimeoutMS int    `json:"timeoutMs"`
}

type redisKeyRowResponse struct {
	Key         string `json:"key"`
	Type        string `json:"type"`
	TTLSeconds  int64  `json:"ttlSeconds"`
	MemoryBytes int64  `json:"memoryBytes"`
}

type redisKeySearchResponse struct {
	Rows        []redisKeyRowResponse `json:"rows"`
	Cursor      string                `json:"cursor"`
	CanGoNext   bool                  `json:"canGoNext"`
	TimedOut    bool                  `json:"timedOut"`
	ScannedHint int64                 `json:"scannedHint"`
	Warnings    []string              `json:"warnings"`
}

type redisKeyDetailResponse struct {
	Key         string   `json:"key"`
	Type        string   `json:"type"`
	TTLSeconds  int64    `json:"ttlSeconds"`
	MemoryBytes int64    `json:"memoryBytes"`
	Value       any      `json:"value"`
	Truncated   bool     `json:"truncated"`
	Warnings    []string `json:"warnings"`
}

type objectStructureColumnResponse struct {
	Path         string `json:"path"`
	Name         string `json:"name"`
	DisplayName  string `json:"displayName"`
	DataType     string `json:"dataType"`
	DatabaseType string `json:"databaseType"`
	Nullable     bool   `json:"nullable"`
	DefaultValue string `json:"defaultValue"`
	Position     int    `json:"position"`
}

type objectStructureIndexResponse struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique"`
	Primary bool     `json:"primary"`
}

type objectStructureKeyResponse struct {
	Name              string   `json:"name"`
	Type              string   `json:"type"`
	Columns           []string `json:"columns"`
	ReferencedSchema  string   `json:"referencedSchema"`
	ReferencedObject  string   `json:"referencedObject"`
	ReferencedColumns []string `json:"referencedColumns"`
}

type objectStructureResponse struct {
	Object       databaseObjectResponse          `json:"object"`
	Fields       []objectStructureColumnResponse `json:"fields"`
	Columns      []objectStructureColumnResponse `json:"columns"`
	Indexes      []objectStructureIndexResponse  `json:"indexes"`
	Keys         []objectStructureKeyResponse    `json:"keys"`
	Capabilities objectCapabilitiesResponse      `json:"capabilities"`
}

type objectDataColumnResponse struct {
	Path                string `json:"path"`
	Name                string `json:"name"`
	DisplayName         string `json:"displayName"`
	DataType            string `json:"dataType"`
	DatabaseType        string `json:"databaseType"`
	IsIndexed           bool   `json:"isIndexed"`
	IsKey               bool   `json:"isKey"`
	IsPrimary           bool   `json:"isPrimary"`
	IsSingleColumnIndex bool   `json:"isSingleColumnIndex"`
	IsUniqueCursorKey   bool   `json:"isUniqueCursorKey"`
}

type objectDataResultResponse struct {
	Shape          string                     `json:"shape"`
	Fields         []objectDataColumnResponse `json:"fields"`
	Columns        []objectDataColumnResponse `json:"columns"`
	Rows           []map[string]any           `json:"rows"`
	PageSize       int                        `json:"pageSize"`
	Offset         int                        `json:"offset"`
	PagingStrategy string                     `json:"pagingStrategy"`
	SortColumn     string                     `json:"sortColumn"`
	SortDirection  string                     `json:"sortDirection"`
	CanGoNext      bool                       `json:"canGoNext"`
	CanGoPrevious  bool                       `json:"canGoPrevious"`
	NextCursor     string                     `json:"nextCursor"`
	PreviousCursor string                     `json:"previousCursor"`
}

type objectCapabilitiesResponse struct {
	DataShapes              []string `json:"dataShapes"`
	SupportsFields          bool     `json:"supportsFields"`
	SupportsIndexes         bool     `json:"supportsIndexes"`
	SupportsKeys            bool     `json:"supportsKeys"`
	SupportsSchemaInference bool     `json:"supportsSchemaInference"`
	SupportsCursorPaging    bool     `json:"supportsCursorPaging"`
	SupportsOffsetPaging    bool     `json:"supportsOffsetPaging"`
}

type queryColumnResponse struct {
	Name         string `json:"name"`
	DatabaseType string `json:"databaseType"`
}

type queryResponse struct {
	Columns      []queryColumnResponse `json:"columns"`
	Rows         []map[string]any      `json:"rows"`
	AffectedRows int64                 `json:"affectedRows"`
	DurationMS   int64                 `json:"durationMs"`
}

type savedQueryResponse struct {
	ID           string `json:"id"`
	DataSourceID string `json:"dataSourceId"`
	Name         string `json:"name"`
	SQL          string `json:"sql"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

func (h *Handler) List(c echo.Context) error {
	items, err := h.service.List(c.Request().Context())
	if err != nil {
		return err
	}

	out := make([]response, 0, len(items))
	for _, item := range items {
		out = append(out, toResponse(item))
	}
	return c.JSON(http.StatusOK, out)
}

func (h *Handler) Get(c echo.Context) error {
	item, err := h.service.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusOK, toResponse(item))
}

func (h *Handler) Create(c echo.Context) error {
	var body request
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	item, err := h.service.Create(c.Request().Context(), body.toDomain(""))
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusCreated, toResponse(item))
}

func (h *Handler) Update(c echo.Context) error {
	var body request
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	item, err := h.service.Update(c.Request().Context(), body.toDomain(c.Param("id")))
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusOK, toResponse(item))
}

func (h *Handler) Delete(c echo.Context) error {
	if err := h.service.Delete(c.Request().Context(), c.Param("id")); err != nil {
		return writeError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) TestConnection(c echo.Context) error {
	var body request
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	if err := h.service.TestConnection(c.Request().Context(), body.toDomain("test")); err != nil {
		return c.JSON(http.StatusOK, testConnectionResponse{
			OK:      false,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, testConnectionResponse{
		OK:      true,
		Message: "connection succeeded",
	})
}

func (h *Handler) GetSummary(c echo.Context) error {
	summary, err := h.service.GetSummary(c.Request().Context(), c.Param("id"))
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, usecase.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		}
		return writeError(c, err)
	}
	return c.JSON(http.StatusOK, toDataSourceSummaryResponse(summary))
}

func (h *Handler) ExecuteQuery(c echo.Context) error {
	var body queryRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	result, err := h.service.ExecuteQuery(c.Request().Context(), c.Param("id"), body.SQL)
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, usecase.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		}
		return writeError(c, err)
	}

	columns := make([]queryColumnResponse, 0, len(result.Columns))
	for _, column := range result.Columns {
		columns = append(columns, queryColumnResponse{
			Name:         column.Name,
			DatabaseType: column.DatabaseType,
		})
	}

	return c.JSON(http.StatusOK, queryResponse{
		Columns:      columns,
		Rows:         result.Rows,
		AffectedRows: result.AffectedRows,
		DurationMS:   result.DurationMS,
	})
}

func (h *Handler) ListObjects(c echo.Context) error {
	items, err := h.service.ListObjects(c.Request().Context(), c.Param("id"))
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, usecase.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		}
		return writeError(c, err)
	}

	out := make([]databaseObjectResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toDataObjectResponse(item))
	}
	return c.JSON(http.StatusOK, out)
}

func (h *Handler) GetObjectStructure(c echo.Context) error {
	structure, err := h.service.GetObjectStructure(c.Request().Context(), c.Param("id"), domain.DatabaseObject{
		Namespace: c.QueryParam("namespace"),
		Schema:    c.QueryParam("schema"),
		Name:      c.QueryParam("name"),
		Kind:      domain.ObjectKind(c.QueryParam("kind")),
		Type:      domain.DatabaseObjectType(c.QueryParam("type")),
	})
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, usecase.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		}
		return writeError(c, err)
	}

	columns := make([]objectStructureColumnResponse, 0, len(structure.Columns))
	for _, column := range structure.Columns {
		columns = append(columns, objectStructureColumnResponse{
			Path:         column.Path,
			Name:         column.Name,
			DisplayName:  column.DisplayName,
			DataType:     column.DataType,
			DatabaseType: column.DatabaseType,
			Nullable:     column.Nullable,
			DefaultValue: column.DefaultValue,
			Position:     column.Position,
		})
	}
	indexes := make([]objectStructureIndexResponse, 0, len(structure.Indexes))
	for _, index := range structure.Indexes {
		indexes = append(indexes, objectStructureIndexResponse{
			Name:    index.Name,
			Columns: index.Columns,
			Unique:  index.Unique,
			Primary: index.Primary,
		})
	}
	keys := make([]objectStructureKeyResponse, 0, len(structure.Keys))
	for _, key := range structure.Keys {
		keys = append(keys, objectStructureKeyResponse{
			Name:              key.Name,
			Type:              key.Type,
			Columns:           key.Columns,
			ReferencedSchema:  key.ReferencedSchema,
			ReferencedObject:  key.ReferencedObject,
			ReferencedColumns: key.ReferencedColumns,
		})
	}

	return c.JSON(http.StatusOK, objectStructureResponse{
		Object:       toDataObjectResponse(structure.Object),
		Fields:       columns,
		Columns:      columns,
		Indexes:      indexes,
		Keys:         keys,
		Capabilities: toObjectCapabilitiesResponse(structure.Capabilities),
	})
}

func (h *Handler) GetObjectDataResult(c echo.Context) error {
	var body objectDataResultRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	result, err := h.service.GetObjectDataResult(c.Request().Context(), c.Param("id"), domain.ObjectDataResultRequest{
		Object: domain.DatabaseObject{
			Namespace: body.Namespace,
			Schema:    body.Schema,
			Name:      body.Name,
			Kind:      domain.ObjectKind(body.Kind),
			Type:      domain.DatabaseObjectType(body.Type),
		},
		PageSize:      body.PageSize,
		Offset:        body.Offset,
		SortColumn:    body.SortColumn,
		SortDirection: body.SortDirection,
		Cursor:        body.Cursor,
		Direction:     body.Direction,
	})
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, usecase.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		}
		return writeError(c, err)
	}

	columns := make([]objectDataColumnResponse, 0, len(result.Columns))
	for _, column := range result.Columns {
		columns = append(columns, objectDataColumnResponse{
			Path:                column.Path,
			Name:                column.Name,
			DisplayName:         column.DisplayName,
			DataType:            column.DataType,
			DatabaseType:        column.DatabaseType,
			IsIndexed:           column.IsIndexed,
			IsKey:               column.IsKey,
			IsPrimary:           column.IsPrimary,
			IsSingleColumnIndex: column.IsSingleColumnIndex,
			IsUniqueCursorKey:   column.IsUniqueCursorKey,
		})
	}
	return c.JSON(http.StatusOK, objectDataResultResponse{
		Shape:          string(result.Shape),
		Fields:         columns,
		Columns:        columns,
		Rows:           result.Rows,
		PageSize:       result.PageSize,
		Offset:         result.Offset,
		PagingStrategy: result.PagingStrategy,
		SortColumn:     result.SortColumn,
		SortDirection:  result.SortDirection,
		CanGoNext:      result.CanGoNext,
		CanGoPrevious:  result.CanGoPrevious,
		NextCursor:     result.NextCursor,
		PreviousCursor: result.PreviousCursor,
	})
}

func (h *Handler) SearchRedisKeys(c echo.Context) error {
	var body redisKeySearchRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	result, err := h.service.SearchRedisKeys(c.Request().Context(), c.Param("id"), domain.RedisKeySearchRequest{
		Mode:      domain.RedisKeySearchMode(body.Mode),
		Query:     body.Query,
		Cursor:    body.Cursor,
		PageSize:  body.PageSize,
		TimeoutMS: body.TimeoutMS,
	})
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, usecase.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		}
		return writeError(c, err)
	}

	return c.JSON(http.StatusOK, toRedisKeySearchResponse(result))
}

func (h *Handler) GetRedisKeyDetail(c echo.Context) error {
	timeoutMS := 0
	if value := c.QueryParam("timeoutMs"); value != "" {
		_, _ = fmt.Sscanf(value, "%d", &timeoutMS)
	}
	result, err := h.service.GetRedisKeyDetail(c.Request().Context(), c.Param("id"), domain.RedisKeyDetailRequest{
		Key:       c.QueryParam("key"),
		TimeoutMS: timeoutMS,
	})
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, usecase.ErrInvalidInput) {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		}
		return writeError(c, err)
	}

	return c.JSON(http.StatusOK, redisKeyDetailResponse{
		Key:         result.Key,
		Type:        result.Type,
		TTLSeconds:  result.TTLSeconds,
		MemoryBytes: result.MemoryBytes,
		Value:       result.Value,
		Truncated:   result.Truncated,
		Warnings:    result.Warnings,
	})
}

func (h *Handler) ListSavedQueries(c echo.Context) error {
	items, err := h.service.ListSavedQueries(c.Request().Context(), c.Param("id"))
	if err != nil {
		return writeError(c, err)
	}

	out := make([]savedQueryResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toSavedQueryResponse(item))
	}
	return c.JSON(http.StatusOK, out)
}

func (h *Handler) SaveQuery(c echo.Context) error {
	var body savedQueryRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}

	item, err := h.service.SaveQuery(c.Request().Context(), c.Param("id"), body.Name, body.SQL)
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(http.StatusCreated, toSavedQueryResponse(item))
}

func (body request) toDomain(id string) domain.DataSource {
	return domain.DataSource{
		ID:       id,
		Name:     body.Name,
		Driver:   domain.Driver(body.Driver),
		Host:     body.Host,
		Port:     body.Port,
		Database: body.Database,
		Username: body.Username,
		Password: body.Password,
	}
}

func toResponse(item domain.DataSource) response {
	return response{
		ID:       item.ID,
		Name:     item.Name,
		Driver:   string(item.Driver),
		Host:     item.Host,
		Port:     item.Port,
		Database: item.Database,
		Username: item.Username,
		Password: item.Password,
	}
}

func toDataObjectResponse(item domain.DataObject) databaseObjectResponse {
	if item.Namespace == "" {
		item.Namespace = item.Schema
	}
	if item.Schema == "" {
		item.Schema = item.Namespace
	}
	if item.Kind == "" {
		item.Kind = item.Type
	}
	if item.Type == "" {
		item.Type = item.Kind
	}
	if item.DisplayName == "" {
		item.DisplayName = item.Name
	}
	if item.Labels == nil {
		item.Labels = map[string]string{}
	}
	return databaseObjectResponse{
		Namespace:   item.Namespace,
		Schema:      item.Schema,
		Name:        item.Name,
		Kind:        string(item.Kind),
		Type:        string(item.Type),
		DisplayName: item.DisplayName,
		Labels:      item.Labels,
	}
}

func toObjectCapabilitiesResponse(item domain.ObjectCapabilities) objectCapabilitiesResponse {
	dataShapes := make([]string, 0, len(item.DataShapes))
	for _, shape := range item.DataShapes {
		dataShapes = append(dataShapes, string(shape))
	}
	return objectCapabilitiesResponse{
		DataShapes:              dataShapes,
		SupportsFields:          item.SupportsFields,
		SupportsIndexes:         item.SupportsIndexes,
		SupportsKeys:            item.SupportsKeys,
		SupportsSchemaInference: item.SupportsSchemaInference,
		SupportsCursorPaging:    item.SupportsCursorPaging,
		SupportsOffsetPaging:    item.SupportsOffsetPaging,
	}
}

func toDataSourceSummaryResponse(item domain.DataSourceSummary) dataSourceSummaryResponse {
	sections := make([]dataSourceSummarySectionResponse, 0, len(item.Sections))
	for _, section := range item.Sections {
		items := make([]dataSourceSummaryItemResponse, 0, len(section.Items))
		for _, summaryItem := range section.Items {
			items = append(items, dataSourceSummaryItemResponse{
				Label:       summaryItem.Label,
				Value:       summaryItem.Value,
				Description: summaryItem.Description,
			})
		}
		sections = append(sections, dataSourceSummarySectionResponse{
			Title: section.Title,
			Items: items,
		})
	}
	return dataSourceSummaryResponse{
		Kind:          string(item.Kind),
		Driver:        string(item.Driver),
		Name:          item.Name,
		Database:      item.Database,
		CurrentUser:   item.CurrentUser,
		ServerVersion: item.ServerVersion,
		ServerTime:    item.ServerTime,
		Sections:      sections,
	}
}

func toRedisKeySearchResponse(item domain.RedisKeySearchResult) redisKeySearchResponse {
	rows := make([]redisKeyRowResponse, 0, len(item.Rows))
	for _, row := range item.Rows {
		rows = append(rows, redisKeyRowResponse{
			Key:         row.Key,
			Type:        row.Type,
			TTLSeconds:  row.TTLSeconds,
			MemoryBytes: row.MemoryBytes,
		})
	}
	return redisKeySearchResponse{
		Rows:        rows,
		Cursor:      item.Cursor,
		CanGoNext:   item.CanGoNext,
		TimedOut:    item.TimedOut,
		ScannedHint: item.ScannedHint,
		Warnings:    item.Warnings,
	}
}

func toSavedQueryResponse(item domain.SavedQuery) savedQueryResponse {
	return savedQueryResponse{
		ID:           item.ID,
		DataSourceID: item.DataSourceID,
		Name:         item.Name,
		SQL:          item.SQL,
		CreatedAt:    item.CreatedAt,
		UpdatedAt:    item.UpdatedAt,
	}
}

func writeError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"message": "data source not found"})
	case errors.Is(err, usecase.ErrInvalidInput):
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	default:
		return err
	}
}
