package datasource

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Inspector struct{}

func NewInspector() *Inspector {
	return &Inspector{}
}

func (i *Inspector) GetSummary(ctx context.Context, dataSource domain.DataSource) (domain.DataSourceSummary, error) {
	if dataSource.Driver == domain.DriverMongoDB {
		return i.getMongoDBSummary(ctx, dataSource)
	}
	if dataSource.Driver == domain.DriverRedis {
		return i.getRedisSummary(ctx, dataSource)
	}

	driverName, dsn, err := buildDSN(dataSource)
	if err != nil {
		return domain.DataSourceSummary{}, err
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return domain.DataSourceSummary{}, err
	}
	defer db.Close()

	switch dataSource.Driver {
	case domain.DriverMySQL:
		return i.getMySQLSummary(timeoutCtx, db, dataSource)
	case domain.DriverPostgreSQL:
		return i.getPostgreSQLSummary(timeoutCtx, db, dataSource)
	case domain.DriverSQLite:
		return i.getSQLiteSummary(timeoutCtx, db, dataSource)
	default:
		return domain.DataSourceSummary{}, fmt.Errorf("unsupported driver: %s", dataSource.Driver)
	}
}

func (i *Inspector) getRedisSummary(ctx context.Context, dataSource domain.DataSource) (domain.DataSourceSummary, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client := redis.NewClient(buildRedisOptions(dataSource))
	defer client.Close()

	info, err := client.Info(timeoutCtx, "server", "memory", "keyspace").Result()
	if err != nil {
		return domain.DataSourceSummary{}, err
	}
	dbSize, _ := client.DBSize(timeoutCtx).Result()
	serverTime, _ := client.Time(timeoutCtx).Result()

	summary := domain.DataSourceSummary{
		Kind:       domain.DataSourceKindKeyValue,
		Driver:     dataSource.Driver,
		Name:       dataSource.Name,
		Database:   redisDatabaseName(dataSource),
		ServerTime: serverTime.Format(time.RFC3339),
	}
	infoValues := parseRedisInfo(info)
	summary.ServerVersion = infoValues["redis_version"]

	summary.Sections = append(summary.Sections, domain.SummarySection{
		Title: "接続ユーザーで取得できる基本情報",
		Items: compactSummaryItems(
			summaryItem("ドライバ", string(dataSource.Driver), ""),
			summaryItem("サーバーバージョン", infoValues["redis_version"], "INFO server"),
			summaryItem("mode", infoValues["redis_mode"], "INFO server"),
			summaryItem("現在のDB", redisDatabaseName(dataSource), ""),
			summaryItem("ホスト", dataSource.Host, ""),
			summaryItem("ポート", dataSource.Port, ""),
			summaryItem("サーバー時刻", summary.ServerTime, "TIME"),
		),
	})
	summary.Sections = append(summary.Sections, domain.SummarySection{
		Title: "Keyspace",
		Items: compactSummaryItems(
			summaryItem("DB内key数", strconv.FormatInt(dbSize, 10), "DBSIZE"),
			summaryItem("keyspace", infoValues["db"+dataSource.Database], "INFO keyspace"),
		),
	})
	summary.Sections = append(summary.Sections, domain.SummarySection{
		Title: "リソース状況",
		Items: compactSummaryItems(
			summaryItem("used_memory_human", infoValues["used_memory_human"], "INFO memory"),
			summaryItem("used_memory_peak_human", infoValues["used_memory_peak_human"], "INFO memory"),
			summaryItem("mem_fragmentation_ratio", infoValues["mem_fragmentation_ratio"], "INFO memory"),
			summaryItem("uptime_in_seconds", infoValues["uptime_in_seconds"], "INFO server"),
		),
	})

	return summary, nil
}

func redisDatabaseName(dataSource domain.DataSource) string {
	if dataSource.Database == "" {
		return "0"
	}
	return dataSource.Database
}

func parseRedisInfo(info string) map[string]string {
	values := map[string]string{}
	for _, line := range strings.Split(info, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		values[name] = value
	}
	return values
}

