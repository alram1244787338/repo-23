package api

import (
	"net/http"
	"strconv"

	"tax-review-console/src/schemas"
	"tax-review-console/src/services"

	"github.com/labstack/echo/v4"
)

type AttachmentHandler struct {
	service *services.AttachmentService
}

func NewAttachmentHandler(service *services.AttachmentService) *AttachmentHandler {
	return &AttachmentHandler{service: service}
}

func (h *AttachmentHandler) GetAll(c echo.Context) error {
	limit := getLimit(c)
	offset := getOffset(c)

	attachments, err := h.service.GetAll(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, attachments)
}

func (h *AttachmentHandler) GetByID(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	att, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}

	return c.JSON(http.StatusOK, att)
}

func (h *AttachmentHandler) GetByPackageID(c echo.Context) error {
	packageId, _ := strconv.Atoi(c.Param("packageId"))

	attachments, err := h.service.GetByPackageID(packageId)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, attachments)
}

func (h *AttachmentHandler) Create(c echo.Context) error {
	var req schemas.CreateAttachmentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	att, err := h.service.Create(&req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, att)
}

func (h *AttachmentHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	var req schemas.UpdateAttachmentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	att, err := h.service.Update(id, &req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, att)
}

func (h *AttachmentHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}