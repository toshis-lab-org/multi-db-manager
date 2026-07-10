package datasource

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const maxQueryRows = 1000

type QueryExecutor struct{}

func NewQueryExecutor() *QueryExecutor {
	return &QueryExecutor{}
}

func (e *QueryExecutor) Execute(ctx context.Context, dataSource domain.DataSource, query string) (domain.QueryResult, error) {
	if dataSource.Driver == domain.DriverMongoDB {
		return e.executeMongoDB(ctx, dataSource, query)
	}

	driverName, dsn, err := buildDSN(dataSource)
	if err != nil {
		return domain.QueryResult{}, err
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return domain.QueryResult{}, err
	}
	defer db.Close()

	startedAt := time.Now()
	if returnsRows(query) {
		result, err := e.query(timeoutCtx, db, query)
		result.DurationMS = time.Since(startedAt).Milliseconds()
		return result, err
	}

	result, err := db.ExecContext(timeoutCtx, query)
	out := domain.QueryResult{DurationMS: time.Since(startedAt).Milliseconds()}
	if err != nil {
		return out, err
	}
	if rowsAffected, err := result.RowsAffected(); err == nil {
		out.AffectedRows = rowsAffected
	}
	return out, nil
}

type mongoQueryCommand struct {
	Collection string          `json:"collection"`
	Operation  string          `json:"operation"`
	Op         string          `json:"op"`
	Find       string          `json:"find"`
	Aggregate  string          `json:"aggregate"`
	Filter     json.RawMessage `json:"filter"`
	Projection json.RawMessage `json:"projection"`
	Sort       json.RawMessage `json:"sort"`
	Pipeline   json.RawMessage `json:"pipeline"`
	Document   json.RawMessage `json:"document"`
	Update     json.RawMessage `json:"update"`
	Limit      int64           `json:"limit"`
	Skip       int64           `json:"skip"`
}

func (e *QueryExecutor) executeMongoDB(ctx context.Context, dataSource domain.DataSource, query string) (domain.QueryResult, error) {
	var command mongoQueryCommand
	if err := json.Unmarshal([]byte(query), &command); err != nil {
		return domain.QueryResult{}, fmt.Errorf("invalid MongoDB console JSON: %w", err)
	}

	operation := strings.ToLower(strings.TrimSpace(command.Operation))
	if operation == "" {
		operation = strings.ToLower(strings.TrimSpace(command.Op))
	}
	if operation == "" && command.Find != "" {
		operation = "find"
		command.Collection = command.Find
	}
	if operation == "" && command.Aggregate != "" {
		operation = "aggregate"
		command.Collection = command.Aggregate
	}
	if command.Collection == "" {
		return domain.QueryResult{}, fmt.Errorf("collection is required")
	}
	if operation == "" {
		operation = "find"
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(buildMongoDBURI(dataSource)))
	if err != nil {
		return domain.QueryResult{}, err
	}
	defer client.Disconnect(context.Background())

	collection := client.Database(mongoDatabaseName(dataSource)).Collection(command.Collection)
	startedAt := time.Now()
	result, err := e.executeMongoDBCommand(timeoutCtx, collection, operation, command)
	result.DurationMS = time.Since(startedAt).Milliseconds()
	return result, err
}

func (e *QueryExecutor) executeMongoDBCommand(
	ctx context.Context,
	collection *mongo.Collection,
	operation string,
	command mongoQueryCommand,
) (domain.QueryResult, error) {
	switch operation {
	case "find":
		return e.executeMongoDBFind(ctx, collection, command, false)
	case "findone", "find_one":
		return e.executeMongoDBFind(ctx, collection, command, true)
	case "count", "countdocuments", "count_documents":
		filter, err := mongoDocument(command.Filter)
		if err != nil {
			return domain.QueryResult{}, err
		}
		count, err := collection.CountDocuments(ctx, filter)
		if err != nil {
			return domain.QueryResult{}, err
		}
		return mongoRowsResult([]map[string]any{{"count": count}}), nil
	case "aggregate":
		pipeline, err := mongoPipeline(command.Pipeline)
		if err != nil {
			return domain.QueryResult{}, err
		}
		cursor, err := collection.Aggregate(ctx, pipeline)
		if err != nil {
			return domain.QueryResult{}, err
		}
		return mongoCursorResult(ctx, cursor)
	case "insertone", "insert_one":
		document, err := mongoDocument(command.Document)
		if err != nil {
			return domain.QueryResult{}, err
		}
		result, err := collection.InsertOne(ctx, document)
		if err != nil {
			return domain.QueryResult{}, err
		}
		return mongoRowsResult([]map[string]any{{
			"acknowledged": true,
			"insertedId":   normalizeMongoDBValue(result.InsertedID),
		}}), nil
	case "updateone", "update_one":
		return e.executeMongoDBUpdate(ctx, collection, command, false)
	case "updatemany", "update_many":
		return e.executeMongoDBUpdate(ctx, collection, command, true)
	case "deleteone", "delete_one":
		return e.executeMongoDBDelete(ctx, collection, command, false)
	case "deletemany", "delete_many":
		return e.executeMongoDBDelete(ctx, collection, command, true)
	default:
		return domain.QueryResult{}, fmt.Errorf("unsupported MongoDB operation: %s", operation)
	}
}

