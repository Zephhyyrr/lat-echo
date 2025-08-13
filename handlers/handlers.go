package handlers

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"github.com/zephhyyrr/lat-echo/configs"
	"github.com/zephhyyrr/lat-echo/services"
	"github.com/zephhyyrr/lat-echo/utils"
)

type Handlers struct {
	BookHandler
}

func New(s *services.Services) *Handlers {
	return &Handlers{
		BookHandler: &bookHandler{s.Book},
	}
}

func SetDefault(e *echo.Echo) {
	utils.SetHTMLTemplateRenderer(e)

	e.GET("/", func(c echo.Context) error {
		return c.Render(http.StatusOK, "data", configs.Auth0Config)
	})
	e.GET("/healthcheck", HealthCheckHandler)
	e.GET("/swagger/*", echoSwagger.WrapHandler)
}

func SetApi(e *echo.Echo, h *Handlers, m echo.MiddlewareFunc) {
	g := e.Group("/test-go/api")
	// g.Use(m)

	// Book
	g.POST("/book", h.BookHandler.CreateBook)
	g.PUT("/book/:id", h.BookHandler.UpdateBook)
	g.GET("/book", h.BookHandler.GetBooks)
	g.DELETE("/book/:id", h.BookHandler.DeleteBook)
}

func Echo() *echo.Echo {
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
	}))
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Skipper: func(c echo.Context) bool {
			if strings.Contains(c.Request().URL.Path, "swagger") {
				return true
			}
			return false
		},
	}))

	return e
}
