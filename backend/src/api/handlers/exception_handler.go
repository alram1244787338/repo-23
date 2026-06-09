package api

import (
	"net/http"
	"strconv"

	"tax-review-console/src/schemas"
	"tax-review-console/src/services"

	"github.com/labstack/echo/v4"
)

type ExceptionHandler struct {
	service *services.ExceptionService
}

func NewExceptionHandler(service *services.ExceptionService) *ExceptionHandler {
	return &ExceptionHandler{service: service}
}

func (h *ExceptionHandler) GetAll(c echo.Context) error {
	limit := getLimit(c)
	offset := getOffset(c)

	exceptions, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, exceptions)
}

func (h *ExceptionHandler) GetOpenExceptions(c echo.Context) error {
	limit := getLimit(c)
	offset := getOffset(c)

	exceptions, err := h.service.GetOpenExceptions(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, exceptions)
}

func (h *ExceptionHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	ee, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}

	return c.JSON(http.StatusOK, ee)
}

func (h *ExceptionHandler) Create(c echo.Context) error {
	var req schemas.CreateExceptionEventRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	ee, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, ee)
}

func (h *ExceptionHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req schemas.UpdateExceptionEventRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	ee, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, ee)
}

func (h *ExceptionHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *ExceptionHandler) Close(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req schemas.CloseExceptionRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.service.Close(id, &req); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "exception closed"})
}

func (h *ExceptionHandler) Assign(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		AssignedTo string `json:"assigned_to"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := h.service.Assign(id, req.AssignedTo); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "exception assigned"})
}