func (e *QueryExecutor) executeMongoDBFind(
	ctx context.Context,
	collection *mongo.Collection,
	command mongoQueryCommand,
	one bool,
) (domain.QueryResult, error) {
	filter, err := mongoDocument(command.Filter)
	if err != nil {
		return domain.QueryResult{}, err
	}
	projection, err := mongoOptionalDocument(command.Projection)
	if err != nil {
		return domain.QueryResult{}, err
	}
	sort, err := mongoOptionalDocument(command.Sort)
	if err != nil {
		return domain.QueryResult{}, err
	}

	limit := command.Limit
	if limit <= 0 || limit > maxQueryRows {
		limit = maxQueryRows
	}
	if one {
		limit = 1
	}

	findOptions := options.Find().SetLimit(limit).SetSkip(command.Skip)
	if projection != nil {
		findOptions.SetProjection(projection)
	}
	if sort != nil {
		findOptions.SetSort(sort)
	}

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return domain.QueryResult{}, err
	}
	return mongoCursorResult(ctx, cursor)
}

func (e *QueryExecutor) executeMongoDBUpdate(
	ctx context.Context,
	collection *mongo.Collection,
	command mongoQueryCommand,
	many bool,
) (domain.QueryResult, error) {
	filter, err := mongoDocument(command.Filter)
	if err != nil {
		return domain.QueryResult{}, err
	}
	update, err := mongoDocument(command.Update)
	if err != nil {
		return domain.QueryResult{}, err
	}
	var result *mongo.UpdateResult
	if many {
		result, err = collection.UpdateMany(ctx, filter, update)
	} else {
		result, err = collection.UpdateOne(ctx, filter, update)
	}
	if err != nil {
		return domain.QueryResult{}, err
	}
	return domain.QueryResult{
		AffectedRows: result.ModifiedCount,
		Columns: []domain.QueryColumn{
			{Name: "matchedCount", DatabaseType: "Int64"},
			{Name: "modifiedCount", DatabaseType: "Int64"},
			{Name: "upsertedCount", DatabaseType: "Int64"},
			{Name: "upsertedId", DatabaseType: "Any"},
		},
		Rows: []map[string]any{{
			"matchedCount":  result.MatchedCount,
			"modifiedCount": result.ModifiedCount,
			"upsertedCount": result.UpsertedCount,
			"upsertedId":    normalizeMongoDBValue(result.UpsertedID),
		}},
	}, nil
}

func (e *QueryExecutor) executeMongoDBDelete(
	ctx context.Context,
	collection *mongo.Collection,
	command mongoQueryCommand,
	many bool,
) (domain.QueryResult, error) {
	filter, err := mongoDocument(command.Filter)
	if err != nil {
		return domain.QueryResult{}, err
	}
	var result *mongo.DeleteResult
	if many {
		result, err = collection.DeleteMany(ctx, filter)
	} else {
		result, err = collection.DeleteOne(ctx, filter)
	}
	if err != nil {
		return domain.QueryResult{}, err
	}
	return domain.QueryResult{
		AffectedRows: result.DeletedCount,
		Columns: []domain.QueryColumn{
			{Name: "deletedCount", DatabaseType: "Int64"},
		},
		Rows: []map[string]any{{
			"deletedCount": result.DeletedCount,
		}},
	}, nil
}