func (i *Inspector) getMySQLSummary(ctx context.Context, db *sql.DB, dataSource domain.DataSource) (domain.DataSourceSummary, error) {
	summary := newRelationalSummary(dataSource)

	var version, currentUser, databaseName, hostname, port, versionComment, timezone, readOnly, serverTime string
	if err := db.QueryRowContext(ctx, `
		SELECT
			COALESCE(VERSION(), ''),
			COALESCE(CURRENT_USER(), ''),
			COALESCE(DATABASE(), ''),
			COALESCE(@@hostname, ''),
			COALESCE(CAST(@@port AS CHAR), ''),
			COALESCE(@@version_comment, ''),
			COALESCE(@@time_zone, ''),
			COALESCE(CAST(@@read_only AS CHAR), ''),
			COALESCE(CAST(NOW() AS CHAR), '')
	`).Scan(&version, &currentUser, &databaseName, &hostname, &port, &versionComment, &timezone, &readOnly, &serverTime); err != nil {
		return domain.DataSourceSummary{}, err
	}

	summary.CurrentUser = currentUser
	summary.ServerVersion = version
	summary.ServerTime = serverTime
	if databaseName != "" {
		summary.Database = databaseName
	}

	summary.Sections = append(summary.Sections, domain.SummarySection{
		Title: "接続ユーザーで取得できる基本情報",
		Items: compactSummaryItems(
			summaryItem("ドライバ", string(dataSource.Driver), ""),
			summaryItem("サーバーバージョン", version, ""),
			summaryItem("バージョンコメント", versionComment, ""),
			summaryItem("現在のユーザー", currentUser, "CURRENT_USER()"),
			summaryItem("現在のデータベース", databaseName, "DATABASE()"),
			summaryItem("サーバーホスト名", hostname, "@@hostname"),
			summaryItem("サーバーポート", port, "@@port"),
			summaryItem("タイムゾーン", timezone, "@@time_zone"),
			summaryItem("read_only", readOnly, "@@read_only"),
			summaryItem("サーバー時刻", serverTime, "NOW()"),
		),
	})

	if items := i.getMySQLConfigurationItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "サーバー設定", Items: items})
	}
	if items := i.getMySQLResourceItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "リソース状況", Items: items})
	}
	if items := i.getMySQLObjectCountItems(ctx, db, dataSource.Database); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "オブジェクト概要", Items: items})
	}
	if items := i.getMySQLSizeItems(ctx, db, dataSource.Database); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "容量と行数の目安", Items: items})
	}
	if items := i.getMySQLSchemaItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "スキーマ情報", Items: items})
	}
	if items := i.getMySQLGrantItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "権限情報", Items: items})
	}

	return summary, nil
}

func (i *Inspector) getMongoDBSummary(ctx context.Context, dataSource domain.DataSource) (domain.DataSourceSummary, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(buildMongoDBURI(dataSource)))
	if err != nil {
		return domain.DataSourceSummary{}, err
	}
	defer client.Disconnect(context.Background())

	databaseName := dataSource.Database
	if databaseName == "" {
		databaseName = "admin"
	}
	db := client.Database(databaseName)
	summary := domain.DataSourceSummary{
		Kind:     domain.DataSourceKindDocument,
		Driver:   dataSource.Driver,
		Name:     dataSource.Name,
		Database: databaseName,
	}

	buildInfo := bson.M{}
	if err := db.RunCommand(timeoutCtx, bson.D{{Key: "buildInfo", Value: 1}}).Decode(&buildInfo); err != nil {
		return domain.DataSourceSummary{}, err
	}
	version := stringFromBSON(buildInfo["version"])
	summary.ServerVersion = version

	connectionStatus := bson.M{}
	_ = db.RunCommand(timeoutCtx, bson.D{{Key: "connectionStatus", Value: 1}}).Decode(&connectionStatus)
	currentUser := mongoCurrentUser(connectionStatus)
	summary.CurrentUser = currentUser

	serverStatus := bson.M{}
	_ = db.RunCommand(timeoutCtx, bson.D{{Key: "serverStatus", Value: 1}}).Decode(&serverStatus)
	serverTime := stringFromBSON(serverStatus["localTime"])
	summary.ServerTime = serverTime

	summary.Sections = append(summary.Sections, domain.SummarySection{
		Title: "接続ユーザーで取得できる基本情報",
		Items: compactSummaryItems(
			summaryItem("ドライバ", string(dataSource.Driver), ""),
			summaryItem("サーバーバージョン", version, "buildInfo.version"),
			summaryItem("Git version", stringFromBSON(buildInfo["gitVersion"]), "buildInfo.gitVersion"),
			summaryItem("現在のユーザー", currentUser, "connectionStatus.authInfo.authenticatedUsers"),
			summaryItem("現在のデータベース", databaseName, ""),
			summaryItem("ホスト", dataSource.Host, ""),
			summaryItem("ポート", dataSource.Port, ""),
			summaryItem("サーバー時刻", serverTime, "serverStatus.localTime"),
			summaryItem("process", stringFromBSON(serverStatus["process"]), "serverStatus.process"),
			summaryItem("uptime", stringFromBSON(serverStatus["uptime"]), "serverStatus.uptime"),
		),
	})

	if items := i.getMongoDBObjectItems(timeoutCtx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "オブジェクト概要", Items: items})
	}
	if items := i.getMongoDBSizeItems(timeoutCtx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "容量とドキュメント数の目安", Items: items})
	}
	if items := i.getMongoDBResourceItems(serverStatus); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "リソース状況", Items: items})
	}
	if items := i.getMongoDBDatabaseItems(timeoutCtx, client); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "データベース情報", Items: items})
	}
	if items := mongoRoleItems(connectionStatus); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "権限情報", Items: items})
	}

	return summary, nil
}

