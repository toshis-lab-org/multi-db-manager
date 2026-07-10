package datasource

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strconv"
	"time"

	domain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	_ "github.com/glebarez/go-sqlite"
	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type ConnectionTester struct{}

func NewConnectionTester() *ConnectionTester {
	return &ConnectionTester{}
}

func (t *ConnectionTester) Test(ctx context.Context, dataSource domain.DataSource) error {
	if dataSource.Driver == domain.DriverMongoDB {
		return t.testMongoDB(ctx, dataSource)
	}
	if dataSource.Driver == domain.DriverRedis {
		return t.testRedis(ctx, dataSource)
	}

	driverName, dsn, err := buildDSN(dataSource)
	if err != nil {
		return err
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	return db.PingContext(timeoutCtx)
}

func (t *ConnectionTester) testRedis(ctx context.Context, dataSource domain.DataSource) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	client := redis.NewClient(buildRedisOptions(dataSource))
	defer client.Close()

	return client.Ping(timeoutCtx).Err()
}

func (t *ConnectionTester) testMongoDB(ctx context.Context, dataSource domain.DataSource) error {
	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(buildMongoDBURI(dataSource)))
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())

	return client.Ping(timeoutCtx, readpref.Primary())
}

func buildRedisOptions(dataSource domain.DataSource) *redis.Options {
	db := 0
	if dataSource.Database != "" {
		if parsed, err := strconv.Atoi(dataSource.Database); err == nil && parsed >= 0 {
			db = parsed
		}
	}
	return &redis.Options{
		Addr:     fmt.Sprintf("%s:%s", dataSource.Host, dataSource.Port),
		Username: dataSource.Username,
		Password: dataSource.Password,
		DB:       db,
	}
}

func buildDSN(dataSource domain.DataSource) (string, string, error) {
	switch dataSource.Driver {
	case domain.DriverMySQL:
		return "mysql", buildMySQLDSN(dataSource), nil
	case domain.DriverPostgreSQL:
		return "pgx", buildPostgreSQLDSN(dataSource), nil
	case domain.DriverSQLite:
		return "sqlite", buildSQLiteDSN(dataSource), nil
	default:
		return "", "", fmt.Errorf("unsupported driver: %s", dataSource.Driver)
	}
}

func buildMySQLDSN(dataSource domain.DataSource) string {
	config := mysql.NewConfig()
	config.User = dataSource.Username
	config.Passwd = dataSource.Password
	config.Net = "tcp"
	config.Addr = fmt.Sprintf("%s:%s", dataSource.Host, dataSource.Port)
	config.DBName = dataSource.Database
	config.ParseTime = true
	config.Timeout = 5 * time.Second
	return config.FormatDSN()
}

func buildPostgreSQLDSN(dataSource domain.DataSource) string {
	u := url.URL{
		Scheme: "postgres",
		Host:   fmt.Sprintf("%s:%s", dataSource.Host, dataSource.Port),
	}
	if dataSource.Username != "" || dataSource.Password != "" {
		u.User = url.UserPassword(dataSource.Username, dataSource.Password)
	}
	if dataSource.Database != "" {
		u.Path = "/" + dataSource.Database
	}
	values := url.Values{}
	values.Set("connect_timeout", "5")
	values.Set("sslmode", "disable")
	u.RawQuery = values.Encode()
	return u.String()
}

func buildSQLiteDSN(dataSource domain.DataSource) string {
	if dataSource.Database != "" {
		return dataSource.Database
	}
	return ":memory:"
}

func buildMongoDBURI(dataSource domain.DataSource) string {
	u := url.URL{
		Scheme: "mongodb",
		Host:   fmt.Sprintf("%s:%s", dataSource.Host, dataSource.Port),
	}
	if dataSource.Username != "" || dataSource.Password != "" {
		u.User = url.UserPassword(dataSource.Username, dataSource.Password)
	}
	if dataSource.Database != "" {
		u.Path = "/" + dataSource.Database
	}
	values := url.Values{}
	if dataSource.Username != "" {
		values.Set("authSource", "admin")
	}
	if len(values) > 0 {
		u.RawQuery = values.Encode()
	}
	return u.String()
}
