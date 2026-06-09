package api

import (
	"net/http"
	"strconv"

	"tax-review-console/src/schemas"
	"tax-review-console/src/services"

	"github.com/labstack/echo/v4"
)

type DeclarationPackageHandler struct {
	service *services.DeclarationPackageService
}

func NewDeclarationPackageHandler(service *services.DeclarationPackageService) *DeclarationPackageHandler {
	return &DeclarationPackageHandler{service: service}
}

func (h *DeclarationPackageHandler) GetAll(c echo.Context) error {
	limit := getLimit(c)
	offset := getOffset(c)

	packages, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, packages)
}

func (h *DeclarationPackageHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	pkg, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}

	return c.JSON(http.StatusOK, pkg)
}

func (h *DeclarationPackageHandler) Create(c echo.Context) error {
	var req schemas.CreateDeclarationPackageRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	pkg, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, pkg)
}

func (h *DeclarationPackageHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req schemas.UpdateDeclarationPackageRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	pkg, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, pkg)
}

func (h *DeclarationPackageHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *DeclarationPackageHandler) UpdateStatus(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req schemas.UpdatePackageStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.service.UpdateStatus(id, &req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "status updated"})
}

func (h *DeclarationPackageHandler) GetCompletenessRate(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	rate, err := h.service.CalculateCompletenessRate(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]float64{"completeness_rate": rate})
}