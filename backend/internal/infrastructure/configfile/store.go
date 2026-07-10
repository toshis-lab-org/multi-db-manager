package configfile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	datasourcedomain "github.com/example/multi-db-manager/backend/internal/domain/datasource"
	settingsdomain "github.com/example/multi-db-manager/backend/internal/domain/settings"
)

type Store struct {
	path string
	mu   sync.Mutex
}

type fileConfig struct {
	DataSources []fileDataSource `json:"datasources"`
	Language    string           `json:"language"`
	Theme       string           `json:"theme,omitempty"`
}

type fileDataSource struct {
	ID       flexibleString `json:"id"`
	Name     string         `json:"name"`
	Driver   string         `json:"driver"`
	Host     string         `json:"host"`
	Port     flexibleString `json:"port"`
	Database string         `json:"database"`
	Username string         `json:"username"`
	Password string         `json:"password"`
}

type flexibleString string

func NewStore(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("config path is required")
	}
	store := &Store{path: path}
	if err := store.ensure(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *Store) List(ctx context.Context) ([]datasourcedomain.DataSource, error) {
	config, err := s.read(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]datasourcedomain.DataSource, 0, len(config.DataSources))
	for _, item := range config.DataSources {
		items = append(items, item.toDomain())
	}
	return items, nil
}

func (s *Store) Get(ctx context.Context, id string) (datasourcedomain.DataSource, error) {
	config, err := s.read(ctx)
	if err != nil {
		return datasourcedomain.DataSource{}, err
	}
	for _, item := range config.DataSources {
		if string(item.ID) == id {
			return item.toDomain(), nil
		}
	}
	return datasourcedomain.DataSource{}, datasourcedomain.ErrNotFound
}

func (s *Store) Create(ctx context.Context, dataSource datasourcedomain.DataSource) (datasourcedomain.DataSource, error) {
	config, err := s.lockedRead(ctx)
	if err != nil {
		return datasourcedomain.DataSource{}, err
	}
	defer s.mu.Unlock()
	for _, item := range config.DataSources {
		if string(item.ID) == dataSource.ID {
			return datasourcedomain.DataSource{}, fmt.Errorf("data source id already exists: %s", dataSource.ID)
		}
	}
	config.DataSources = append(config.DataSources, dataSourceToFile(dataSource))
	if err := s.writeLocked(config); err != nil {
		return datasourcedomain.DataSource{}, err
	}
	return dataSource, nil
}

func (s *Store) Update(ctx context.Context, dataSource datasourcedomain.DataSource) (datasourcedomain.DataSource, error) {
	config, err := s.lockedRead(ctx)
	if err != nil {
		return datasourcedomain.DataSource{}, err
	}
	defer s.mu.Unlock()
	for index, item := range config.DataSources {
		if string(item.ID) == dataSource.ID {
			config.DataSources[index] = dataSourceToFile(dataSource)
			if err := s.writeLocked(config); err != nil {
				return datasourcedomain.DataSource{}, err
			}
			return dataSource, nil
		}
	}
	return datasourcedomain.DataSource{}, datasourcedomain.ErrNotFound
}

func (s *Store) Delete(ctx context.Context, id string) error {
	config, err := s.lockedRead(ctx)
	if err != nil {
		return err
	}
	defer s.mu.Unlock()
	next := config.DataSources[:0]
	deleted := false
	for _, item := range config.DataSources {
		if string(item.ID) == id {
			deleted = true
			continue
		}
		next = append(next, item)
	}
	if !deleted {
		return datasourcedomain.ErrNotFound
	}
	config.DataSources = next
	return s.writeLocked(config)
}

func (s *Store) GetSettings(ctx context.Context) (settingsdomain.Settings, error) {
	config, err := s.read(ctx)
	if err != nil {
		return settingsdomain.Settings{}, err
	}
	return settingsdomain.Settings{
		Language: normalizeLanguage(config.Language),
		Theme:    normalizeTheme(config.Theme),
	}, nil
}

