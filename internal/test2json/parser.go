package test2json

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/brpaz/go-test-html-report/internal/report"
)

var ErrNoTestEvents = errors.New("no test2json events found, was the input produced by 'go test -json'?")

var coveragePattern = regexp.MustCompile(`coverage: (\d+(?:\.\d+)?%) of statements`)

type TestEvent struct {
	Time        time.Time // encodes as an RFC3339-format string
	Action      string
	Package     string
	Test        string
	Elapsed     float64 // seconds
	Output      string
	ImportPath  string // set on build-output and build-fail events
	FailedBuild string // ImportPath of the build that made a package fail
}

type suiteBuilder struct {
	suite report.TestSuite
	tests map[string]int // test name to index in suite.TestCases
}

// Parse parses the output of 'go test -json'. Suites are sorted by package name.
func Parse(data []byte) (report.Report, error) {
	var result report.Report

	suites := make(map[string]*suiteBuilder)
	buildOutput := make(map[string][]string)
	events := 0

	for rest := bytes.TrimSpace(data); len(rest) > 0; rest = bytes.TrimSpace(rest) {
		if rest[0] != '{' {
			line, remaining, _ := bytes.Cut(rest, []byte("\n"))
			result.Other = append(result.Other, string(bytes.TrimSpace(line)))
			rest = remaining
			continue
		}

		// Decoding by value rather than by line also accepts indented JSON.
		var event TestEvent
		decoder := json.NewDecoder(bytes.NewReader(rest))
		if err := decoder.Decode(&event); err != nil {
			offset := bytes.LastIndex(data, rest)
			return report.Report{}, fmt.Errorf("line %d: %w", bytes.Count(data[:offset], []byte("\n"))+1, err)
		}
		rest = rest[decoder.InputOffset():]
		events++

		if event.Action == "build-output" {
			buildOutput[event.ImportPath] = append(buildOutput[event.ImportPath], strings.TrimSuffix(event.Output, "\n"))
			continue
		}
		if event.Package == "" {
			continue
		}

		builder := suites[event.Package]
		if builder == nil {
			builder = &suiteBuilder{
				suite: report.TestSuite{Name: event.Package},
				tests: make(map[string]int),
			}
			suites[event.Package] = builder
		}

		if event.Test == "" {
			applyPackageEvent(&builder.suite, event, buildOutput)
		} else {
			applyTestEvent(builder, event)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(suites)) {
		suite := suites[name].suite
		// A test with no final event was interrupted by a panic or timeout.
		for i := range suite.TestCases {
			if suite.TestCases[i].Status == report.StatusRunning {
				suite.TestCases[i].Status = report.StatusFail
			}
		}
		result.TestSuites = append(result.TestSuites, suite)
	}

	if events == 0 && len(result.Other) > 0 && !result.Failed() {
		return report.Report{}, ErrNoTestEvents
	}

	return result, nil
}

func applyPackageEvent(suite *report.TestSuite, event TestEvent, buildOutput map[string][]string) {
	switch event.Action {
	case "output":
		if match := coveragePattern.FindStringSubmatch(event.Output); match != nil {
			suite.Coverage = match[1]
		}
		suite.Output = append(suite.Output, strings.TrimSuffix(event.Output, "\n"))
	case report.StatusPass, report.StatusFail, report.StatusSkip:
		suite.Status = event.Action
		suite.Duration = event.Elapsed
		if event.FailedBuild != "" {
			suite.Output = append(slices.Clone(buildOutput[event.FailedBuild]), suite.Output...)
		}
	}
}

func applyTestEvent(builder *suiteBuilder, event TestEvent) {
	index, ok := builder.tests[event.Test]
	if !ok {
		index = len(builder.suite.TestCases)
		builder.tests[event.Test] = index
		builder.suite.TestCases = append(builder.suite.TestCases, report.TestCase{
			Name:   event.Test,
			Status: report.StatusRunning,
		})
	}
	testCase := &builder.suite.TestCases[index]

	switch event.Action {
	case "output":
		if event.Output != "" {
			testCase.Output = append(testCase.Output, strings.TrimSuffix(event.Output, "\n"))
		}
	case report.StatusPass, report.StatusFail, report.StatusSkip:
		testCase.Status = event.Action
		testCase.Duration = event.Elapsed
	}
}