func (i *Inspector) getMySQLConfigurationItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	names := []string{
		"character_set_server",
		"collation_server",
		"sql_mode",
		"default_storage_engine",
		"transaction_isolation",
		"autocommit",
		"max_connections",
		"max_allowed_packet",
		"wait_timeout",
		"interactive_timeout",
		"lower_case_table_names",
		"innodb_buffer_pool_size",
	}
	labels := map[string]string{
		"character_set_server":    "文字セット",
		"collation_server":        "照合順序",
		"sql_mode":                "SQL mode",
		"default_storage_engine":  "デフォルトストレージエンジン",
		"transaction_isolation":   "トランザクション分離レベル",
		"autocommit":              "autocommit",
		"max_connections":         "最大接続数",
		"max_allowed_packet":      "最大パケットサイズ",
		"wait_timeout":            "wait_timeout",
		"interactive_timeout":     "interactive_timeout",
		"lower_case_table_names":  "lower_case_table_names",
		"innodb_buffer_pool_size": "InnoDB buffer pool",
	}

	values := make(map[string]string, len(names))
	rows, err := db.QueryContext(ctx, `
		SHOW VARIABLES
		WHERE Variable_name IN (
			'character_set_server',
			'collation_server',
			'sql_mode',
			'default_storage_engine',
			'transaction_isolation',
			'autocommit',
			'max_connections',
			'max_allowed_packet',
			'wait_timeout',
			'interactive_timeout',
			'lower_case_table_names',
			'innodb_buffer_pool_size'
		)
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var value string
		if err := rows.Scan(&name, &value); err != nil {
			return nil
		}
		values[name] = value
	}
	if err := rows.Err(); err != nil {
		return nil
	}

	items := make([]domain.SummaryItem, 0, len(names))
	for _, name := range names {
		value := values[name]
		if value == "" {
			continue
		}
		if name == "max_allowed_packet" || name == "innodb_buffer_pool_size" {
			if bytes, err := strconv.ParseInt(value, 10, 64); err == nil {
				value = formatBytes(bytes)
			}
		}
		items = append(items, summaryItem(labels[name], value, "SHOW VARIABLES "+name))
	}
	return items
}

func (i *Inspector) getMySQLResourceItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	statusNames := []string{
		"Uptime",
		"Threads_connected",
		"Threads_running",
		"Max_used_connections",
		"Questions",
		"Slow_queries",
		"Innodb_buffer_pool_bytes_data",
		"Innodb_buffer_pool_bytes_dirty",
		"Innodb_buffer_pool_pages_total",
		"Innodb_buffer_pool_pages_free",
	}
	statusLabels := map[string]string{
		"Uptime":                         "稼働秒数",
		"Threads_connected":              "接続中スレッド",
		"Threads_running":                "実行中スレッド",
		"Max_used_connections":           "最大同時接続数",
		"Questions":                      "クエリ数",
		"Slow_queries":                   "スロークエリ数",
		"Innodb_buffer_pool_bytes_data":  "Buffer pool data",
		"Innodb_buffer_pool_bytes_dirty": "Buffer pool dirty",
		"Innodb_buffer_pool_pages_total": "Buffer pool pages total",
		"Innodb_buffer_pool_pages_free":  "Buffer pool pages free",
	}
	statuses := make(map[string]string, len(statusNames))
	rows, err := db.QueryContext(ctx, `
		SHOW GLOBAL STATUS
		WHERE Variable_name IN (
			'Uptime',
			'Threads_connected',
			'Threads_running',
			'Max_used_connections',
			'Questions',
			'Slow_queries',
			'Innodb_buffer_pool_bytes_data',
			'Innodb_buffer_pool_bytes_dirty',
			'Innodb_buffer_pool_pages_total',
			'Innodb_buffer_pool_pages_free'
		)
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var value string
		if err := rows.Scan(&name, &value); err != nil {
			return nil
		}
		statuses[name] = value
	}
	if err := rows.Err(); err != nil {
		return nil
	}

	var bufferPoolSize string
	_ = db.QueryRowContext(ctx, `SHOW VARIABLES LIKE 'innodb_buffer_pool_size'`).Scan(new(string), &bufferPoolSize)

	items := make([]domain.SummaryItem, 0, len(statusNames)+1)
	if bufferPoolSize != "" {
		items = append(items, summaryItem("Buffer pool size", formatDecimalBytes(bufferPoolSize), "SHOW VARIABLES innodb_buffer_pool_size"))
	}
	for _, name := range statusNames {
		value := statuses[name]
		if value == "" {
			continue
		}
		if name == "Innodb_buffer_pool_bytes_data" || name == "Innodb_buffer_pool_bytes_dirty" {
			value = formatDecimalBytes(value)
		}
		items = append(items, summaryItem(statusLabels[name], value, "SHOW GLOBAL STATUS "+name))
	}
	return items
}

