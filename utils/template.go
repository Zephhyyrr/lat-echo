package utils

import (
	"html/template"
	"io"

	"github.com/labstack/echo/v4"
	"github.com/zephhyyrr/lat-echo/public"
)

type Template struct {
	templates *template.Template
}

func (t *Template) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	return t.templates.ExecuteTemplate(w, name, data)
}

func SetHTMLTemplateRenderer(e *echo.Echo) {
	t := &Template{
		templates: template.Must(template.ParseFS(public.Files, "*.html")),
	}

	e.Renderer = t
}
