package datasource

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type ObjectBrowser struct{}

func NewObjectBrowser() *ObjectBrowser {
	return &ObjectBrowser{}
}

func (b *ObjectBrowser) ListObjects(ctx context.Context, dataSource domain.DataSource) ([]domain.DatabaseObject, error) {
	if dataSource.Driver == domain.DriverMongoDB {
		return b.listMongoDBObjects(ctx, dataSource)
	}
	if dataSource.Driver == domain.DriverRedis {
		return []domain.DatabaseObject{}, nil
	}

	driverName, dsn, err := buildDSN(dataSource)
	if err != nil {
		return nil, err
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	switch dataSource.Driver {
	case domain.DriverMySQL:
		return b.listMySQLObjects(timeoutCtx, db, dataSource.Database)
	case domain.DriverPostgreSQL:
		return b.listPostgreSQLObjects(timeoutCtx, db)
	case domain.DriverSQLite:
		return b.listSQLiteObjects(timeoutCtx, db)
	default:
		return nil, fmt.Errorf("unsupported driver: %s", dataSource.Driver)
	}
}

func (b *ObjectBrowser) GetObjectDataResult(
	ctx context.Context,
	dataSource domain.DataSource,
	request domain.ObjectDataResultRequest,
) (domain.ObjectDataResult, error) {
	if dataSource.Driver == domain.DriverMongoDB {
		return b.getMongoDBObjectDataResult(ctx, dataSource, request)
	}
	if dataSource.Driver == domain.DriverRedis {
		return domain.ObjectDataResult{}, fmt.Errorf("Redis data is handled by the Redis key browser")
	}

	driverName, dsn, err := buildDSN(dataSource)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	defer db.Close()

	columns, err := b.listObjectColumns(timeoutCtx, db, dataSource.Driver, request.Object)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	if len(columns) == 0 {
		return domain.ObjectDataResult{}, fmt.Errorf("object not found or has no columns")
	}

	return b.queryObjectDataResult(timeoutCtx, db, dataSource.Driver, request, columns)
}

func (b *ObjectBrowser) GetObjectStructure(
	ctx context.Context,
	dataSource domain.DataSource,
	object domain.DatabaseObject,
) (domain.DatabaseObjectStructure, error) {
	if dataSource.Driver == domain.DriverMongoDB {
		return b.getMongoDBObjectStructure(ctx, dataSource, object)
	}
	if dataSource.Driver == domain.DriverRedis {
		return domain.DatabaseObjectStructure{}, fmt.Errorf("Redis has no fixed object structure")
	}

	driverName, dsn, err := buildDSN(dataSource)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	defer db.Close()

	switch dataSource.Driver {
	case domain.DriverMySQL:
		return b.getMySQLObjectStructure(timeoutCtx, db, object)
	case domain.DriverPostgreSQL:
		return b.getPostgreSQLObjectStructure(timeoutCtx, db, object)
	case domain.DriverSQLite:
		return b.getSQLiteObjectStructure(timeoutCtx, db, object)
	default:
		return domain.DatabaseObjectStructure{}, fmt.Errorf("unsupported driver: %s", dataSource.Driver)
	}
}

func (b *ObjectBrowser) listMySQLObjects(ctx context.Context, db *sql.DB, database string) ([]domain.DatabaseObject, error) {
	const query = `
		SELECT table_schema, table_name, table_type
		FROM information_schema.tables
		WHERE table_schema = COALESCE(NULLIF(?, ''), DATABASE())
		ORDER BY table_type, table_name
	`
	rows, err := db.QueryContext(ctx, query, database)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanDatabaseObjects(rows, func(tableType string) domain.DatabaseObjectType {
		if tableType == "VIEW" {
			return domain.DatabaseObjectTypeView
		}
		return domain.DatabaseObjectTypeTable
	})
}

func (b *ObjectBrowser) listPostgreSQLObjects(ctx context.Context, db *sql.DB) ([]domain.DatabaseObject, error) {
	const query = `
		SELECT schemaname, tablename, 'BASE TABLE'
		FROM pg_catalog.pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		UNION ALL
		SELECT schemaname, viewname, 'VIEW'
		FROM pg_catalog.pg_views
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY 1, 3, 2
	`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanDatabaseObjects(rows, func(tableType string) domain.DatabaseObjectType {
		if tableType == "VIEW" {
			return domain.DatabaseObjectTypeView
		}
		return domain.DatabaseObjectTypeTable
	})
}

func (b *ObjectBrowser) listSQLiteObjects(ctx context.Context, db *sql.DB) ([]domain.DatabaseObject, error) {
	const query = `
		SELECT 'main', name, type
		FROM sqlite_schema
		WHERE type IN ('table', 'view')
			AND name NOT LIKE 'sqlite_%'
		ORDER BY type, name
	`
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanDatabaseObjects(rows, func(objectType string) domain.DatabaseObjectType {
		if objectType == "view" {
			return domain.DatabaseObjectTypeView
		}
		return domain.DatabaseObjectTypeTable
	})
}

func (b *ObjectBrowser) listMongoDBObjects(ctx context.Context, dataSource domain.DataSource) ([]domain.DatabaseObject, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(buildMongoDBURI(dataSource)))
	if err != nil {
		return nil, err
	}
	defer client.Disconnect(context.Background())

	databaseName := mongoDatabaseName(dataSource)
	names, err := client.Database(databaseName).ListCollectionNames(timeoutCtx, bson.D{})
	if err != nil {
		return nil, err
	}
	sort.Strings(names)

	items := make([]domain.DatabaseObject, 0, len(names))
	for _, name := range names {
		items = append(items, newMongoDBCollectionObject(databaseName, name))
	}
	return items, nil
}

func (b *ObjectBrowser) listObjectColumns(
	ctx context.Context,
	db *sql.DB,
	driver domain.Driver,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectColumn, error) {
	switch driver {
	case domain.DriverMySQL:
		return b.listMySQLObjectColumns(ctx, db, object)
	case domain.DriverPostgreSQL:
		return b.listPostgreSQLObjectColumns(ctx, db, object)
	case domain.DriverSQLite:
		return b.listSQLiteObjectColumns(ctx, db, object)
	default:
		return nil, fmt.Errorf("unsupported driver: %s", driver)
	}
}

