// Package report формує самодостатній HTML для перегляду у браузері.
package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"time"

	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer"
	"github.com/simpsonu228qw-commits/f1-lap-analyzer/analyzer/dataset"
)

// Go додає текст шаблону до програми під час збирання.
//
//go:embed report.tmpl.html
var source string

type lap struct {
	Number int
	Time   analyzer.LapTime
}

type page struct {
	Variant     int
	Mode        string
	Source      string
	Seed        *int64
	ObtainedAt  string
	GeneratedAt string
	Result      analyzer.Report
	TotalTime   string
	Rows        []lap
}

func Render(data dataset.Dataset, result analyzer.Report, mode string, now time.Time) ([]byte, error) {
	view := page{
		Variant:     data.Variant,
		Mode:        mode,
		Source:      data.Source,
		Seed:        data.Seed,
		ObtainedAt:  data.ObtainedAt,
		GeneratedAt: now.UTC().Format(time.RFC3339),
		Result:      result,
		TotalTime:   analyzer.FormatDuration(result.Stats.Sum),
	}
	for i, value := range result.Times {
		view.Rows = append(view.Rows, lap{Number: i + 1, Time: value})
	}
	return renderTemplate(source, view)
}

func renderTemplate(text string, view page) ([]byte, error) {
	tmpl, err := template.New("laps").Option("missingkey=error").Parse(text)
	if err != nil {
		return nil, fmt.Errorf("розбір шаблону: %w", err)
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, view); err != nil {
		return nil, fmt.Errorf("заповнення шаблону: %w", err)
	}
	return output.Bytes(), nil
}
