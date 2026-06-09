package api

import (
	"net/http"
	"strconv"

	"tax-review-console/src/schemas"
	"tax-review-console/src/services"

	"github.com/labstack/echo/v4"
)

type DiscrepancyHandler struct {
	service *services.DiscrepancyService
}

func NewDiscrepancyHandler(service *services.DiscrepancyService) *DiscrepancyHandler {
	return &DiscrepancyHandler{service: service}
}

func (h *DiscrepancyHandler) GetAll(c echo.Context) error {
	limit := getLimit(c)
	offset := getOffset(c)

	discrepancies, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, discrepancies)
}

func (h *DiscrepancyHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	dl, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}

	return c.JSON(http.StatusOK, dl)
}

func (h *DiscrepancyHandler) Create(c echo.Context) error {
	var req schemas.CreateDiscrepancyListRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	dl, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, dl)
}

func (h *DiscrepancyHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req schemas.UpdateDiscrepancyListRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	dl, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, dl)
}

func (h *DiscrepancyHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *DiscrepancyHandler) Review(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req schemas.ReviewDiscrepancyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	result, err := h.service.Review(id, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

func (h *DiscrepancyHandler) GetCloseRateBreakdown(c echo.Context) error {
	breakdown, err := h.service.GetCloseRateBreakdown()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, breakdown)
}