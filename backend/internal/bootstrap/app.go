package bootstrap

import (
	"context"
	"errors"
	"net/http"
	"os"
	"time"

	domaindatasource "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	domainsettings "github.com/example/multi-db-manager/backend/internal/domain/settings"
	"github.com/example/multi-db-manager/backend/internal/infrastructure/configfile"
	"github.com/example/multi-db-manager/backend/internal/infrastructure/persistence"
	datasourcepersistence "github.com/example/multi-db-manager/backend/internal/infrastructure/persistence/datasource"
	frontendstatic "github.com/example/multi-db-manager/backend/internal/infrastructure/static"
	healthhttp "github.com/example/multi-db-manager/backend/internal/interface/http"
	datasourcehttp "github.com/example/multi-db-manager/backend/internal/interface/http/datasource"
	usecasedatasource "github.com/example/multi-db-manager/backend/internal/usecase/datasource"
	usecasehealth "github.com/example/multi-db-manager/backend/internal/usecase/health"
	usecasesettings "github.com/example/multi-db-manager/backend/internal/usecase/settings"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

func NewApp() *fx.App {
	return fx.New(
		fx.Provide(
			newConfig,
			newEcho,
			newConfigStore,
			newInternalDB,
			fx.Annotate(
				configfile.NewDataSourceRepository,
				fx.As(new(domaindatasource.Repository)),
			),
			fx.Annotate(
				configfile.NewSettingsRepository,
				fx.As(new(domainsettings.Repository)),
			),
			fx.Annotate(
				datasourcepersistence.NewSavedQueryRepository,
				fx.As(new(domaindatasource.SavedQueryRepository)),
			),
			fx.Annotate(
				datasourcepersistence.NewConnectionTester,
				fx.As(new(domaindatasource.ConnectionTester)),
			),
			fx.Annotate(
				datasourcepersistence.NewInspector,
				fx.As(new(domaindatasource.DataSourceInspector)),
			),
			fx.Annotate(
				datasourcepersistence.NewQueryExecutor,
				fx.As(new(domaindatasource.QueryExecutor)),
			),
			fx.Annotate(
				datasourcepersistence.NewObjectBrowser,
				fx.As(new(domaindatasource.ObjectBrowser)),
			),
			fx.Annotate(
				datasourcepersistence.NewRedisBrowser,
				fx.As(new(domaindatasource.RedisBrowser)),
			),
			usecasedatasource.NewService,
			usecasesettings.NewService,
			datasourcehttp.NewHandler,
			healthhttp.NewSettingsHandler,
			usecasehealth.NewService,
			healthhttp.NewHealthHandler,
		),
		fx.Invoke(
			registerRoutes,
			startHTTPServer,
		),
	)
}

type Config struct {
	HTTPAddr      string
	InternalDBDSN string
	ConfigPath    string
}

func newConfig() Config {
	return Config{
		HTTPAddr:      envOrDefault("APP_HTTP_ADDR", ":8080"),
		InternalDBDSN: envOrDefault("APP_INTERNAL_DB_DSN", "data/app.db"),
		ConfigPath:    envOrDefault("APP_CONFIG_PATH", "config.json"),
	}
}

func newConfigStore(config Config) (*configfile.Store, error) {
	return configfile.NewStore(config.ConfigPath)
}

func newInternalDB(config Config) (*gorm.DB, error) {
	return persistence.OpenConfiguredSQLite(config.InternalDBDSN)
}

func envOrDefault(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func newEcho() *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	return e
}

func registerRoutes(
	e *echo.Echo,
	healthHandler *healthhttp.HealthHandler,
	settingsHandler *healthhttp.SettingsHandler,
	dataSourceHandler *datasourcehttp.Handler,
) {
	api := e.Group("/api")
	api.GET("/health", healthHandler.Get)
	api.GET("/settings", settingsHandler.Get)
	api.PUT("/settings", settingsHandler.Update)
	dataSourceHandler.Register(api)
	e.GET("/*", frontendstatic.NewSPAHandler())
}

func startHTTPServer(lc fx.Lifecycle, e *echo.Echo, config Config) {
	server := &http.Server{
		Addr:              config.HTTPAddr,
		Handler:           e,
		ReadHeaderTimeout: 5 * time.Second,
	}

	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					e.Logger.Fatal(err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return server.Shutdown(ctx)
		},
	})
}
