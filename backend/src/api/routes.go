package api

import (
	"net/http"
	"tax-review/config"
	"tax-review/models"
	"tax-review/repositories"
	"tax-review/services"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/gorm"
)

type Server struct {
	e    *echo.Echo
	cfg  *config.Config
	db   *gorm.DB
}

func NewServer(cfg *config.Config, database *gorm.DB) *Server {
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))

	s := &Server{
		e:   e,
		cfg: cfg,
		db:  database,
	}

	s.setupRoutes()
	return s
}

func (s *Server) Start() {
	s.e.Start(":" + s.cfg.ServerPort)
}

func (s *Server) setupRoutes() {
	api := s.e.Group("/api")

	packageRepo := repositories.NewDeclarationPackageRepository(s.db)
	invoiceRepo := repositories.NewInvoiceSummaryRepository(s.db)
	taxPeriodRepo := repositories.NewTaxPeriodRepository(s.db)
	caliberRepo := repositories.NewCaliberDescriptionRepository(s.db)
	discrepancyRepo := repositories.NewDiscrepancyRepository(s.db)
	attachmentRepo := repositories.NewAttachmentRepository(s.db)
	exceptionRepo := repositories.NewExceptionRepository(s.db)
	configRepo := repositories.NewConfigRepository(s.db)
	dashboardRepo := repositories.NewDashboardRepository(s.db)

	packageService := services.NewDeclarationPackageService(packageRepo)
	invoiceService := services.NewInvoiceSummaryService(invoiceRepo)
	taxPeriodService := services.NewTaxPeriodService(taxPeriodRepo)
	caliberService := services.NewCaliberDescriptionService(caliberRepo)
	discrepancyService := services.NewDiscrepancyService(discrepancyRepo)
	attachmentService := services.NewAttachmentService(attachmentRepo)
	exceptionService := services.NewExceptionService(exceptionRepo)
	configService := services.NewConfigService(configRepo)
	dashboardService := services.NewDashboardService(dashboardRepo)

	api.GET("/packages", s.getPackages(packageService))
	api.GET("/packages/:id", s.getPackageByID(packageService))
	api.POST("/packages", s.createPackage(packageService))
	api.PUT("/packages/:id", s.updatePackage(packageService))
	api.DELETE("/packages/:id", s.deletePackage(packageService))
	api.POST("/packages/:id/status", s.updatePackageStatus(packageService))
	api.GET("/packages/:id/completeness", s.getPackageCompleteness(dashboardService))

	api.GET("/invoices", s.getInvoices(invoiceService))
	api.GET("/invoices/:id", s.getInvoiceByID(invoiceService))
	api.POST("/invoices", s.createInvoice(invoiceService))
	api.PUT("/invoices/:id", s.updateInvoice(invoiceService))
	api.DELETE("/invoices/:id", s.deleteInvoice(invoiceService))

	api.GET("/tax-periods", s.getTaxPeriods(taxPeriodService))
	api.POST("/tax-periods", s.createTaxPeriod(taxPeriodService))

	api.GET("/calibers", s.getCalibers(caliberService))
	api.GET("/calibers/:id", s.getCaliberByID(caliberService))
	api.PUT("/calibers/:id", s.updateCaliber(caliberService))

	api.GET("/discrepancies", s.getDiscrepancies(discrepancyService))
	api.GET("/discrepancies/:id", s.getDiscrepancyByID(discrepancyService))
	api.POST("/discrepancies", s.createDiscrepancy(discrepancyService))
	api.POST("/discrepancies/:id/review", s.reviewDiscrepancy(discrepancyService))
	api.GET("/discrepancies/close-rate-breakdown", s.getCloseRateBreakdown(discrepancyService))
	api.POST("/discrepancies/batch-recalculate", s.batchRecalculateDiscrepancies(discrepancyService))

	api.GET("/attachments", s.getAttachments(attachmentService))
	api.GET("/attachments/:id", s.getAttachmentByID(attachmentService))
	api.POST("/attachments", s.createAttachment(attachmentService))

	api.GET("/exceptions", s.getExceptions(exceptionService))
	api.GET("/exceptions/open", s.getOpenExceptions(exceptionService))
	api.GET("/exceptions/:id", s.getExceptionByID(exceptionService))
	api.POST("/exceptions", s.createException(exceptionService))
	api.POST("/exceptions/:id/assign", s.assignException(exceptionService))
	api.POST("/exceptions/:id/close", s.closeException(exceptionService))

	api.GET("/configs", s.getConfigs(configService))
	api.POST("/configs", s.upsertConfig(configService))

	api.GET("/dashboard/stats", s.getDashboardStats(dashboardService))
	api.GET("/dashboard/timeline", s.getTimeline(dashboardService))
	api.GET("/dashboard/trace/:id", s.getTrace(dashboardService))

	api.POST("/reports/export", s.exportReport())
}