func (b *ObjectBrowser) listMySQLObjectColumns(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectColumn, error) {
	const query = `
		SELECT
			c.column_name,
			c.column_type,
			EXISTS (
				SELECT 1
				FROM information_schema.statistics s
				WHERE s.table_schema = c.table_schema
					AND s.table_name = c.table_name
					AND s.column_name = c.column_name
			) AS is_indexed,
			c.column_key IN ('PRI', 'UNI') AS is_key,
			c.column_key = 'PRI' AS is_primary,
			EXISTS (
				SELECT 1
				FROM information_schema.statistics single_s
				WHERE single_s.table_schema = c.table_schema
					AND single_s.table_name = c.table_name
					AND single_s.column_name = c.column_name
					AND (
						SELECT COUNT(*)
						FROM information_schema.statistics count_s
						WHERE count_s.table_schema = single_s.table_schema
							AND count_s.table_name = single_s.table_name
							AND count_s.index_name = single_s.index_name
					) = 1
			) AS is_single_column_index,
			EXISTS (
				SELECT 1
				FROM information_schema.statistics unique_s
				WHERE unique_s.table_schema = c.table_schema
					AND unique_s.table_name = c.table_name
					AND unique_s.column_name = c.column_name
					AND unique_s.non_unique = 0
					AND (
						SELECT COUNT(*)
						FROM information_schema.statistics count_s
						WHERE count_s.table_schema = unique_s.table_schema
							AND count_s.table_name = unique_s.table_name
							AND count_s.index_name = unique_s.index_name
					) = 1
			) AS is_unique_cursor_key
		FROM information_schema.columns c
		WHERE c.table_schema = ?
			AND c.table_name = ?
		ORDER BY c.ordinal_position
	`
	rows, err := db.QueryContext(ctx, query, object.Schema, object.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDatabaseObjectColumns(rows)
}

func (b *ObjectBrowser) listPostgreSQLObjectColumns(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectColumn, error) {
	const query = `
		SELECT
			a.attname,
			pg_catalog.format_type(a.atttypid, a.atttypmod),
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_index i
				WHERE i.indrelid = t.oid
					AND a.attnum = ANY(i.indkey)
			) AS is_indexed,
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_index i
				WHERE i.indrelid = t.oid
					AND a.attnum = ANY(i.indkey)
					AND (i.indisprimary OR i.indisunique)
			) AS is_key,
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_index i
				WHERE i.indrelid = t.oid
					AND a.attnum = ANY(i.indkey)
					AND i.indisprimary
			) AS is_primary,
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_index i
				WHERE i.indrelid = t.oid
					AND a.attnum = ANY(i.indkey)
					AND i.indnatts = 1
			) AS is_single_column_index,
			EXISTS (
				SELECT 1
				FROM pg_catalog.pg_index i
				WHERE i.indrelid = t.oid
					AND a.attnum = ANY(i.indkey)
					AND i.indnatts = 1
					AND i.indisunique
			) AS is_unique_cursor_key
		FROM pg_catalog.pg_attribute a
		JOIN pg_catalog.pg_class t ON t.oid = a.attrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = t.relnamespace
		WHERE n.nspname = $1
			AND t.relname = $2
			AND a.attnum > 0
			AND NOT a.attisdropped
		ORDER BY a.attnum
	`
	rows, err := db.QueryContext(ctx, query, object.Schema, object.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDatabaseObjectColumns(rows)
}

func (b *ObjectBrowser) listSQLiteObjectColumns(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectColumn, error) {
	structureColumns, err := b.listSQLiteStructureColumns(ctx, db, object)
	if err != nil {
		return nil, err
	}
	indexes, _ := b.listSQLiteStructureIndexes(ctx, db, object)

	indexedColumns := make(map[string]bool)
	uniqueSingleColumns := make(map[string]bool)
	for _, index := range indexes {
		for _, column := range index.Columns {
			indexedColumns[column] = true
		}
		if index.Unique && len(index.Columns) == 1 {
			uniqueSingleColumns[index.Columns[0]] = true
		}
	}

	items := make([]domain.DatabaseObjectColumn, 0, len(structureColumns))
	for _, column := range structureColumns {
		isPrimary := sqliteColumnIsPrimary(ctx, db, object, column.Name)
		isKey := isPrimary || uniqueSingleColumns[column.Name]
		items = append(items, domain.DatabaseObjectColumn{
			Path:                column.Path,
			Name:                column.Name,
			DisplayName:         column.DisplayName,
			DataType:            column.DataType,
			DatabaseType:        column.DatabaseType,
			IsIndexed:           indexedColumns[column.Name] || isPrimary,
			IsKey:               isKey,
			IsPrimary:           isPrimary,
			IsSingleColumnIndex: uniqueSingleColumns[column.Name] || isPrimary,
			IsUniqueCursorKey:   uniqueSingleColumns[column.Name] || isPrimary,
		})
	}
	return items, nil
}

func (b *ObjectBrowser) getMySQLObjectStructure(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) (domain.DatabaseObjectStructure, error) {
	columns, err := b.listMySQLStructureColumns(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	if len(columns) == 0 {
		return domain.DatabaseObjectStructure{}, fmt.Errorf("object not found or has no columns")
	}
	indexes, err := b.listMySQLStructureIndexes(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	keys, err := b.listMySQLStructureKeys(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	return domain.DatabaseObjectStructure{
		Object:       normalizeDataObject(object),
		Fields:       columns,
		Columns:      columns,
		Indexes:      indexes,
		Keys:         keys,
		Capabilities: relationalObjectCapabilities(),
	}, nil
}

func (b *ObjectBrowser) listMySQLStructureColumns(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureColumn, error) {
	const query = `
		SELECT column_name, column_type, is_nullable = 'YES', column_default, ordinal_position
		FROM information_schema.columns
		WHERE table_schema = ?
			AND table_name = ?
		ORDER BY ordinal_position
	`
	rows, err := db.QueryContext(ctx, query, object.Schema, object.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStructureColumns(rows)
}

func (b *ObjectBrowser) listMySQLStructureIndexes(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureIndex, error) {
	const query = `
		SELECT index_name, column_name, non_unique = 0, index_name = 'PRIMARY', seq_in_index
		FROM information_schema.statistics
		WHERE table_schema = ?
			AND table_name = ?
		ORDER BY index_name, seq_in_index
	`
	rows, err := db.QueryContext(ctx, query, object.Schema, object.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStructureIndexes(rows)
}

func (b *ObjectBrowser) listMySQLStructureKeys(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureKey, error) {
	const query = `
		SELECT
			tc.constraint_name,
			tc.constraint_type,
			kcu.column_name,
			COALESCE(kcu.referenced_table_schema, ''),
			COALESCE(kcu.referenced_table_name, ''),
			COALESCE(kcu.referenced_column_name, ''),
			kcu.ordinal_position
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON kcu.constraint_schema = tc.constraint_schema
			AND kcu.constraint_name = tc.constraint_name
			AND kcu.table_schema = tc.table_schema
			AND kcu.table_name = tc.table_name
		WHERE tc.table_schema = ?
			AND tc.table_name = ?
		ORDER BY tc.constraint_name, kcu.ordinal_position
	`
	rows, err := db.QueryContext(ctx, query, object.Schema, object.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStructureKeys(rows)
}

func (b *ObjectBrowser) getPostgreSQLObjectStructure(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) (domain.DatabaseObjectStructure, error) {
	columns, err := b.listPostgreSQLStructureColumns(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	if len(columns) == 0 {
		return domain.DatabaseObjectStructure{}, fmt.Errorf("object not found or has no columns")
	}
	indexes, err := b.listPostgreSQLStructureIndexes(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	keys, err := b.listPostgreSQLStructureKeys(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	return domain.DatabaseObjectStructure{
		Object:       normalizeDataObject(object),
		Fields:       columns,
		Columns:      columns,
		Indexes:      indexes,
		Keys:         keys,
		Capabilities: relationalObjectCapabilities(),
	}, nil
}

func (b *ObjectBrowser) getSQLiteObjectStructure(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) (domain.DatabaseObjectStructure, error) {
	columns, err := b.listSQLiteStructureColumns(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	if len(columns) == 0 {
		return domain.DatabaseObjectStructure{}, fmt.Errorf("object not found or has no columns")
	}
	indexes, err := b.listSQLiteStructureIndexes(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	keys, err := b.listSQLiteStructureKeys(ctx, db, object)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	return domain.DatabaseObjectStructure{
		Object:       normalizeDataObject(object),
		Fields:       columns,
		Columns:      columns,
		Indexes:      indexes,
		Keys:         keys,
		Capabilities: relationalObjectCapabilities(),
	}, nil
}

func (b *ObjectBrowser) listSQLiteStructureColumns(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureColumn, error) {
	query := fmt.Sprintf("PRAGMA %s.table_xinfo(%s)", sqliteSchemaName(object), sqliteStringLiteral(object.Name))
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.DatabaseObjectStructureColumn, 0)
	for rows.Next() {
		var cid int
		var name string
		var columnType string
		var notNull int
		var defaultValue sql.NullString
		var primaryKeyPosition int
		var hidden int
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKeyPosition, &hidden); err != nil {
			return nil, err
		}
		if hidden != 0 {
			continue
		}
		items = append(items, domain.DatabaseObjectStructureColumn{
			Path:         name,
			Name:         name,
			DisplayName:  name,
			DataType:     columnType,
			DatabaseType: columnType,
			Nullable:     notNull == 0 && primaryKeyPosition == 0,
			DefaultValue: nullableString(defaultValue),
			Position:     cid + 1,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (b *ObjectBrowser) listSQLiteStructureIndexes(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureIndex, error) {
	query := fmt.Sprintf("PRAGMA %s.index_list(%s)", sqliteSchemaName(object), sqliteStringLiteral(object.Name))
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.DatabaseObjectStructureIndex, 0)
	for rows.Next() {
		var seq int
		var name string
		var unique int
		var origin string
		var partial int
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			return nil, err
		}
		columns, err := sqliteIndexColumns(ctx, db, object, name)
		if err != nil {
			return nil, err
		}
		items = append(items, domain.DatabaseObjectStructureIndex{
			Name:    name,
			Columns: columns,
			Unique:  unique != 0,
			Primary: origin == "pk",
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (b *ObjectBrowser) listSQLiteStructureKeys(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureKey, error) {
	keys := make([]domain.DatabaseObjectStructureKey, 0)
	columns, err := b.listSQLiteStructureColumns(ctx, db, object)
	if err != nil {
		return nil, err
	}
	primaryColumns := make([]string, 0)
	for _, column := range columns {
		if sqliteColumnIsPrimary(ctx, db, object, column.Name) {
			primaryColumns = append(primaryColumns, column.Name)
		}
	}
	if len(primaryColumns) > 0 {
		keys = append(keys, domain.DatabaseObjectStructureKey{
			Name:    "PRIMARY",
			Type:    "PRIMARY KEY",
			Columns: primaryColumns,
		})
	}

	query := fmt.Sprintf("PRAGMA %s.foreign_key_list(%s)", sqliteSchemaName(object), sqliteStringLiteral(object.Name))
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return keys, nil
	}
	defer rows.Close()

	fksByID := make(map[int]*domain.DatabaseObjectStructureKey)
	order := make([]int, 0)
	for rows.Next() {
		var id int
		var seq int
		var referencedTable string
		var fromColumn string
		var toColumn string
		var onUpdate string
		var onDelete string
		var match string
		if err := rows.Scan(&id, &seq, &referencedTable, &fromColumn, &toColumn, &onUpdate, &onDelete, &match); err != nil {
			return keys, nil
		}
		key := fksByID[id]
		if key == nil {
			key = &domain.DatabaseObjectStructureKey{
				Name:              fmt.Sprintf("fk_%d", id),
				Type:              "FOREIGN KEY",
				Columns:           make([]string, 0),
				ReferencedSchema:  sqliteSchemaName(object),
				ReferencedObject:  referencedTable,
				ReferencedColumns: make([]string, 0),
			}
			fksByID[id] = key
			order = append(order, id)
		}
		key.Columns = append(key.Columns, fromColumn)
		key.ReferencedColumns = append(key.ReferencedColumns, toColumn)
	}
	sort.Ints(order)
	for _, id := range order {
		keys = append(keys, *fksByID[id])
	}
	return keys, nil
}

func (b *ObjectBrowser) listPostgreSQLStructureColumns(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureColumn, error) {
	const query = `
		SELECT
			a.attname,
			pg_catalog.format_type(a.atttypid, a.atttypmod),
			NOT a.attnotnull,
			pg_catalog.pg_get_expr(def.adbin, def.adrelid),
			a.attnum
		FROM pg_catalog.pg_attribute a
		JOIN pg_catalog.pg_class t ON t.oid = a.attrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = t.relnamespace
		LEFT JOIN pg_catalog.pg_attrdef def ON def.adrelid = a.attrelid AND def.adnum = a.attnum
		WHERE n.nspname = $1
			AND t.relname = $2
			AND a.attnum > 0
			AND NOT a.attisdropped
		ORDER BY a.attnum
	`
	rows, err := db.QueryContext(ctx, query, object.Schema, object.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStructureColumns(rows)
}

func (b *ObjectBrowser) listPostgreSQLStructureIndexes(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureIndex, error) {
	const query = `
		SELECT
			i.relname,
			a.attname,
			ix.indisunique,
			ix.indisprimary,
			keys.ordinality
		FROM pg_catalog.pg_class t
		JOIN pg_catalog.pg_namespace n ON n.oid = t.relnamespace
		JOIN pg_catalog.pg_index ix ON ix.indrelid = t.oid
		JOIN pg_catalog.pg_class i ON i.oid = ix.indexrelid
		JOIN LATERAL unnest(ix.indkey) WITH ORDINALITY AS keys(attnum, ordinality) ON true
		JOIN pg_catalog.pg_attribute a ON a.attrelid = t.oid AND a.attnum = keys.attnum
		WHERE n.nspname = $1
			AND t.relname = $2
		ORDER BY i.relname, keys.ordinality
	`
	rows, err := db.QueryContext(ctx, query, object.Schema, object.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStructureIndexes(rows)
}

func (b *ObjectBrowser) listPostgreSQLStructureKeys(
	ctx context.Context,
	db *sql.DB,
	object domain.DatabaseObject,
) ([]domain.DatabaseObjectStructureKey, error) {
	const query = `
		SELECT
			c.conname,
			CASE c.contype
				WHEN 'p' THEN 'PRIMARY KEY'
				WHEN 'u' THEN 'UNIQUE'
				WHEN 'f' THEN 'FOREIGN KEY'
				ELSE c.contype::text
			END,
			a.attname,
			COALESCE(ref_ns.nspname, ''),
			COALESCE(ref_t.relname, ''),
			COALESCE(ref_a.attname, ''),
			keys.ordinality
		FROM pg_catalog.pg_constraint c
		JOIN pg_catalog.pg_class t ON t.oid = c.conrelid
		JOIN pg_catalog.pg_namespace n ON n.oid = t.relnamespace
		JOIN LATERAL unnest(c.conkey) WITH ORDINALITY AS keys(attnum, ordinality) ON true
		JOIN pg_catalog.pg_attribute a ON a.attrelid = t.oid AND a.attnum = keys.attnum
		LEFT JOIN pg_catalog.pg_class ref_t ON ref_t.oid = c.confrelid
		LEFT JOIN pg_catalog.pg_namespace ref_ns ON ref_ns.oid = ref_t.relnamespace
		LEFT JOIN LATERAL unnest(c.confkey) WITH ORDINALITY AS ref_keys(attnum, ordinality)
			ON ref_keys.ordinality = keys.ordinality
		LEFT JOIN pg_catalog.pg_attribute ref_a ON ref_a.attrelid = ref_t.oid AND ref_a.attnum = ref_keys.attnum
		WHERE n.nspname = $1
			AND t.relname = $2
			AND c.contype IN ('p', 'u', 'f')
		ORDER BY c.conname, keys.ordinality
	`
	rows, err := db.QueryContext(ctx, query, object.Schema, object.Name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStructureKeys(rows)
}

func (b *ObjectBrowser) getMongoDBObjectStructure(
	ctx context.Context,
	dataSource domain.DataSource,
	object domain.DatabaseObject,
) (domain.DatabaseObjectStructure, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(buildMongoDBURI(dataSource)))
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	defer client.Disconnect(context.Background())

	object = normalizeDataObject(object)
	collection := client.Database(mongoObjectDatabaseName(dataSource, object)).Collection(object.Name)
	fields, err := inferMongoDBFields(timeoutCtx, collection, 100)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}
	indexes, err := listMongoDBIndexes(timeoutCtx, collection)
	if err != nil {
		return domain.DatabaseObjectStructure{}, err
	}

	return domain.DatabaseObjectStructure{
		Object:       normalizeDataObject(object),
		Fields:       fields,
		Columns:      fields,
		Indexes:      indexes,
		Keys:         mongoDBKeys(indexes),
		Capabilities: mongoDBObjectCapabilities(),
	}, nil
}

func (b *ObjectBrowser) getMongoDBObjectDataResult(
	ctx context.Context,
	dataSource domain.DataSource,
	request domain.ObjectDataResultRequest,
) (domain.ObjectDataResult, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(buildMongoDBURI(dataSource)))
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	defer client.Disconnect(context.Background())

	object := normalizeDataObject(request.Object)
	collection := client.Database(mongoObjectDatabaseName(dataSource, object)).Collection(object.Name)
	fields, err := inferMongoDBObjectFields(timeoutCtx, collection, request.PageSize+1)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}

	sortColumn := request.SortColumn
	sortDirection := request.SortDirection
	if sortColumn == "" && sortDirection == "" {
		sortColumn = "_id"
		sortDirection = "asc"
	}
	sortOrder := 1
	if sortDirection == "desc" {
		sortOrder = -1
	}

	findOptions := options.Find().
		SetLimit(int64(request.PageSize + 1)).
		SetSkip(int64(request.Offset))
	if sortColumn != "" && sortDirection != "" {
		findOptions.SetSort(bson.D{{Key: sortColumn, Value: sortOrder}})
	}

	cursor, err := collection.Find(timeoutCtx, bson.D{}, findOptions)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	defer cursor.Close(timeoutCtx)

	rows := make([]map[string]any, 0, request.PageSize+1)
	for cursor.Next(timeoutCtx) {
		if len(rows) >= request.PageSize+1 {
			break
		}
		var document bson.M
		if err := cursor.Decode(&document); err != nil {
			return domain.ObjectDataResult{}, err
		}
		rows = append(rows, normalizeMongoDBDocument(document))
	}
	if err := cursor.Err(); err != nil {
		return domain.ObjectDataResult{}, err
	}

	hasNext := len(rows) > request.PageSize
	if hasNext {
		rows = rows[:request.PageSize]
	}

	return domain.ObjectDataResult{
		Shape:          domain.DataShapeDocument,
		Fields:         fields,
		Columns:        fields,
		Rows:           rows,
		PageSize:       request.PageSize,
		Offset:         request.Offset,
		PagingStrategy: "offset",
		SortColumn:     sortColumn,
		SortDirection:  sortDirection,
		CanGoNext:      hasNext,
		CanGoPrevious:  request.Offset > 0,
	}, nil
}

func (b *ObjectBrowser) queryObjectDataResult(
	ctx context.Context,
	db *sql.DB,
	driver domain.Driver,
	request domain.ObjectDataResultRequest,
	columns []domain.DatabaseObjectColumn,
) (domain.ObjectDataResult, error) {
	columnByName := make(map[string]domain.DatabaseObjectColumn, len(columns))
	for _, column := range columns {
		columnByName[column.Name] = column
	}
	if request.SortColumn == "" && request.SortDirection == "" {
		if defaultColumn := defaultSortColumn(columns); defaultColumn != "" {
			request.SortColumn = defaultColumn
			request.SortDirection = "asc"
		}
	}

	sortColumn := columnByName[request.SortColumn]
	if request.SortColumn != "" && sortColumn.Name == "" {
		return domain.ObjectDataResult{}, fmt.Errorf("unknown sort column: %s", request.SortColumn)
	}
	hasSort := request.SortColumn != "" && sortColumn.Name != "" && request.SortDirection != ""
	canUseCursor := hasSort && sortColumn.IsUniqueCursorKey
	if hasSort && !canUseCursor {
		return b.queryOffsetObjectDataResult(ctx, db, driver, request, columns)
	}
	if canUseCursor {
		return b.queryCursorObjectDataResult(ctx, db, driver, request, columns, sortColumn)
	}
	return b.queryOffsetObjectDataResult(ctx, db, driver, request, columns)
}

func (b *ObjectBrowser) queryOffsetObjectDataResult(
	ctx context.Context,
	db *sql.DB,
	driver domain.Driver,
	request domain.ObjectDataResultRequest,
	columns []domain.DatabaseObjectColumn,
) (domain.ObjectDataResult, error) {
	query := fmt.Sprintf(
		"SELECT * FROM %s",
		qualifiedObjectName(driver, request.Object),
	)
	if request.SortColumn != "" && request.SortDirection != "" {
		query += fmt.Sprintf(
			" ORDER BY %s %s",
			quoteIdentifier(driver, request.SortColumn),
			strings.ToUpper(request.SortDirection),
		)
	}
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", request.PageSize+1, request.Offset)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	defer rows.Close()

	resultRows, err := scanRows(rows, request.PageSize+1)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	hasNext := len(resultRows) > request.PageSize
	if hasNext {
		resultRows = resultRows[:request.PageSize]
	}

	return domain.ObjectDataResult{
		Shape:          domain.DataShapeTabular,
		Fields:         columns,
		Columns:        columns,
		Rows:           resultRows,
		PageSize:       request.PageSize,
		Offset:         request.Offset,
		PagingStrategy: "offset",
		SortColumn:     request.SortColumn,
		SortDirection:  request.SortDirection,
		CanGoNext:      hasNext,
		CanGoPrevious:  request.Offset > 0,
	}, nil
}

func (b *ObjectBrowser) queryCursorObjectDataResult(
	ctx context.Context,
	db *sql.DB,
	driver domain.Driver,
	request domain.ObjectDataResultRequest,
	columns []domain.DatabaseObjectColumn,
	sortColumn domain.DatabaseObjectColumn,
) (domain.ObjectDataResult, error) {
	orderDirection := request.SortDirection
	operator := ""
	args := make([]any, 0, 1)
	if request.Cursor != "" {
		operator = cursorOperator(request.SortDirection, request.Direction)
		args = append(args, request.Cursor)
		if request.Direction == "previous" {
			orderDirection = reverseDirection(request.SortDirection)
		}
	}

	query := fmt.Sprintf("SELECT * FROM %s", qualifiedObjectName(driver, request.Object))
	if operator != "" {
		query += fmt.Sprintf(
			" WHERE %s %s %s",
			quoteIdentifier(driver, sortColumn.Name),
			operator,
			placeholder(driver, 1),
		)
	}
	query += fmt.Sprintf(
		" ORDER BY %s %s LIMIT %d",
		quoteIdentifier(driver, sortColumn.Name),
		strings.ToUpper(orderDirection),
		request.PageSize+1,
	)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	defer rows.Close()

	resultRows, err := scanRows(rows, request.PageSize+1)
	if err != nil {
		return domain.ObjectDataResult{}, err
	}
	hasMore := len(resultRows) > request.PageSize
	if hasMore {
		resultRows = resultRows[:request.PageSize]
	}
	if request.Direction == "previous" {
		reverseRows(resultRows)
	}

	previousCursor, nextCursor := pageCursors(resultRows, sortColumn.Name)
	return domain.ObjectDataResult{
		Shape:          domain.DataShapeTabular,
		Fields:         columns,
		Columns:        columns,
		Rows:           resultRows,
		PageSize:       request.PageSize,
		Offset:         request.Offset,
		PagingStrategy: "cursor",
		SortColumn:     sortColumn.Name,
		SortDirection:  request.SortDirection,
		CanGoNext:      hasMore || request.Direction == "previous",
		CanGoPrevious:  request.Cursor != "",
		NextCursor:     nextCursor,
		PreviousCursor: previousCursor,
	}, nil
}

func scanDatabaseObjects(
	rows *sql.Rows,
	resolveType func(string) domain.DatabaseObjectType,
) ([]domain.DatabaseObject, error) {
	items := make([]domain.DatabaseObject, 0)
	for rows.Next() {
		var schema string
		var name string
		var tableType string
		if err := rows.Scan(&schema, &name, &tableType); err != nil {
			return nil, err
		}
		items = append(items, newRelationalObject(schema, name, resolveType(tableType)))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func scanDatabaseObjectColumns(rows *sql.Rows) ([]domain.DatabaseObjectColumn, error) {
	items := make([]domain.DatabaseObjectColumn, 0)
	for rows.Next() {
		var item domain.DatabaseObjectColumn
		if err := rows.Scan(
			&item.Name,
			&item.DatabaseType,
			&item.IsIndexed,
			&item.IsKey,
			&item.IsPrimary,
			&item.IsSingleColumnIndex,
			&item.IsUniqueCursorKey,
		); err != nil {
			return nil, err
		}
		item.Path = item.Name
		item.DisplayName = item.Name
		item.DataType = item.DatabaseType
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func scanStructureColumns(rows *sql.Rows) ([]domain.DatabaseObjectStructureColumn, error) {
	items := make([]domain.DatabaseObjectStructureColumn, 0)
	for rows.Next() {
		var item domain.DatabaseObjectStructureColumn
		var defaultValue sql.NullString
		if err := rows.Scan(
			&item.Name,
			&item.DatabaseType,
			&item.Nullable,
			&defaultValue,
			&item.Position,
		); err != nil {
			return nil, err
		}
		item.Path = item.Name
		item.DisplayName = item.Name
		item.DataType = item.DatabaseType
		item.DefaultValue = nullableString(defaultValue)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func scanStructureIndexes(rows *sql.Rows) ([]domain.DatabaseObjectStructureIndex, error) {
	indexesByName := make(map[string]*domain.DatabaseObjectStructureIndex)
	order := make([]string, 0)
	for rows.Next() {
		var name string
		var column string
		var unique bool
		var primary bool
		var position int
		if err := rows.Scan(&name, &column, &unique, &primary, &position); err != nil {
			return nil, err
		}
		index := indexesByName[name]
		if index == nil {
			index = &domain.DatabaseObjectStructureIndex{
				Name:    name,
				Columns: make([]string, 0),
				Unique:  unique,
				Primary: primary,
			}
			indexesByName[name] = index
			order = append(order, name)
		}
		index.Columns = append(index.Columns, column)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Strings(order)
	items := make([]domain.DatabaseObjectStructureIndex, 0, len(order))
	for _, name := range order {
		items = append(items, *indexesByName[name])
	}
	return items, nil
}

func scanStructureKeys(rows *sql.Rows) ([]domain.DatabaseObjectStructureKey, error) {
	keysByName := make(map[string]*domain.DatabaseObjectStructureKey)
	order := make([]string, 0)
	for rows.Next() {
		var name string
		var keyType string
		var column string
		var referencedSchema string
		var referencedObject string
		var referencedColumn string
		var position int
		if err := rows.Scan(
			&name,
			&keyType,
			&column,
			&referencedSchema,
			&referencedObject,
			&referencedColumn,
			&position,
		); err != nil {
			return nil, err
		}
		key := keysByName[name]
		if key == nil {
			key = &domain.DatabaseObjectStructureKey{
				Name:              name,
				Type:              keyType,
				Columns:           make([]string, 0),
				ReferencedSchema:  referencedSchema,
				ReferencedObject:  referencedObject,
				ReferencedColumns: make([]string, 0),
			}
			keysByName[name] = key
			order = append(order, name)
		}
		key.Columns = append(key.Columns, column)
		if referencedColumn != "" {
			key.ReferencedColumns = append(key.ReferencedColumns, referencedColumn)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Strings(order)
	items := make([]domain.DatabaseObjectStructureKey, 0, len(order))
	for _, name := range order {
		items = append(items, *keysByName[name])
	}
	return items, nil
}

func nullableString(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func defaultSortColumn(columns []domain.DatabaseObjectColumn) string {
	primaryColumn := ""
	primaryCount := 0
	for _, column := range columns {
		if column.IsPrimary {
			primaryCount++
			primaryColumn = column.Name
		}
	}
	if primaryCount == 1 {
		return primaryColumn
	}
	for _, column := range columns {
		if column.IsUniqueCursorKey {
			return column.Name
		}
	}
	return ""
}

func scanRows(rows *sql.Rows, maxRows int) ([]map[string]any, error) {
	columnNames, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	resultRows := make([]map[string]any, 0)
	for rows.Next() {
		if len(resultRows) >= maxRows {
			break
		}
		values := make([]any, len(columnNames))
		pointers := make([]any, len(columnNames))
		for index := range values {
			pointers[index] = &values[index]
		}
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(columnNames))
		for index, name := range columnNames {
			row[name] = normalizeValue(values[index])
		}
		resultRows = append(resultRows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return resultRows, nil
}

func qualifiedObjectName(driver domain.Driver, object domain.DatabaseObject) string {
	object = normalizeDataObject(object)
	if driver == domain.DriverSQLite && (object.Schema == "" || object.Schema == "main") {
		return quoteIdentifier(driver, object.Name)
	}
	if object.Schema == "" {
		return quoteIdentifier(driver, object.Name)
	}
	return quoteIdentifier(driver, object.Schema) + "." + quoteIdentifier(driver, object.Name)
}

func sqliteSchemaName(object domain.DatabaseObject) string {
	object = normalizeDataObject(object)
	schema := object.Schema
	if schema == "" {
		schema = "main"
	}
	return quoteIdentifier(domain.DriverSQLite, schema)
}

func sqliteStringLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func sqliteIndexColumns(ctx context.Context, db *sql.DB, object domain.DatabaseObject, indexName string) ([]string, error) {
	query := fmt.Sprintf("PRAGMA %s.index_info(%s)", sqliteSchemaName(object), sqliteStringLiteral(indexName))
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columnsBySeq := make(map[int]string)
	order := make([]int, 0)
	for rows.Next() {
		var seqno int
		var cid int
		var name string
		if err := rows.Scan(&seqno, &cid, &name); err != nil {
			return nil, err
		}
		if name == "" {
			continue
		}
		columnsBySeq[seqno] = name
		order = append(order, seqno)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Ints(order)
	columns := make([]string, 0, len(order))
	for _, seqno := range order {
		columns = append(columns, columnsBySeq[seqno])
	}
	return columns, nil
}

func sqliteColumnIsPrimary(ctx context.Context, db *sql.DB, object domain.DatabaseObject, columnName string) bool {
	query := fmt.Sprintf("PRAGMA %s.table_xinfo(%s)", sqliteSchemaName(object), sqliteStringLiteral(object.Name))
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return false
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name string
		var columnType string
		var notNull int
		var defaultValue sql.NullString
		var primaryKeyPosition int
		var hidden int
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKeyPosition, &hidden); err != nil {
			return false
		}
		if name == columnName && primaryKeyPosition > 0 {
			return true
		}
	}
	return false
}

func newRelationalObject(schema string, name string, kind domain.ObjectKind) domain.DataObject {
	return domain.DataObject{
		Namespace:   schema,
		Schema:      schema,
		Name:        name,
		Kind:        kind,
		Type:        kind,
		DisplayName: name,
		Labels: map[string]string{
			"namespace": schema,
			"kind":      string(kind),
		},
	}
}

func newMongoDBCollectionObject(database string, name string) domain.DataObject {
	return domain.DataObject{
		Namespace:   database,
		Schema:      database,
		Name:        name,
		Kind:        domain.ObjectKindCollection,
		Type:        domain.ObjectKindCollection,
		DisplayName: name,
		Labels: map[string]string{
			"namespace": database,
			"kind":      string(domain.ObjectKindCollection),
		},
	}
}

func normalizeDataObject(object domain.DataObject) domain.DataObject {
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

func relationalObjectCapabilities() domain.ObjectCapabilities {
	return domain.ObjectCapabilities{
		DataShapes:              []domain.DataShape{domain.DataShapeTabular},
		SupportsFields:          true,
		SupportsIndexes:         true,
		SupportsKeys:            true,
		SupportsSchemaInference: false,
		SupportsCursorPaging:    true,
		SupportsOffsetPaging:    true,
	}
}

func mongoDBObjectCapabilities() domain.ObjectCapabilities {
	return domain.ObjectCapabilities{
		DataShapes:              []domain.DataShape{domain.DataShapeDocument},
		SupportsFields:          true,
		SupportsIndexes:         true,
		SupportsKeys:            true,
		SupportsSchemaInference: true,
		SupportsCursorPaging:    false,
		SupportsOffsetPaging:    true,
	}
}

func mongoDatabaseName(dataSource domain.DataSource) string {
	if dataSource.Database != "" {
		return dataSource.Database
	}
	return "test"
}

func mongoObjectDatabaseName(dataSource domain.DataSource, object domain.DataObject) string {
	object = normalizeDataObject(object)
	if object.Namespace != "" {
		return object.Namespace
	}
	return mongoDatabaseName(dataSource)
}

func inferMongoDBObjectFields(
	ctx context.Context,
	collection *mongo.Collection,
	sampleSize int,
) ([]domain.DatabaseObjectColumn, error) {
	structureFields, err := inferMongoDBFields(ctx, collection, sampleSize)
	if err != nil {
		return nil, err
	}
	fields := make([]domain.DatabaseObjectColumn, 0, len(structureFields))
	for _, field := range structureFields {
		fields = append(fields, domain.DatabaseObjectColumn{
			Path:                field.Path,
			Name:                field.Name,
			DisplayName:         field.DisplayName,
			DataType:            field.DataType,
			DatabaseType:        field.DatabaseType,
			IsIndexed:           field.Name == "_id",
			IsKey:               field.Name == "_id",
			IsPrimary:           field.Name == "_id",
			IsSingleColumnIndex: field.Name == "_id",
			IsUniqueCursorKey:   field.Name == "_id",
		})
	}
	return fields, nil
}

func inferMongoDBFields(
	ctx context.Context,
	collection *mongo.Collection,
	sampleSize int,
) ([]domain.DatabaseObjectStructureColumn, error) {
	if sampleSize <= 0 {
		sampleSize = 100
	}
	cursor, err := collection.Find(ctx, bson.D{}, options.Find().SetLimit(int64(sampleSize)))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	fieldsByPath := make(map[string]*domain.DatabaseObjectStructureColumn)
	order := make([]string, 0)
	for cursor.Next(ctx) {
		var document bson.M
		if err := cursor.Decode(&document); err != nil {
			return nil, err
		}
		collectMongoDBFields("", document, fieldsByPath, &order)
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	if len(order) == 0 {
		order = append(order, "_id")
		fieldsByPath["_id"] = &domain.DatabaseObjectStructureColumn{
			Path:         "_id",
			Name:         "_id",
			DisplayName:  "_id",
			DataType:     "ObjectId",
			DatabaseType: "ObjectId",
			Nullable:     false,
			Position:     1,
		}
	}

	items := make([]domain.DatabaseObjectStructureColumn, 0, len(order))
	for index, path := range order {
		item := *fieldsByPath[path]
		item.Position = index + 1
		items = append(items, item)
	}
	return items, nil
}

func collectMongoDBFields(
	prefix string,
	document map[string]any,
	fieldsByPath map[string]*domain.DatabaseObjectStructureColumn,
	order *[]string,
) {
	keys := make([]string, 0, len(document))
	for key := range document {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := document[key]
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		if _, exists := fieldsByPath[path]; !exists {
			dataType := mongoDBValueType(value)
			fieldsByPath[path] = &domain.DatabaseObjectStructureColumn{
				Path:         path,
				Name:         path,
				DisplayName:  path,
				DataType:     dataType,
				DatabaseType: dataType,
				Nullable:     true,
			}
			*order = append(*order, path)
		}
		switch typed := value.(type) {
		case bson.M:
			collectMongoDBFields(path, typed, fieldsByPath, order)
		case bson.D:
			collectMongoDBFields(path, bsonDocumentMap(typed), fieldsByPath, order)
		case map[string]any:
			collectMongoDBFields(path, typed, fieldsByPath, order)
		}
	}
}

func listMongoDBIndexes(ctx context.Context, collection *mongo.Collection) ([]domain.DatabaseObjectStructureIndex, error) {
	cursor, err := collection.Indexes().List(ctx)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	indexes := make([]domain.DatabaseObjectStructureIndex, 0)
	for cursor.Next(ctx) {
		var raw bson.M
		if err := cursor.Decode(&raw); err != nil {
			return nil, err
		}
		name := stringFromBSON(raw["name"])
		columns := mongoDBIndexColumns(raw["key"])
		indexes = append(indexes, domain.DatabaseObjectStructureIndex{
			Name:    name,
			Columns: columns,
			Unique:  boolFromBSON(raw["unique"]) || name == "_id_",
			Primary: name == "_id_",
		})
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(indexes, func(left, right int) bool {
		return indexes[left].Name < indexes[right].Name
	})
	return indexes, nil
}

func mongoDBKeys(indexes []domain.DatabaseObjectStructureIndex) []domain.DatabaseObjectStructureKey {
	keys := make([]domain.DatabaseObjectStructureKey, 0)
	for _, index := range indexes {
		if !index.Primary && !index.Unique {
			continue
		}
		keyType := "UNIQUE"
		if index.Primary {
			keyType = "PRIMARY KEY"
		}
		keys = append(keys, domain.DatabaseObjectStructureKey{
			Name:              index.Name,
			Type:              keyType,
			Columns:           index.Columns,
			ReferencedColumns: make([]string, 0),
		})
	}
	return keys
}

func mongoDBIndexColumns(value any) []string {
	columns := make([]string, 0)
	switch typed := value.(type) {
	case bson.M:
		for key := range typed {
			columns = append(columns, key)
		}
	case bson.D:
		for _, element := range typed {
			columns = append(columns, element.Key)
		}
	case map[string]any:
		for key := range typed {
			columns = append(columns, key)
		}
	}
	sort.Strings(columns)
	return columns
}

func normalizeMongoDBDocument(document bson.M) map[string]any {
	out := make(map[string]any, len(document))
	for key, value := range document {
		out[key] = normalizeMongoDBValue(value)
	}
	return out
}

func normalizeMongoDBValue(value any) any {
	switch typed := value.(type) {
	case bson.ObjectID:
		return typed.Hex()
	case bson.DateTime:
		return typed.Time().Format(time.RFC3339)
	case bson.Decimal128:
		return typed.String()
	case bson.Timestamp:
		return fmt.Sprintf("%d:%d", typed.T, typed.I)
	case bson.Binary:
		return fmt.Sprintf("<binary subtype=%d length=%d>", typed.Subtype, len(typed.Data))
	case bson.Regex:
		return "/" + typed.Pattern + "/" + typed.Options
	case bson.M:
		out := make(map[string]any, len(typed))
		for key, value := range typed {
			out[key] = normalizeMongoDBValue(value)
		}
		return out
	case bson.D:
		out := make(map[string]any, len(typed))
		for _, element := range typed {
			out[element.Key] = normalizeMongoDBValue(element.Value)
		}
		return out
	case bson.A:
		out := make([]any, 0, len(typed))
		for _, value := range typed {
			out = append(out, normalizeMongoDBValue(value))
		}
		return out
	default:
		return value
	}
}

func mongoDBValueType(value any) string {
	switch typed := value.(type) {
	case nil:
		return "null"
	case bson.ObjectID:
		return "ObjectId"
	case bson.DateTime, time.Time:
		return "Date"
	case bson.Decimal128:
		return "Decimal128"
	case bson.Timestamp:
		return "Timestamp"
	case bson.Binary:
		return "Binary"
	case bson.Regex:
		return "Regex"
	case bson.M, bson.D, map[string]any:
		return "Object"
	case bson.A:
		return "Array"
	case string:
		return "String"
	case bool:
		return "Boolean"
	case int32:
		return "Int32"
	case int64, int:
		return "Int64"
	case float64:
		return "Double"
	default:
		return fmt.Sprintf("%T", typed)
	}
}

func boolFromBSON(value any) bool {
	typed, ok := value.(bool)
	return ok && typed
}

func quoteIdentifier(driver domain.Driver, value string) string {
	switch driver {
	case domain.DriverMySQL:
		return "`" + strings.ReplaceAll(value, "`", "``") + "`"
	default:
		return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
	}
}

func placeholder(driver domain.Driver, index int) string {
	if driver == domain.DriverPostgreSQL {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

func cursorOperator(sortDirection string, pageDirection string) string {
	if pageDirection == "previous" {
		if sortDirection == "desc" {
			return ">"
		}
		return "<"
	}
	if sortDirection == "desc" {
		return "<"
	}
	return ">"
}

func reverseDirection(direction string) string {
	if direction == "desc" {
		return "asc"
	}
	return "desc"
}

func pageCursors(rows []map[string]any, column string) (string, string) {
	if len(rows) == 0 {
		return "", ""
	}
	return fmt.Sprint(rows[0][column]), fmt.Sprint(rows[len(rows)-1][column])
}

func reverseRows(rows []map[string]any) {
	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
}
