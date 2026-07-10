package settings

import "context"

type Locale string
type Theme string

const (
	LocaleJapanese Locale = "ja"
	LocaleEnglish  Locale = "en"
	ThemeLight     Theme  = "light"
	ThemeDark      Theme  = "dark"
)

type Settings struct {
	Language Locale
	Theme    Theme
}

type Repository interface {
	Get(ctx context.Context) (Settings, error)
	Update(ctx context.Context, settings Settings) (Settings, error)
}
