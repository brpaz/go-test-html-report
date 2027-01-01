package report

import "strings"

const (
	StatusPass    = "pass"
	StatusFail    = "fail"
	StatusSkip    = "skip"
	StatusRunning = "running"
)

type Report struct {
	TestSuites []TestSuite
	// Other holds input lines that are not test2json events, such as errors
	// printed by the go command when the input includes stderr.
	Other []string
}

// Failed reports whether any test, package or the go command itself failed.
func (r Report) Failed() bool {
	for _, line := range r.Other {
		if strings.HasPrefix(line, "FAIL") {
			return true
		}
	}
	for _, suite := range r.TestSuites {
		if suite.Status == StatusFail {
			return true
		}
		for _, testCase := range suite.TestCases {
			if testCase.Status == StatusFail {
				return true
			}
		}
	}
	return false
}

type TestSuite struct {
	Name     string
	Status   string
	Duration float64
	Coverage string
	// Output is the package-level output, including compiler errors.
	Output    []string
	TestCases []TestCase
}

// FailedOutsideTests reports a package failure that no test accounts for,
// such as a build error or a panic in TestMain.
func (s TestSuite) FailedOutsideTests() bool {
	if s.Status != StatusFail {
		return false
	}
	for _, testCase := range s.TestCases {
		if testCase.Status == StatusFail {
			return false
		}
	}
	return true
}

type TestCase struct {
	Name     string
	Status   string
	Duration float64
	Output   []string
}
