package api

import (
	"net/http"
	"strconv"

	"tax-review-console/src/schemas"
	"tax-review-console/src/services"

	"github.com/labstack/echo/v4"
)

type ProcessRecordHandler struct {
	service *services.ProcessRecordService
}

func NewProcessRecordHandler(service *services.ProcessRecordService) *ProcessRecordHandler {
	return &ProcessRecordHandler{service: service}
}

func (h *ProcessRecordHandler) GetAll(c echo.Context) error {
	limit := getLimit(c)
	offset := getOffset(c)

	records, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, records)
}

func (h *ProcessRecordHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	pr, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}

	return c.JSON(http.StatusOK, pr)
}

func (h *ProcessRecordHandler) GetByPackageID(c echo.Context) error {
	packageId, _ := strconv.Atoi(c.Param("packageId"))

	records, err := h.service.GetByPackageID(packageId)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, records)
}

func (h *ProcessRecordHandler) Create(c echo.Context) error {
	var req schemas.CreateProcessRecordRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	pr, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, pr)
}

func (h *ProcessRecordHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req schemas.UpdateProcessRecordRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	pr, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, pr)
}

func (h *ProcessRecordHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}