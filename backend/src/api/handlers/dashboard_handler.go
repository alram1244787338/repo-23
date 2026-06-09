package api

import (
	"net/http"
	"strconv"

	"tax-review-console/src/services"

	"github.com/labstack/echo/v4"
)

type DashboardHandler struct {
	service *services.DashboardService
}

func NewDashboardHandler(service *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{service: service}
}

func (h *DashboardHandler) GetStats(c echo.Context) error {
	stats, err := h.service.GetStats()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, stats)
}

func (h *DashboardHandler) GetTimeline(c echo.Context) error {
	entityType := c.QueryParam("entity_type")
	entityID, _ := strconv.Atoi(c.QueryParam("entity_id"))

	timeline, err := h.service.GetTimeline(entityType, entityID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, timeline)
}

func (h *DashboardHandler) GetCompletenessRate(c echo.Context) error {
	packageId, _ := strconv.Atoi(c.Param("packageId"))

	rate, err := h.service.GetCompletenessRate(packageId)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]float64{"completeness_rate": rate})
}