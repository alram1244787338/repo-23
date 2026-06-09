package api

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Server struct {
	app    *echo.Echo
	router *Router
}

func NewServer(cfg interface{}, db interface{}) *Server {
	e := echo.New()
	e.Use(corsMiddleware())
	router := NewRouter(e, db)
	router.SetupRoutes()
	return &Server{app: e, router: router}
}

func (s *Server) Start(addr string) error {
	return s.app.Start(addr)
}

func corsMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Response().Header().Set("Access-Control-Allow-Origin", "*")
			c.Response().Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Response().Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if c.Request().Method == "OPTIONS" {
				return c.NoContent(http.StatusOK)
			}
			return next(c)
		}
	}
}