func (i *Inspector) getMongoDBObjectItems(ctx context.Context, db *mongo.Database) []domain.SummaryItem {
	names, err := db.ListCollectionNames(ctx, bson.D{})
	if err != nil {
		return nil
	}
	return []domain.SummaryItem{summaryItem("参照可能なコレクション数", formatInt(int64(len(names))), "listCollections")}
}

func (i *Inspector) getMongoDBSizeItems(ctx context.Context, db *mongo.Database) []domain.SummaryItem {
	stats := bson.M{}
	if err := db.RunCommand(ctx, bson.D{{Key: "dbStats", Value: 1}}).Decode(&stats); err != nil {
		return nil
	}
	return compactSummaryItems(
		summaryItem("コレクション数", stringFromBSON(stats["collections"]), "dbStats.collections"),
		summaryItem("ドキュメント数", stringFromBSON(stats["objects"]), "dbStats.objects"),
		summaryItem("データサイズ", formatBSONBytes(stats["dataSize"]), "dbStats.dataSize"),
		summaryItem("ストレージサイズ", formatBSONBytes(stats["storageSize"]), "dbStats.storageSize"),
		summaryItem("インデックス数", stringFromBSON(stats["indexes"]), "dbStats.indexes"),
		summaryItem("インデックスサイズ", formatBSONBytes(stats["indexSize"]), "dbStats.indexSize"),
	)
}

func (i *Inspector) getMongoDBResourceItems(serverStatus bson.M) []domain.SummaryItem {
	mem := bsonDocumentMap(serverStatus["mem"])
	wiredTiger := bsonDocumentMap(serverStatus["wiredTiger"])
	cache := bsonDocumentMap(wiredTiger["cache"])

	return compactSummaryItems(
		summaryItem("resident", formatMegabytesFromBSON(mem["resident"]), "serverStatus.mem.resident"),
		summaryItem("virtual", formatMegabytesFromBSON(mem["virtual"]), "serverStatus.mem.virtual"),
		summaryItem("mapped", formatMegabytesFromBSON(mem["mapped"]), "serverStatus.mem.mapped"),
		summaryItem("WiredTiger cache used", formatBSONBytes(cache["bytes currently in the cache"]), "serverStatus.wiredTiger.cache"),
		summaryItem("WiredTiger cache max", formatBSONBytes(cache["maximum bytes configured"]), "serverStatus.wiredTiger.cache"),
		summaryItem("connections current", stringFromBSON(bsonDocumentMap(serverStatus["connections"])["current"]), "serverStatus.connections.current"),
		summaryItem("connections available", stringFromBSON(bsonDocumentMap(serverStatus["connections"])["available"]), "serverStatus.connections.available"),
	)
}

func (i *Inspector) getMongoDBDatabaseItems(ctx context.Context, client *mongo.Client) []domain.SummaryItem {
	names, err := client.ListDatabaseNames(ctx, bson.D{})
	if err != nil {
		return nil
	}
	return []domain.SummaryItem{summaryItem("参照可能なデータベース数", formatInt(int64(len(names))), "listDatabases")}
}

func mongoCurrentUser(connectionStatus bson.M) string {
	authInfo := bsonDocumentMap(connectionStatus["authInfo"])
	users, _ := authInfo["authenticatedUsers"].(bson.A)
	if len(users) == 0 {
		return ""
	}
	user := bsonDocumentMap(users[0])
	name := stringFromBSON(user["user"])
	db := stringFromBSON(user["db"])
	if db == "" {
		return name
	}
	return name + "@" + db
}