func (e *QueryExecutor) query(ctx context.Context, db *sql.DB, query string) (domain.QueryResult, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return domain.QueryResult{}, err
	}
	defer rows.Close()

	columnNames, err := rows.Columns()
	if err != nil {
		return domain.QueryResult{}, err
	}
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return domain.QueryResult{}, err
	}

	columns := make([]domain.QueryColumn, 0, len(columnNames))
	for index, name := range columnNames {
		databaseType := ""
		if index < len(columnTypes) {
			databaseType = columnTypes[index].DatabaseTypeName()
		}
		columns = append(columns, domain.QueryColumn{
			Name:         name,
			DatabaseType: databaseType,
		})
	}

	resultRows := make([]map[string]any, 0)
	for rows.Next() {
		if len(resultRows) >= maxQueryRows {
			break
		}

		values := make([]any, len(columnNames))
		pointers := make([]any, len(columnNames))
		for index := range values {
			pointers[index] = &values[index]
		}
		if err := rows.Scan(pointers...); err != nil {
			return domain.QueryResult{}, err
		}

		row := make(map[string]any, len(columnNames))
		for index, name := range columnNames {
			row[name] = normalizeValue(values[index])
		}
		resultRows = append(resultRows, row)
	}
	if err := rows.Err(); err != nil {
		return domain.QueryResult{}, err
	}

	return domain.QueryResult{
		Columns: columns,
		Rows:    resultRows,
	}, nil
}

func mongoCursorResult(ctx context.Context, cursor *mongo.Cursor) (domain.QueryResult, error) {
	defer cursor.Close(ctx)

	rows := make([]map[string]any, 0)
	for cursor.Next(ctx) {
		if len(rows) >= maxQueryRows {
			break
		}
		var document bson.M
		if err := cursor.Decode(&document); err != nil {
			return domain.QueryResult{}, err
		}
		rows = append(rows, normalizeMongoDBDocument(document))
	}
	if err := cursor.Err(); err != nil {
		return domain.QueryResult{}, err
	}
	return mongoRowsResult(rows), nil
}

func mongoRowsResult(rows []map[string]any) domain.QueryResult {
	return domain.QueryResult{
		Columns: mongoQueryColumns(rows),
		Rows:    rows,
	}
}

func mongoQueryColumns(rows []map[string]any) []domain.QueryColumn {
	names := make([]string, 0)
	seen := make(map[string]bool)
	for _, row := range rows {
		for name := range row {
			if seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}
	sortMongoColumnNames(names)

	columns := make([]domain.QueryColumn, 0, len(names))
	for _, name := range names {
		columns = append(columns, domain.QueryColumn{
			Name:         name,
			DatabaseType: mongoQueryColumnType(rows, name),
		})
	}
	return columns
}

func sortMongoColumnNames(names []string) {
	sort.SliceStable(names, func(left, right int) bool {
		if names[left] == "_id" {
			return true
		}
		if names[right] == "_id" {
			return false
		}
		return names[left] < names[right]
	})
}

func mongoQueryColumnType(rows []map[string]any, name string) string {
	for _, row := range rows {
		value, ok := row[name]
		if !ok || value == nil {
			continue
		}
		return mongoDBValueType(value)
	}
	return ""
}

func mongoDocument(raw json.RawMessage) (bson.D, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return bson.D{}, nil
	}
	var document bson.D
	if err := bson.UnmarshalExtJSON(raw, false, &document); err != nil {
		return nil, err
	}
	return document, nil
}

func mongoOptionalDocument(raw json.RawMessage) (bson.D, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	return mongoDocument(raw)
}

func mongoPipeline(raw json.RawMessage) (mongo.Pipeline, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return mongo.Pipeline{}, nil
	}
	var pipeline mongo.Pipeline
	if err := bson.UnmarshalExtJSON(raw, false, &pipeline); err != nil {
		return nil, err
	}
	return pipeline, nil
}

func returnsRows(query string) bool {
	keyword := firstKeyword(query)
	switch keyword {
	case "select", "show", "describe", "desc", "explain", "with", "pragma":
		return true
	default:
		return false
	}
}

func firstKeyword(query string) string {
	trimmed := strings.TrimSpace(query)
	for strings.HasPrefix(trimmed, "--") {
		lineEnd := strings.IndexByte(trimmed, '\n')
		if lineEnd == -1 {
			return ""
		}
		trimmed = strings.TrimSpace(trimmed[lineEnd+1:])
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return ""
	}
	return strings.ToLower(fields[0])
}

func normalizeValue(value any) any {
	switch typed := value.(type) {
	case nil:
		return nil
	case []byte:
		return string(typed)
	case time.Time:
		return typed.Format(time.RFC3339Nano)
	default:
		return fmt.Sprint(typed)
	}
}
