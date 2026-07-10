package http

import (
	"net/http"

	"github.com/example/multi-db-manager/backend/internal/usecase/health"
	"github.com/labstack/echo/v4"
)

type HealthHandler struct {
	service *health.Service
}

func NewHealthHandler(service *health.Service) *HealthHandler {
	return &HealthHandler{service: service}
}

func (h *HealthHandler) Get(c echo.Context) error {
	status := h.service.GetStatus()
	if !status.OK {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"status":  "unavailable",
			"service": status.Service,
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"status":  "ok",
		"service": status.Service,
	})
}
