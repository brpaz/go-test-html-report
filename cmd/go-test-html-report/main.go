package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/urfave/cli/v3"

	"github.com/brpaz/go-test-html-report/internal/generator"
)

const devVersion = "0.0.0-dev"

var (
	version = devVersion
	commit  = "none"
	date    = "unknown"
)

var errNoInput = errors.New("no input: pipe 'go test -json' into this command or pass --input")

func main() {
	if err := newCommand(os.Stdin).Run(context.Background(), os.Args); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// buildVersion falls back to the module version, which is what 'go install' records.
func buildVersion() string {
	if version != devVersion {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

func newCommand(stdin io.Reader) *cli.Command {
	return &cli.Command{
		Name:    "go-test-html-report",
		Usage:   "generate HTML report from Go test results",
		Version: fmt.Sprintf("%s (commit: %s, date: %s)", buildVersion(), commit, date),
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output file for the HTML report",
				Value:   "report.html",
			},
			&cli.StringFlag{
				Name:    "input",
				Aliases: []string{"i"},
				Usage:   "Input file containing Go test results (use '-' for stdin)",
				Value:   "-",
			},
			&cli.StringFlag{
				Name:    "title",
				Aliases: []string{"t"},
				Usage:   "Title for the HTML report",
				Value:   generator.ReportTitle,
			},
			&cli.StringFlag{
				Name:    "summary",
				Aliases: []string{"s"},
				Usage:   "Append a Markdown summary to this file, e.g. $GITHUB_STEP_SUMMARY",
			},
			&cli.BoolFlag{
				Name:  "fail-on-error",
				Usage: "Exit with status 1 if the results contain a failure",
			},
		},
		EnableShellCompletion: true,
		Description: `
			go-test-html-report is a CLI tool that generates an HTML report from Go test results.
			It processes the output of 'go test' and creates a user-friendly HTML report.

			Examples:
			  go test -json ./... | go-test-html-report -o report.html
			  go-test-html-report -i test_results.json -o report.html`,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return generateReport(ctx, cmd, stdin)
		},
	}
}

func generateReport(ctx context.Context, cmd *cli.Command, stdin io.Reader) error {
	opts := []generator.Option{
		generator.WithOutputFile(cmd.String("output")),
		generator.WithTitle(cmd.String("title")),
		generator.WithSummaryFile(cmd.String("summary")),
		generator.WithFailOnError(cmd.Bool("fail-on-error")),
	}

	if input := cmd.String("input"); input == "-" {
		if isTerminal(stdin) {
			return errNoInput
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			return fmt.Errorf("failed to read from stdin: %w", err)
		}
		opts = append(opts, generator.WithInputData(data))
	} else {
		opts = append(opts, generator.WithInputFile(input))
	}

	reporter, err := generator.New(opts...)
	if err != nil {
		return err
	}
	return reporter.Generate(ctx)
}

func isTerminal(r io.Reader) bool {
	file, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