func (s *Server) getPackages(service *services.DeclarationPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		limit := 20
		offset := 0
		c.QueryParam("limit")
		c.QueryParam("offset")

		packages, err := service.GetAll(limit, offset)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, packages)
	}
}

func (s *Server) getPackageByID(service *services.DeclarationPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		pkg, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}
		return c.JSON(http.StatusOK, pkg)
	}
}

func (s *Server) createPackage(service *services.DeclarationPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		pkg := new(models.DeclarationPackage)
		if err := c.Bind(pkg); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Create(pkg); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusCreated, pkg)
	}
}

func (s *Server) updatePackage(service *services.DeclarationPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		pkg, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}

		if err := c.Bind(pkg); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Update(pkg); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, pkg)
	}
}

func (s *Server) deletePackage(service *services.DeclarationPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		if err := service.Delete(uint(id)); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.NoContent(http.StatusNoContent)
	}
}

func (s *Server) updatePackageStatus(service *services.DeclarationPackageService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		req := new(struct {
			Status   string `json:"status"`
			Operator string `json:"operator"`
		})
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.UpdateStatus(uint(id), req.Status, req.Operator); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "Status updated"})
	}
}

func (s *Server) getPackageCompleteness(service *services.DashboardService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		rate, err := service.GetCompletenessRate(uint(id))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]float64{"completeness_rate": rate})
	}
}

func (s *Server) getInvoices(service *services.InvoiceSummaryService) echo.HandlerFunc {
	return func(c echo.Context) error {
		invoices, err := service.GetAll(20, 0)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, invoices)
	}
}

func (s *Server) getInvoiceByID(service *services.InvoiceSummaryService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		inv, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}
		return c.JSON(http.StatusOK, inv)
	}
}

func (s *Server) createInvoice(service *services.InvoiceSummaryService) echo.HandlerFunc {
	return func(c echo.Context) error {
		inv := new(models.InvoiceSummary)
		if err := c.Bind(inv); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Create(inv); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusCreated, inv)
	}
}

func (s *Server) updateInvoice(service *services.InvoiceSummaryService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		inv, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}

		if err := c.Bind(inv); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Update(inv); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, inv)
	}
}

func (s *Server) deleteInvoice(service *services.InvoiceSummaryService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		if err := service.Delete(uint(id)); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.NoContent(http.StatusNoContent)
	}
}

func (s *Server) getTaxPeriods(service *services.TaxPeriodService) echo.HandlerFunc {
	return func(c echo.Context) error {
		periods, err := service.GetAll(20, 0)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, periods)
	}
}

func (s *Server) createTaxPeriod(service *services.TaxPeriodService) echo.HandlerFunc {
	return func(c echo.Context) error {
		period := new(models.TaxPeriod)
		if err := c.Bind(period); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Create(period); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusCreated, period)
	}
}

func (s *Server) getCalibers(service *services.CaliberDescriptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		calibers, err := service.GetAll(20, 0)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, calibers)
	}
}

func (s *Server) getCaliberByID(service *services.CaliberDescriptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		caliber, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}
		return c.JSON(http.StatusOK, caliber)
	}
}

func (s *Server) updateCaliber(service *services.CaliberDescriptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		caliber, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}

		if err := c.Bind(caliber); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Update(caliber); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, caliber)
	}
}

func (s *Server) getDiscrepancies(service *services.DiscrepancyService) echo.HandlerFunc {
	return func(c echo.Context) error {
		discrepancies, err := service.GetAll(20, 0)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, discrepancies)
	}
}

func (s *Server) getDiscrepancyByID(service *services.DiscrepancyService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		disc, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}
		return c.JSON(http.StatusOK, disc)
	}
}

