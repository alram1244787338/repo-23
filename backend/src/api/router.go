package api

import (
	"database/sql"
	"net/http"
	"strconv"

	"tax-review-console/src/db"
	"tax-review-console/src/repositories"
	"tax-review-console/src/schemas"
	"tax-review-console/src/services"

	"github.com/labstack/echo/v4"
)

type Router struct {
	app            *echo.Echo
	db             *sql.DB
	packageHandler *DeclarationPackageHandler
	invoiceHandler *InvoiceHandler
	taxPeriodHandler *TaxPeriodHandler
	caliberHandler *CaliberHandler
	discrepancyHandler *DiscrepancyHandler
	attachmentHandler *AttachmentHandler
	submissionHandler *SubmissionHandler
	processRecordHandler *ProcessRecordHandler
	exceptionHandler *ExceptionHandler
	dashboardHandler *DashboardHandler
	reportHandler *ReportHandler
	configHandler *ConfigHandler
}

func NewRouter(app *echo.Echo, database interface{}) *Router {
	d := database.(*db.Database).GetDB()

	packageRepo := repositories.NewDeclarationPackageRepository(d)
	invoiceRepo := repositories.NewInvoiceSummaryRepository(d)
	taxPeriodRepo := repositories.NewTaxPeriodRepository(d)
	caliberRepo := repositories.NewCaliberDescriptionRepository(d)
	discrepancyRepo := repositories.NewDiscrepancyListRepository(d)
	attachRepo := repositories.NewAttachmentRepository(d)
	submissionRepo := repositories.NewSubmissionRecordRepository(d)
	processRepo := repositories.NewProcessRecordRepository(d)
	exceptionRepo := repositories.NewExceptionEventRepository(d)
	configRepo := repositories.NewConfigRepository(d)
	timelineRepo := repositories.NewTimelineEventRepository(d)

	packageSvc := services.NewDeclarationPackageService(packageRepo, invoiceRepo, attachRepo, exceptionRepo, timelineRepo, configRepo)
	invoiceSvc := services.NewInvoiceService(invoiceRepo, timelineRepo)
	taxPeriodSvc := services.NewTaxPeriodService(taxPeriodRepo, timelineRepo)
	caliberSvc := services.NewCaliberService(caliberRepo, timelineRepo)
	discrepancySvc := services.NewDiscrepancyService(discrepancyRepo, attachRepo, caliberRepo, timelineRepo, configRepo)
	attachSvc := services.NewAttachmentService(attachRepo, timelineRepo)
	submissionSvc := services.NewSubmissionService(submissionRepo, timelineRepo)
	processSvc := services.NewProcessRecordService(processRepo, timelineRepo)
	exceptionSvc := services.NewExceptionService(exceptionRepo, attachRepo, timelineRepo, configRepo)
	dashboardSvc := services.NewDashboardService(packageRepo, invoiceRepo, attachRepo, exceptionRepo, discrepancyRepo, timelineRepo, configRepo)
	reportSvc := services.NewReportService(packageRepo, invoiceRepo, attachRepo, exceptionRepo, discrepancyRepo, timelineRepo)
	configSvc := services.NewConfigService(configRepo)

	return &Router{
		app: app,
		db:  d,
		packageHandler: NewDeclarationPackageHandler(packageSvc),
		invoiceHandler: NewInvoiceHandler(invoiceSvc),
		taxPeriodHandler: NewTaxPeriodHandler(taxPeriodSvc),
		caliberHandler: NewCaliberHandler(caliberSvc),
		discrepancyHandler: NewDiscrepancyHandler(discrepancySvc),
		attachmentHandler: NewAttachmentHandler(attachSvc),
		submissionHandler: NewSubmissionHandler(submissionSvc),
		processRecordHandler: NewProcessRecordHandler(processSvc),
		exceptionHandler: NewExceptionHandler(exceptionSvc),
		dashboardHandler: NewDashboardHandler(dashboardSvc),
		reportHandler: NewReportHandler(reportSvc),
		configHandler: NewConfigHandler(configSvc),
	}
}