func (s *Store) UpdateSettings(ctx context.Context, settings settingsdomain.Settings) (settingsdomain.Settings, error) {
	config, err := s.lockedRead(ctx)
	if err != nil {
		return settingsdomain.Settings{}, err
	}
	defer s.mu.Unlock()
	config.Language = string(normalizeLanguage(string(settings.Language)))
	config.Theme = string(normalizeTheme(string(settings.Theme)))
	if err := s.writeLocked(config); err != nil {
		return settingsdomain.Settings{}, err
	}
	return settingsdomain.Settings{
		Language: settingsdomain.Locale(config.Language),
		Theme:    settingsdomain.Theme(config.Theme),
	}, nil
}

func (s *Store) ensure() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if dir := filepath.Dir(s.path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if _, err := os.Stat(s.path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return s.writeLocked(defaultConfig())
}

func (s *Store) read(ctx context.Context) (fileConfig, error) {
	config, err := s.lockedRead(ctx)
	if err != nil {
		return fileConfig{}, err
	}
	defer s.mu.Unlock()
	return config, nil
}

func (s *Store) lockedRead(ctx context.Context) (fileConfig, error) {
	if err := ctx.Err(); err != nil {
		return fileConfig{}, err
	}
	s.mu.Lock()
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			config := defaultConfig()
			if err := s.writeLocked(config); err != nil {
				s.mu.Unlock()
				return fileConfig{}, err
			}
			return config, nil
		}
		s.mu.Unlock()
		return fileConfig{}, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return defaultConfig(), nil
	}
	var config fileConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		s.mu.Unlock()
		return fileConfig{}, err
	}
	normalizeConfig(&config)
	return config, nil
}

func (s *Store) write(ctx context.Context, config fileConfig) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeLocked(config)
}

func (s *Store) writeLocked(config fileConfig) error {
	normalizeConfig(&config)
	raw, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp.%d", s.path, time.Now().UnixNano())
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func defaultConfig() fileConfig {
	return fileConfig{
		DataSources: []fileDataSource{},
		Language:    string(settingsdomain.LocaleJapanese),
		Theme:       string(settingsdomain.ThemeLight),
	}
}

func normalizeConfig(config *fileConfig) {
	if config.DataSources == nil {
		config.DataSources = []fileDataSource{}
	}
	config.Language = string(normalizeLanguage(config.Language))
	config.Theme = string(normalizeTheme(config.Theme))
}

func normalizeLanguage(value string) settingsdomain.Locale {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(settingsdomain.LocaleEnglish):
		return settingsdomain.LocaleEnglish
	default:
		return settingsdomain.LocaleJapanese
	}
}

func normalizeTheme(value string) settingsdomain.Theme {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(settingsdomain.ThemeDark):
		return settingsdomain.ThemeDark
	default:
		return settingsdomain.ThemeLight
	}
}

func (item fileDataSource) toDomain() datasourcedomain.DataSource {
	return datasourcedomain.DataSource{
		ID:       string(item.ID),
		Name:     item.Name,
		Driver:   datasourcedomain.Driver(item.Driver),
		Host:     item.Host,
		Port:     string(item.Port),
		Database: item.Database,
		Username: item.Username,
		Password: item.Password,
	}
}

func dataSourceToFile(dataSource datasourcedomain.DataSource) fileDataSource {
	return fileDataSource{
		ID:       flexibleString(dataSource.ID),
		Name:     dataSource.Name,
		Driver:   string(dataSource.Driver),
		Host:     dataSource.Host,
		Port:     flexibleString(dataSource.Port),
		Database: dataSource.Database,
		Username: dataSource.Username,
		Password: dataSource.Password,
	}
}

func (value *flexibleString) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		*value = flexibleString(text)
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(raw, &number); err == nil {
		*value = flexibleString(number.String())
		return nil
	}
	return fmt.Errorf("expected string or number: %s", string(raw))
}

func (value flexibleString) MarshalJSON() ([]byte, error) {
	text := string(value)
	if text == "" {
		return []byte(`""`), nil
	}
	if _, err := strconv.Atoi(text); err == nil {
		return []byte(text), nil
	}
	return json.Marshal(text)
}