func (s *Server) createDiscrepancy(service *services.DiscrepancyService) echo.HandlerFunc {
	return func(c echo.Context) error {
		disc := new(models.DiscrepancyList)
		if err := c.Bind(disc); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Create(disc); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusCreated, disc)
	}
}

func (s *Server) reviewDiscrepancy(service *services.DiscrepancyService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		req := new(struct {
			Reviewer string `json:"reviewer"`
		})
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		result, err := service.Review(uint(id), req.Reviewer)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, result)
	}
}

func (s *Server) getCloseRateBreakdown(service *services.DiscrepancyService) echo.HandlerFunc {
	return func(c echo.Context) error {
		breakdown, err := service.GetCloseRateBreakdown()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, breakdown)
	}
}

func (s *Server) batchRecalculateDiscrepancies(service *services.DiscrepancyService) echo.HandlerFunc {
	return func(c echo.Context) error {
		req := new(struct {
			IDs []uint `json:"ids"`
		})
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.BatchRecalculate(req.IDs); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "Recalculated"})
	}
}

func (s *Server) getAttachments(service *services.AttachmentService) echo.HandlerFunc {
	return func(c echo.Context) error {
		attachments, err := service.GetAll(20, 0)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, attachments)
	}
}

func (s *Server) getAttachmentByID(service *services.AttachmentService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		att, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}
		return c.JSON(http.StatusOK, att)
	}
}

func (s *Server) createAttachment(service *services.AttachmentService) echo.HandlerFunc {
	return func(c echo.Context) error {
		att := new(models.Attachment)
		if err := c.Bind(att); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Create(att); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusCreated, att)
	}
}

func (s *Server) getExceptions(service *services.ExceptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		exceptions, err := service.GetAll(20, 0)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, exceptions)
	}
}

func (s *Server) getOpenExceptions(service *services.ExceptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		exceptions, err := service.GetOpenExceptions(20, 0)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, exceptions)
	}
}

func (s *Server) getExceptionByID(service *services.ExceptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		exc, err := service.GetByID(uint(id))
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
		}
		return c.JSON(http.StatusOK, exc)
	}
}

func (s *Server) createException(service *services.ExceptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		exc := new(models.ExceptionEvent)
		if err := c.Bind(exc); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Create(exc); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusCreated, exc)
	}
}

func (s *Server) assignException(service *services.ExceptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		req := new(struct {
			AssignedTo string `json:"assigned_to"`
		})
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Assign(uint(id), req.AssignedTo); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "Assigned"})
	}
}

func (s *Server) closeException(service *services.ExceptionService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		req := new(struct {
			CloseReason string `json:"close_reason"`
			ClosedBy    string `json:"closed_by"`
		})
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Close(uint(id), req.CloseReason, req.ClosedBy); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "Closed"})
	}
}

func (s *Server) getConfigs(service *services.ConfigService) echo.HandlerFunc {
	return func(c echo.Context) error {
		configs, err := service.GetAll()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, configs)
	}
}

func (s *Server) upsertConfig(service *services.ConfigService) echo.HandlerFunc {
	return func(c echo.Context) error {
		cfg := new(models.Config)
		if err := c.Bind(cfg); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		if err := service.Upsert(cfg); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, cfg)
	}
}

func (s *Server) getDashboardStats(service *services.DashboardService) echo.HandlerFunc {
	return func(c echo.Context) error {
		stats, err := service.GetStats()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, stats)
	}
}

func (s *Server) getTimeline(service *services.DashboardService) echo.HandlerFunc {
	return func(c echo.Context) error {
		entityType := c.QueryParam("entity_type")
		entityID := 0
		c.QueryParam("entity_id")

		events, err := service.GetTimeline(entityType, uint(entityID))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, events)
	}
}

func (s *Server) getTrace(service *services.DashboardService) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := 0
		c.Param("id")

		events, err := service.GetTimeline("", uint(id))
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, events)
	}
}

func (s *Server) exportReport() echo.HandlerFunc {
	return func(c echo.Context) error {
		req := new(struct {
			Format string   `json:"format"`
			Types  []string `json:"types"`
		})
		if err := c.Bind(req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}

		return c.JSON(http.StatusOK, map[string]string{"message": "Export not implemented"})
	}
}