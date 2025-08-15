package junitparser

import (
	"encoding/xml"
	"fmt"
	"log/slog"
	"os"
)

type Testsuites struct {
	XMLName   xml.Name    `xml:"testsuites"`
	Name      string      `xml:"name,attr"`
	Tests     int         `xml:"tests,attr"`
	Failures  int         `xml:"failures,attr"`
	Errors    int         `xml:"errors,attr"`
	Time      string      `xml:"time,attr"`
	Timestamp string      `xml:"timestamp,attr,omitempty"`
	Suites    []Testsuite `xml:"testsuite"`
}

// Testsuite corresponds to a <testsuite> element.
type Testsuite struct {
	XMLName    xml.Name    `xml:"testsuite"`
	Name       string      `xml:"name,attr"`
	Hostname   string      `xml:"hostname,attr,omitempty"`
	Package    string      `xml:"package,attr,omitempty"`
	Tests      int         `xml:"tests,attr"`
	Failures   int         `xml:"failures,attr"`
	Errors     int         `xml:"errors,attr"`
	Skipped    int         `xml:"skipped,attr"`
	Time       string      `xml:"time,attr"`
	Timestamp  string      `xml:"timestamp,attr,omitempty"`
	Properties *[]Property `xml:"properties>property,omitempty"`
	Testcases  []Testcase  `xml:"testcase,omitempty"`
	SystemOut  string      `xml:"system-out,omitempty"`
	SystemErr  string      `xml:"system-err,omitempty"`
}

// Property represents <property> items inside <properties>
type Property struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

// Testcase corresponds to a <testcase> element.
type Testcase struct {
	XMLName    xml.Name    `xml:"testcase"`
	Classname  string      `xml:"classname,attr"`
	Name       string      `xml:"name,attr"`
	Time       string      `xml:"time,attr"`
	Skipped    *Skipped    `xml:"skipped"`
	Failure    *Failure    `xml:"failure"`
	Error      *Error      `xml:"error"`
	SystemOut  string      `xml:"system-out,omitempty"`
	SystemErr  string      `xml:"system-err,omitempty"`
	Properties *[]Property `xml:"properties>property,omitempty"`
}

// Failure corresponds to <failure> inside a testcase.
type Failure struct {
	Message string `xml:"message,attr,omitempty"`
	Type    string `xml:"type,attr,omitempty"`
	Body    string `xml:",chardata"`
}

// Error corresponds to <error> inside a testcase.
type Error struct {
	Message string `xml:"message,attr,omitempty"`
	Type    string `xml:"type,attr,omitempty"`
	Body    string `xml:",chardata"`
}

// Skipped corresponds to <skipped> inside a testcase.
type Skipped struct {
	Message string `xml:"message,attr,omitempty"`
	Body    string `xml:",chardata"`
}

// TotalSkipped returns the total number of skipped tests across all test suites
func (ts *Testsuites) TotalSkipped() int {
	total := 0
	for _, suite := range ts.Suites {
		total += suite.Skipped
	}
	return total
}

// TotalFailed returns the total number of failed tests across all test suites
func (ts *Testsuites) TotalFailed() int {
	total := 0
	for _, suite := range ts.Suites {
		total += suite.Failures + suite.Errors
	}
	return total
}

// TotalCases returns the total number of test cases across all test suites
func (ts *Testsuites) TotalCases() int {
	total := 0
	for _, suite := range ts.Suites {
		total += suite.Tests
	}
	return total
}

// TotalPassed returns the total number of passed tests across all test suites
func (ts *Testsuites) TotalPassed() int {
	return ts.TotalCases() - ts.TotalFailed() - ts.TotalSkipped()
}

// ParseJunit loads and parses the JUnit XML file
func ParseJunit(path string) (*Testsuites, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			slog.Warn("failed to close file", "error", err, "component", "junitparser")
		}
	}()

	var suites Testsuites
	if err := xml.NewDecoder(file).Decode(&suites); err != nil {
		return nil, fmt.Errorf("failed to decode XML: %w", err)
	}
	return &suites, nil
}
