package presentation

import (
	_ "embed"
	"html/template"
	"io"
	"time"

	"github.com/Naziks08/rfmth/analyzer"
)

//go:embed report.tmpl.html
var htmlSource string

type HTMLReport struct {
	Report                analyzer.MatchReport
	Mode                  string
	AcquiredAt, CreatedAt time.Time
	Live                  bool
}

func WriteHTML(w io.Writer, view HTMLReport) error {
	return renderHTML(w, htmlSource, view)
}

func renderHTML(w io.Writer, source string, view HTMLReport) error {
	t, err := template.New("matches").Funcs(template.FuncMap{
		"position":  func(index int) int { return index + 1 },
		"timestamp": func(t time.Time) string { return t.Format(time.RFC3339Nano) },
	}).Option("missingkey=error").Parse(source)
	if err != nil {
		return err
	}
	return t.Execute(w, view)
}