func mongoRoleItems(connectionStatus bson.M) []domain.SummaryItem {
	authInfo := bsonDocumentMap(connectionStatus["authInfo"])
	roles, _ := authInfo["authenticatedUserRoles"].(bson.A)
	items := make([]domain.SummaryItem, 0, len(roles))
	for index, rawRole := range roles {
		role := bsonDocumentMap(rawRole)
		roleName := stringFromBSON(role["role"])
		dbName := stringFromBSON(role["db"])
		if roleName == "" {
			continue
		}
		if dbName != "" {
			roleName += "@" + dbName
		}
		items = append(items, summaryItem("Role "+strconv.Itoa(index+1), roleName, "connectionStatus.authInfo.authenticatedUserRoles"))
		if len(items) >= 8 {
			break
		}
	}
	return items
}

func bsonDocumentMap(value any) map[string]any {
	switch typed := value.(type) {
	case bson.M:
		return map[string]any(typed)
	case bson.D:
		out := make(map[string]any, len(typed))
		for _, element := range typed {
			out[element.Key] = element.Value
		}
		return out
	case map[string]any:
		return typed
	default:
		return map[string]any{}
	}
}

func (i *Inspector) getMySQLObjectCountItems(ctx context.Context, db *sql.DB, database string) []domain.SummaryItem {
	rows, err := db.QueryContext(ctx, `
		SELECT table_type, COUNT(*)
		FROM information_schema.tables
		WHERE table_schema = COALESCE(NULLIF(?, ''), DATABASE())
		GROUP BY table_type
		ORDER BY table_type
	`, database)
	if err != nil {
		return nil
	}
	defer rows.Close()

	items := make([]domain.SummaryItem, 0)
	for rows.Next() {
		var tableType string
		var count int64
		if err := rows.Scan(&tableType, &count); err != nil {
			return items
		}
		items = append(items, summaryItem(tableType, formatInt(count), "information_schema.tables"))
	}
	return items
}

func (i *Inspector) getMySQLSizeItems(ctx context.Context, db *sql.DB, database string) []domain.SummaryItem {
	var tables, rowsEstimate, dataBytes, indexBytes, totalBytes int64
	if err := db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COALESCE(SUM(table_rows), 0),
			COALESCE(SUM(data_length), 0),
			COALESCE(SUM(index_length), 0),
			COALESCE(SUM(data_length + index_length), 0)
		FROM information_schema.tables
		WHERE table_schema = COALESCE(NULLIF(?, ''), DATABASE())
	`, database).Scan(&tables, &rowsEstimate, &dataBytes, &indexBytes, &totalBytes); err != nil {
		return nil
	}
	return compactSummaryItems(
		summaryItem("テーブル数", formatInt(tables), ""),
		summaryItem("推定行数", formatInt(rowsEstimate), "information_schema.tables.table_rows"),
		summaryItem("データサイズ", formatBytes(dataBytes), "data_length"),
		summaryItem("インデックスサイズ", formatBytes(indexBytes), "index_length"),
		summaryItem("合計サイズ", formatBytes(totalBytes), "data_length + index_length"),
	)
}

func (i *Inspector) getMySQLSchemaItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	var schemaCount int64
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.schemata`).Scan(&schemaCount); err != nil {
		return nil
	}
	return []domain.SummaryItem{summaryItem("参照可能なスキーマ数", formatInt(schemaCount), "information_schema.schemata")}
}

func (i *Inspector) getMySQLGrantItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	rows, err := db.QueryContext(ctx, `SHOW GRANTS FOR CURRENT_USER()`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	items := make([]domain.SummaryItem, 0)
	index := 1
	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			return items
		}
		items = append(items, summaryItem("Grant "+strconv.Itoa(index), grant, "SHOW GRANTS"))
		index++
		if index > 8 {
			break
		}
	}
	return items
}

