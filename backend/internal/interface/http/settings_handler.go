package http

import (
	"net/http"

	domain "github.com/example/multi-db-manager/backend/internal/domain/settings"
	usecase "github.com/example/multi-db-manager/backend/internal/usecase/settings"
	"github.com/labstack/echo/v4"
)

type SettingsHandler struct {
	service *usecase.Service
}

type settingsResponse struct {
	Language string `json:"language"`
	Theme    string `json:"theme"`
}

type settingsRequest struct {
	Language string `json:"language"`
	Theme    string `json:"theme"`
}

func NewSettingsHandler(service *usecase.Service) *SettingsHandler {
	return &SettingsHandler{service: service}
}

func (h *SettingsHandler) Get(c echo.Context) error {
	settings, err := h.service.Get(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, settingsResponse{
		Language: string(settings.Language),
		Theme:    string(settings.Theme),
	})
}

func (h *SettingsHandler) Update(c echo.Context) error {
	var body settingsRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
	}
	settings, err := h.service.Update(c.Request().Context(), domain.Settings{
		Language: domain.Locale(body.Language),
		Theme:    domain.Theme(body.Theme),
	})
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusOK, settingsResponse{
		Language: string(settings.Language),
		Theme:    string(settings.Theme),
	})
}
