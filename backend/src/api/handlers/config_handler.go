package api

import (
	"net/http"

	"tax-review-console/src/schemas"
	"tax-review-console/src/services"

	"github.com/labstack/echo/v4"
)

type ConfigHandler struct {
	service *services.ConfigService
}

func NewConfigHandler(service *services.ConfigService) *ConfigHandler {
	return &ConfigHandler{service: service}
}

func (h *ConfigHandler) GetAll(c echo.Context) error {
	configs, err := h.service.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, configs)
}

func (h *ConfigHandler) GetByKey(c echo.Context) error {
	key := c.Param("key")

	config, err := h.service.GetByKey(key)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}

	return c.JSON(http.StatusOK, config)
}

func (h *ConfigHandler) Upsert(c echo.Context) error {
	key := c.Param("key")

	var req schemas.UpdateConfigRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	config, err := h.service.Upsert(&req, key)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, config)
}

func (h *ConfigHandler) Delete(c echo.Context) error {
	key := c.Param("key")

	if err := h.service.Delete(key); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}