func (i *Inspector) getPostgreSQLSummary(ctx context.Context, db *sql.DB, dataSource domain.DataSource) (domain.DataSourceSummary, error) {
	summary := newRelationalSummary(dataSource)

	var version, currentUser, databaseName, schemaName, serverAddress, serverPort, timezone, inRecovery, serverTime string
	if err := db.QueryRowContext(ctx, `
		SELECT
			COALESCE(version(), ''),
			COALESCE(current_user, ''),
			COALESCE(current_database(), ''),
			COALESCE(current_schema(), ''),
			COALESCE(inet_server_addr()::text, ''),
			COALESCE(inet_server_port()::text, ''),
			COALESCE(current_setting('TimeZone'), ''),
			COALESCE(pg_is_in_recovery()::text, ''),
			COALESCE(now()::text, '')
	`).Scan(&version, &currentUser, &databaseName, &schemaName, &serverAddress, &serverPort, &timezone, &inRecovery, &serverTime); err != nil {
		return domain.DataSourceSummary{}, err
	}

	summary.CurrentUser = currentUser
	summary.ServerVersion = version
	summary.ServerTime = serverTime
	if databaseName != "" {
		summary.Database = databaseName
	}

	summary.Sections = append(summary.Sections, domain.SummarySection{
		Title: "接続ユーザーで取得できる基本情報",
		Items: compactSummaryItems(
			summaryItem("ドライバ", string(dataSource.Driver), ""),
			summaryItem("サーバーバージョン", version, ""),
			summaryItem("現在のユーザー", currentUser, "current_user"),
			summaryItem("現在のデータベース", databaseName, "current_database()"),
			summaryItem("現在のスキーマ", schemaName, "current_schema()"),
			summaryItem("サーバーアドレス", serverAddress, "inet_server_addr()"),
			summaryItem("サーバーポート", serverPort, "inet_server_port()"),
			summaryItem("タイムゾーン", timezone, "current_setting('TimeZone')"),
			summaryItem("リカバリ中", inRecovery, "pg_is_in_recovery()"),
			summaryItem("サーバー時刻", serverTime, "now()"),
		),
	})

	if items := i.getPostgreSQLObjectCountItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "オブジェクト概要", Items: items})
	}
	if items := i.getPostgreSQLSizeItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "容量と行数の目安", Items: items})
	}
	if items := i.getPostgreSQLResourceItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "リソース状況", Items: items})
	}
	if items := i.getPostgreSQLPrivilegeItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "権限情報", Items: items})
	}

	return summary, nil
}

func (i *Inspector) getSQLiteSummary(ctx context.Context, db *sql.DB, dataSource domain.DataSource) (domain.DataSourceSummary, error) {
	summary := newRelationalSummary(dataSource)

	var version string
	if err := db.QueryRowContext(ctx, `SELECT sqlite_version()`).Scan(&version); err != nil {
		return domain.DataSourceSummary{}, err
	}
	summary.ServerVersion = version
	summary.Database = dataSource.Database

	summary.Sections = append(summary.Sections, domain.SummarySection{
		Title: "接続ユーザーで取得できる基本情報",
		Items: compactSummaryItems(
			summaryItem("ドライバ", string(dataSource.Driver), ""),
			summaryItem("SQLite version", version, "sqlite_version()"),
			summaryItem("データベースファイル", dataSource.Database, ""),
		),
	})

	if items := i.getSQLiteConfigurationItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "サーバー設定", Items: items})
	}
	if items := i.getSQLiteResourceItems(ctx, db, dataSource.Database); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "リソース状況", Items: items})
	}
	if items := i.getSQLiteObjectCountItems(ctx, db); len(items) > 0 {
		summary.Sections = append(summary.Sections, domain.SummarySection{Title: "オブジェクト概要", Items: items})
	}

	return summary, nil
}

func (i *Inspector) getSQLiteConfigurationItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	return compactSummaryItems(
		summaryItem("journal_mode", sqlitePragmaString(ctx, db, "journal_mode"), "PRAGMA journal_mode"),
		summaryItem("synchronous", sqlitePragmaString(ctx, db, "synchronous"), "PRAGMA synchronous"),
		summaryItem("foreign_keys", sqlitePragmaString(ctx, db, "foreign_keys"), "PRAGMA foreign_keys"),
		summaryItem("encoding", sqlitePragmaString(ctx, db, "encoding"), "PRAGMA encoding"),
		summaryItem("auto_vacuum", sqlitePragmaString(ctx, db, "auto_vacuum"), "PRAGMA auto_vacuum"),
		summaryItem("cache_size", sqlitePragmaString(ctx, db, "cache_size"), "PRAGMA cache_size"),
		summaryItem("page_size", sqlitePragmaString(ctx, db, "page_size"), "PRAGMA page_size"),
	)
}

