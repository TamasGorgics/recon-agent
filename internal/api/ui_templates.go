package api

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
)

// uiTemplatesFS holds the server-rendered approval UI pages. Every template is
// parsed by html/template, so every interpolated value is auto-escaped and
// user data is never marked template.HTML.
//
//go:embed templates/*.html
var uiTemplatesFS embed.FS

const uiTemplatePattern = "templates/*.html"

// Page data. Templates only receive these concrete structs; handlers never pass
// maps or raw request values.

type uiLoginPage struct {
	Title string
	CSRF  string
}

type uiErrorPage struct {
	Title   string
	Message string
}

type uiResultPage struct {
	OK       bool
	Message  string
	CasePath string
}

// uiTemplates is the parsed template set shared by every UI page.
type uiTemplates struct {
	set *template.Template
}

func newUITemplates() (*uiTemplates, error) {
	set, err := template.ParseFS(uiTemplatesFS, uiTemplatePattern)
	if err != nil {
		return nil, fmt.Errorf("parse ui templates: %w", err)
	}
	return &uiTemplates{set: set}, nil
}

// execute renders one named template into a buffer. Rendering happens before
// any header or body byte is committed, so a template error can still produce a
// complete error response.
func (t *uiTemplates) execute(name string, data any) ([]byte, error) {
	var buffer bytes.Buffer
	if err := t.set.ExecuteTemplate(&buffer, name, data); err != nil {
		return nil, fmt.Errorf("render ui template %q: %w", name, err)
	}
	return buffer.Bytes(), nil
}
