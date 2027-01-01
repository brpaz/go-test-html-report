package generator

import (
	"cmp"
	"slices"
	"strings"

	"github.com/brpaz/go-test-html-report/internal/report"
)

const slowestLimit = 10

// templateData holds the data passed to the templates.
type templateData struct {
	report.Report
	Suites        []suiteView
	Slowest       []slowTest
	GeneratedAt   string
	Title         string
	TotalTests    int
	PassedTests   int
	FailedTests   int
	SkippedTests  int
	TotalDuration float64
}

type suiteView struct {
	report.TestSuite
	Tests                   []*testNode
	Passed, Failed, Skipped int
}

type testNode struct {
	report.TestCase
	ShortName string
	Subtests  []*testNode
}

type slowTest struct {
	report.TestCase
	Package string
}

func newTemplateData(result report.Report) templateData {
	data := templateData{Report: result}

	for _, suite := range result.TestSuites {
		view := suiteView{TestSuite: suite, Tests: testTree(suite.TestCases)}
		topLevelDuration := 0.0

		for _, testCase := range suite.TestCases {
			switch testCase.Status {
			case report.StatusPass:
				view.Passed++
			case report.StatusFail:
				view.Failed++
			case report.StatusSkip:
				view.Skipped++
			}
			if !strings.Contains(testCase.Name, "/") {
				topLevelDuration += testCase.Duration
			}
			if testCase.Duration > 0 {
				data.Slowest = append(data.Slowest, slowTest{TestCase: testCase, Package: suite.Name})
			}
		}

		data.TotalTests += len(suite.TestCases)
		data.PassedTests += view.Passed
		data.FailedTests += view.Failed
		data.SkippedTests += view.Skipped
		// Subtest time is already part of the parent's, and the package time
		// also covers TestMain and parallel execution.
		data.TotalDuration += cmp.Or(suite.Duration, topLevelDuration)
		data.Suites = append(data.Suites, view)
	}

	slices.SortStableFunc(data.Slowest, func(a, b slowTest) int {
		return cmp.Compare(b.Duration, a.Duration)
	})
	data.Slowest = data.Slowest[:min(len(data.Slowest), slowestLimit)]

	return data
}

// testTree nests each subtest under its parent. Parents precede their subtests.
func testTree(testCases []report.TestCase) []*testNode {
	var roots []*testNode
	nodes := make(map[string]*testNode, len(testCases))

	for _, testCase := range testCases {
		node := &testNode{TestCase: testCase, ShortName: testCase.Name}
		nodes[testCase.Name] = node

		// A subtest name may itself contain slashes, so look for the longest
		// prefix that is a known test.
		var parent *testNode
		for i := strings.LastIndex(testCase.Name, "/"); i > 0; i = strings.LastIndex(testCase.Name[:i], "/") {
			if parent = nodes[testCase.Name[:i]]; parent != nil {
				node.ShortName = testCase.Name[i+1:]
				break
			}
		}

		if parent == nil {
			roots = append(roots, node)
		} else {
			parent.Subtests = append(parent.Subtests, node)
		}
	}

	return roots
}
