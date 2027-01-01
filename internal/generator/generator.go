package generator

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"os"
	"time"

	texttemplate "text/template"

	"github.com/brpaz/go-test-html-report/internal/report"
	"github.com/brpaz/go-test-html-report/internal/test2json"
)

//go:embed templates
var templateFS embed.FS

var (
	ErrInputFileIsRequired   = errors.New("input file or stdin data is required")
	ErrOutputFileIsRequired  = errors.New("output file is required")
	ErrInputFileDoesNotExist = errors.New("input file does not exist")
	ErrTestsFailed           = errors.New("tests failed")
)

const (
	ReportTemplate  = "templates/report.html"
	SummaryTemplate = "templates/summary.md"
	ReportTitle     = "Go Test Report"
)

// HTMLGenerator is the main struct for generating HTML reports.
type HTMLGenerator struct {
	InputFile  string
	InputData  []byte
	OutputFile string
	Title      string
	// SummaryFile receives a Markdown summary. It is appended to, so that it
	// can point at $GITHUB_STEP_SUMMARY.
	SummaryFile string
	FailOnError bool
}

// Validate checks if the HTMLGenerator has valid configuration.
func (g *HTMLGenerator) Validate() error {
	var errs []error

	// Either InputFile or InputData must be provided
	if g.InputFile == "" && len(g.InputData) == 0 {
		errs = append(errs, ErrInputFileIsRequired)
	}

	if g.OutputFile == "" {
		errs = append(errs, ErrOutputFileIsRequired)
	}

	// Check if input file exists (only if InputFile is provided)
	if g.InputFile != "" {
		if _, err := os.Stat(g.InputFile); os.IsNotExist(err) {
			errs = append(errs, ErrInputFileDoesNotExist)
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

type Option func(*HTMLGenerator)

// WithInputFile sets the input file for the HTML report generator.
func WithInputFile(inputFile string) Option {
	return func(g *HTMLGenerator) {
		g.InputFile = inputFile
	}
}

// WithOutputFile sets the output file for the HTML report generator.
func WithOutputFile(outputFile string) Option {
	return func(g *HTMLGenerator) {
		g.OutputFile = outputFile
	}
}

// WithTitle sets the title for the HTML report.
func WithTitle(title string) Option {
	return func(g *HTMLGenerator) {
		g.Title = title
	}
}

// WithInputData sets the input data directly for the HTML report generator.
func WithInputData(data []byte) Option {
	return func(g *HTMLGenerator) {
		g.InputData = data
	}
}

// WithSummaryFile appends a Markdown summary of the results to the given file.
func WithSummaryFile(summaryFile string) Option {
	return func(g *HTMLGenerator) {
		g.SummaryFile = summaryFile
	}
}

// WithFailOnError makes Generate return ErrTestsFailed, after writing the
// report, when the results contain a failure.
func WithFailOnError(failOnError bool) Option {
	return func(g *HTMLGenerator) {
		g.FailOnError = failOnError
	}
}

// New creates a new HTMLReportGenerator with the provided options.
func New(opts ...Option) (*HTMLGenerator, error) {
	g := &HTMLGenerator{
		Title: ReportTitle,
	}
	for _, opt := range opts {
		opt(g)
	}

	if err := g.Validate(); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	return g, nil
}

// Generate generates the HTML report from the input file or data to the output file.
func (g *HTMLGenerator) Generate(ctx context.Context) error {
	var data []byte
	var err error

	if len(g.InputData) > 0 {
		fmt.Printf("Generating HTML report from stdin to %s\n", g.OutputFile)
		data = g.InputData
	} else {
		fmt.Printf("Generating HTML report from %s to %s\n", g.InputFile, g.OutputFile)
		data, err = os.ReadFile(g.InputFile)
		if err != nil {
			return fmt.Errorf("failed to read input file: %w", err)
		}
	}

	result, err := test2json.Parse(data)
	if err != nil {
		return fmt.Errorf("failed to parse input file: %w", err)
	}

	templateData := newTemplateData(result)
	templateData.Title = g.Title
	templateData.GeneratedAt = time.Now().Format(time.RFC3339)

	tmpl, err := template.New("report.html").Funcs(template.FuncMap{
		"formatDuration": formatDuration,
		"statusIcon":     statusIcon,
	}).ParseFS(templateFS, ReportTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	if err := writeTemplate(g.OutputFile, os.O_TRUNC, tmpl, templateData); err != nil {
		return err
	}

	if g.SummaryFile != "" {
		summary, err := texttemplate.New("summary.md").Funcs(texttemplate.FuncMap{
			"formatDuration": formatDuration,
		}).ParseFS(templateFS, SummaryTemplate)
		if err != nil {
			return fmt.Errorf("failed to parse summary template: %w", err)
		}
		if err := writeTemplate(g.SummaryFile, os.O_APPEND, summary, templateData); err != nil {
			return err
		}
	}

	fmt.Printf("HTML report generated successfully: %s\n", g.OutputFile)

	if g.FailOnError && result.Failed() {
		return ErrTestsFailed
	}
	return nil
}

type executor interface {
	Execute(w io.Writer, data any) error
}

func writeTemplate(path string, mode int, tmpl executor, data templateData) (err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|mode, 0o644)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}
	return nil
}

func statusIcon(status string) string {
	switch status {
	case report.StatusPass:
		return "✓"
	case report.StatusFail:
		return "✗"
	case report.StatusSkip:
		return "⚠"
	default:
		return "?"
	}
}

// formatDuration formats duration in seconds to a readable string
func formatDuration(seconds float64) string {
	if seconds < 0.001 {
		return "< 1ms"
	}
	if seconds < 1 {
		return fmt.Sprintf("%.0fms", seconds*1000)
	}
	return fmt.Sprintf("%.2fs", seconds)
}