func (r *Router) SetupRoutes() {
	api := r.app.Group("/api/v1")

	api.GET("/packages", r.packageHandler.GetAll)
	api.POST("/packages", r.packageHandler.Create)
	api.GET("/packages/:id", r.packageHandler.GetByID)
	api.PUT("/packages/:id", r.packageHandler.Update)
	api.DELETE("/packages/:id", r.packageHandler.Delete)
	api.POST("/packages/:id/status", r.packageHandler.UpdateStatus)
	api.GET("/packages/:id/completeness", r.packageHandler.GetCompletenessRate)

	api.GET("/invoices", r.invoiceHandler.GetAll)
	api.POST("/invoices", r.invoiceHandler.Create)
	api.GET("/invoices/:id", r.invoiceHandler.GetByID)
	api.PUT("/invoices/:id", r.invoiceHandler.Update)
	api.DELETE("/invoices/:id", r.invoiceHandler.Delete)
	api.GET("/invoices/package/:packageId", r.invoiceHandler.GetByPackageID)

	api.GET("/tax-periods", r.taxPeriodHandler.GetAll)
	api.POST("/tax-periods", r.taxPeriodHandler.Create)
	api.GET("/tax-periods/:id", r.taxPeriodHandler.GetByID)
	api.PUT("/tax-periods/:id", r.taxPeriodHandler.Update)
	api.DELETE("/tax-periods/:id", r.taxPeriodHandler.Delete)

	api.GET("/calibers", r.caliberHandler.GetAll)
	api.POST("/calibers", r.caliberHandler.Create)
	api.GET("/calibers/:id", r.caliberHandler.GetByID)
	api.PUT("/calibers/:id", r.caliberHandler.Update)
	api.DELETE("/calibers/:id", r.caliberHandler.Delete)

	api.GET("/discrepancies", r.discrepancyHandler.GetAll)
	api.POST("/discrepancies", r.discrepancyHandler.Create)
	api.GET("/discrepancies/:id", r.discrepancyHandler.GetByID)
	api.PUT("/discrepancies/:id", r.discrepancyHandler.Update)
	api.DELETE("/discrepancies/:id", r.discrepancyHandler.Delete)
	api.POST("/discrepancies/:id/review", r.discrepancyHandler.Review)
	api.GET("/discrepancies/close-rate", r.discrepancyHandler.GetCloseRateBreakdown)

	api.GET("/attachments", r.attachmentHandler.GetAll)
	api.POST("/attachments", r.attachmentHandler.Create)
	api.GET("/attachments/:id", r.attachmentHandler.GetByID)
	api.PUT("/attachments/:id", r.attachmentHandler.Update)
	api.DELETE("/attachments/:id", r.attachmentHandler.Delete)
	api.GET("/attachments/package/:packageId", r.attachmentHandler.GetByPackageID)

	api.GET("/submissions", r.submissionHandler.GetAll)
	api.POST("/submissions", r.submissionHandler.Create)
	api.GET("/submissions/:id", r.submissionHandler.GetByID)
	api.PUT("/submissions/:id", r.submissionHandler.Update)
	api.DELETE("/submissions/:id", r.submissionHandler.Delete)
	api.GET("/submissions/package/:packageId", r.submissionHandler.GetByPackageID)

	api.GET("/process-records", r.processRecordHandler.GetAll)
	api.POST("/process-records", r.processRecordHandler.Create)
	api.GET("/process-records/:id", r.processRecordHandler.GetByID)
	api.PUT("/process-records/:id", r.processRecordHandler.Update)
	api.DELETE("/process-records/:id", r.processRecordHandler.Delete)
	api.GET("/process-records/package/:packageId", r.processRecordHandler.GetByPackageID)

	api.GET("/exceptions", r.exceptionHandler.GetAll)
	api.POST("/exceptions", r.exceptionHandler.Create)
	api.GET("/exceptions/:id", r.exceptionHandler.GetByID)
	api.PUT("/exceptions/:id", r.exceptionHandler.Update)
	api.DELETE("/exceptions/:id", r.exceptionHandler.Delete)
	api.PUT("/exceptions/:id/close", r.exceptionHandler.Close)
	api.PUT("/exceptions/:id/assign", r.exceptionHandler.Assign)
	api.GET("/exceptions/open", r.exceptionHandler.GetOpenExceptions)

	api.GET("/dashboard/stats", r.dashboardHandler.GetStats)
	api.GET("/dashboard/timeline", r.dashboardHandler.GetTimeline)
	api.GET("/dashboard/completeness/:packageId", r.dashboardHandler.GetCompletenessRate)

	api.POST("/reports/export", r.reportHandler.Export)

	api.GET("/configs", r.configHandler.GetAll)
	api.GET("/configs/:key", r.configHandler.GetByKey)
	api.PUT("/configs/:key", r.configHandler.Upsert)
	api.DELETE("/configs/:key", r.configHandler.Delete)

	api.POST("/batch/recalculate", r.BatchRecalculate)
}

func (r *Router) BatchRecalculate(c echo.Context) error {
	var req schemas.BatchRecalculateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	results := make(map[string]interface{})

	for _, entityType := range req.EntityTypes {
		switch entityType {
		case "completeness":
			packages, _ := repositories.NewDeclarationPackageRepository(r.db).GetAll(1000, 0)
			completenessRates := make(map[int]float64)
			for _, pkg := range packages {
				dashboardSvc := r.dashboardHandler.service
				rate, _ := dashboardSvc.GetCompletenessRate(pkg.ID)
				completenessRates[pkg.ID] = rate
			}
			results["completeness_rates"] = completenessRates
		}
	}

	return c.JSON(http.StatusOK, results)
}

func getLimit(c echo.Context) int {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit <= 0 {
		limit = 20
	}
	return limit
}

func getOffset(c echo.Context) int {
	offset, _ := strconv.Atoi(c.QueryParam("offset"))
	if offset < 0 {
		offset = 0
	}
	return offset
}