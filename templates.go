package imagor

import (
	"embed"
	"html/template"
	"net/http"
)

//go:embed templates/*.html
var templatesFS embed.FS

var (
	landingTemplate *template.Template
	uploadTemplate  *template.Template
)

type TemplateData struct {
	Version string
	Path    string
	Params  interface{}
}

func init() {
	var err error

	landingTemplate, err = template.ParseFS(templatesFS, "templates/landing.html")
	if err != nil {
		panic("failed to parse landing template: " + err.Error())
	}

	uploadTemplate, err = template.ParseFS(templatesFS, "templates/upload.html")
	if err != nil {
		panic("failed to parse upload template: " + err.Error())
	}
}

func renderLandingPage(w http.ResponseWriter) { _ = "STUB: not implemented"; return }

func renderUploadForm(w http.ResponseWriter, path string) { _ = "STUB: not implemented"; return }