func (i *Inspector) getSQLiteResourceItems(ctx context.Context, db *sql.DB, databasePath string) []domain.SummaryItem {
	pageCount := sqlitePragmaString(ctx, db, "page_count")
	pageSize := sqlitePragmaString(ctx, db, "page_size")
	freelistCount := sqlitePragmaString(ctx, db, "freelist_count")

	items := compactSummaryItems(
		summaryItem("page_count", pageCount, "PRAGMA page_count"),
		summaryItem("page_size", pageSize, "PRAGMA page_size"),
		summaryItem("freelist_count", freelistCount, "PRAGMA freelist_count"),
	)

	if pageCountValue, err := strconv.ParseInt(pageCount, 10, 64); err == nil {
		if pageSizeValue, err := strconv.ParseInt(pageSize, 10, 64); err == nil {
			items = append(items, summaryItem("推定DBサイズ", formatBytes(pageCountValue*pageSizeValue), "page_count * page_size"))
		}
	}
	if info, err := os.Stat(databasePath); err == nil {
		items = append(items, summaryItem("ファイルサイズ", formatBytes(info.Size()), "os.Stat"))
	}
	return items
}

func (i *Inspector) getSQLiteObjectCountItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	rows, err := db.QueryContext(ctx, `
		SELECT type, COUNT(*)
		FROM sqlite_schema
		WHERE type IN ('table', 'view')
			AND name NOT LIKE 'sqlite_%'
		GROUP BY type
		ORDER BY type
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	items := make([]domain.SummaryItem, 0)
	for rows.Next() {
		var objectType string
		var count int64
		if err := rows.Scan(&objectType, &count); err != nil {
			return items
		}
		items = append(items, summaryItem(objectType, formatInt(count), "sqlite_schema"))
	}
	return items
}

func sqlitePragmaString(ctx context.Context, db *sql.DB, name string) string {
	var value string
	if err := db.QueryRowContext(ctx, "PRAGMA "+name).Scan(&value); err != nil {
		return ""
	}
	return value
}

func (i *Inspector) getPostgreSQLObjectCountItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	rows, err := db.QueryContext(ctx, `
		SELECT c.relkind::text, COUNT(*)
		FROM pg_catalog.pg_class c
		JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname NOT IN ('pg_catalog', 'information_schema')
			AND c.relkind IN ('r', 'v', 'm', 'p', 'f')
		GROUP BY c.relkind
		ORDER BY c.relkind
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	labels := map[string]string{
		"r": "テーブル",
		"v": "ビュー",
		"m": "マテリアライズドビュー",
		"p": "パーティションテーブル",
		"f": "外部テーブル",
	}
	items := make([]domain.SummaryItem, 0)
	for rows.Next() {
		var relkind string
		var count int64
		if err := rows.Scan(&relkind, &count); err != nil {
			return items
		}
		label := labels[relkind]
		if label == "" {
			label = relkind
		}
		items = append(items, summaryItem(label, formatInt(count), "pg_catalog.pg_class"))
	}
	return items
}

func (i *Inspector) getPostgreSQLSizeItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	var databaseBytes, schemaCount, tableCount, liveRows int64
	if err := db.QueryRowContext(ctx, `
		SELECT
			pg_database_size(current_database()),
			(SELECT COUNT(*) FROM pg_catalog.pg_namespace WHERE nspname NOT IN ('pg_catalog', 'information_schema')),
			(SELECT COUNT(*) FROM pg_catalog.pg_tables WHERE schemaname NOT IN ('pg_catalog', 'information_schema')),
			COALESCE((SELECT SUM(n_live_tup) FROM pg_catalog.pg_stat_user_tables), 0)
	`).Scan(&databaseBytes, &schemaCount, &tableCount, &liveRows); err != nil {
		return nil
	}
	return compactSummaryItems(
		summaryItem("データベースサイズ", formatBytes(databaseBytes), "pg_database_size(current_database())"),
		summaryItem("参照可能なスキーマ数", formatInt(schemaCount), "pg_namespace"),
		summaryItem("参照可能なテーブル数", formatInt(tableCount), "pg_tables"),
		summaryItem("推定 live rows", formatInt(liveRows), "pg_stat_user_tables.n_live_tup"),
	)
}

func (i *Inspector) getPostgreSQLResourceItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	settings := make(map[string]string)
	rows, err := db.QueryContext(ctx, `
		SELECT name, setting, unit
		FROM pg_settings
		WHERE name IN (
			'shared_buffers',
			'work_mem',
			'maintenance_work_mem',
			'effective_cache_size',
			'temp_buffers',
			'max_connections'
		)
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var setting string
		var unit sql.NullString
		if err := rows.Scan(&name, &setting, &unit); err != nil {
			return nil
		}
		settings[name] = formatPostgreSQLSetting(setting, unit.String)
	}
	if err := rows.Err(); err != nil {
		return nil
	}

	var activeConnections string
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*)::text FROM pg_stat_activity`).Scan(&activeConnections)

	return compactSummaryItems(
		summaryItem("shared_buffers", settings["shared_buffers"], "pg_settings.shared_buffers"),
		summaryItem("work_mem", settings["work_mem"], "pg_settings.work_mem"),
		summaryItem("maintenance_work_mem", settings["maintenance_work_mem"], "pg_settings.maintenance_work_mem"),
		summaryItem("effective_cache_size", settings["effective_cache_size"], "pg_settings.effective_cache_size"),
		summaryItem("temp_buffers", settings["temp_buffers"], "pg_settings.temp_buffers"),
		summaryItem("max_connections", settings["max_connections"], "pg_settings.max_connections"),
		summaryItem("active connections", activeConnections, "pg_stat_activity"),
	)
}

func (i *Inspector) getPostgreSQLPrivilegeItems(ctx context.Context, db *sql.DB) []domain.SummaryItem {
	var canConnect, canCreate, canTemp string
	if err := db.QueryRowContext(ctx, `
		SELECT
			has_database_privilege(current_database(), 'CONNECT')::text,
			has_database_privilege(current_database(), 'CREATE')::text,
			has_database_privilege(current_database(), 'TEMP')::text
	`).Scan(&canConnect, &canCreate, &canTemp); err != nil {
		return nil
	}
	return compactSummaryItems(
		summaryItem("CONNECT", canConnect, "has_database_privilege"),
		summaryItem("CREATE", canCreate, "has_database_privilege"),
		summaryItem("TEMP", canTemp, "has_database_privilege"),
	)
}

func newRelationalSummary(dataSource domain.DataSource) domain.DataSourceSummary {
	return domain.DataSourceSummary{
		Kind:     domain.DataSourceKindRelational,
		Driver:   dataSource.Driver,
		Name:     dataSource.Name,
		Database: dataSource.Database,
	}
}

func summaryItem(label string, value string, description string) domain.SummaryItem {
	return domain.SummaryItem{
		Label:       label,
		Value:       value,
		Description: description,
	}
}

func compactSummaryItems(items ...domain.SummaryItem) []domain.SummaryItem {
	out := make([]domain.SummaryItem, 0, len(items))
	for _, item := range items {
		if item.Value == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func formatInt(value int64) string {
	return strconv.FormatInt(value, 10)
}

func formatBytes(value int64) string {
	const unit = 1024
	if value < unit {
		return strconv.FormatInt(value, 10) + " B"
	}
	div := int64(unit)
	exp := 0
	for n := value / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(value)/float64(div), "KMGTPE"[exp])
}

func formatDecimalBytes(value string) string {
	bytes, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return value
	}
	return formatBytes(bytes)
}

func formatMegabytesFromBSON(value any) string {
	number, ok := int64FromBSON(value)
	if !ok {
		return ""
	}
	return formatBytes(number * 1024 * 1024)
}

func formatPostgreSQLSetting(setting string, unit string) string {
	if setting == "" {
		return ""
	}
	if unit == "" {
		return setting
	}
	value, err := strconv.ParseInt(setting, 10, 64)
	if err != nil {
		return setting + " " + unit
	}
	switch unit {
	case "8kB":
		return formatBytes(value * 8 * 1024)
	case "kB":
		return formatBytes(value * 1024)
	case "MB":
		return formatBytes(value * 1024 * 1024)
	case "GB":
		return formatBytes(value * 1024 * 1024 * 1024)
	default:
		return setting + " " + unit
	}
}

func formatBSONBytes(value any) string {
	number, ok := int64FromBSON(value)
	if !ok {
		return ""
	}
	return formatBytes(number)
}

func stringFromBSON(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case int32:
		return strconv.FormatInt(int64(typed), 10)
	case int64:
		return strconv.FormatInt(typed, 10)
	case int:
		return strconv.Itoa(typed)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	case bson.DateTime:
		return typed.Time().Format(time.RFC3339)
	case time.Time:
		return typed.Format(time.RFC3339)
	default:
		return fmt.Sprint(typed)
	}
}

func int64FromBSON(value any) (int64, bool) {
	switch typed := value.(type) {
	case int32:
		return int64(typed), true
	case int64:
		return typed, true
	case int:
		return int64(typed), true
	case float64:
		return int64(typed), true
	default:
		return 0, false
	}
}
