package htmlreport

import (
	"fmt"
	"html/template"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"reporter/internal/junitparser"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// TemplateData represents the Data for the HTML template
type TemplateData struct {
	ReportTitle          string
	ReportSubtitle       string
	TotalTests           int
	TotalPassed          int
	FailedCount          int
	ErrorCount           int
	SkippedCount         int
	PassRatePercent      int
	PassRateCardClass    string
	TotalDuration        string
	ShowRegressions      bool
	AllRegressionTypes   []string
	TotalRegressions     int
	RegressionCardClass  string
	ShowTestSuiteStats   bool
	SuiteStats           []SuiteStatData
	TestSuites           []TestSuiteData
	ShowRegressionFilter bool
	GeneratedTime        string
	ReportFooter         string
	ReportSource         string
}

// SuiteStatData represents statistics for a test suite in the stats bar
type SuiteStatData struct {
	Name        string
	Total       int
	Passed      int
	StatusClass string
}

// TestSuiteData represents a test suite for the template
type TestSuiteData struct {
	SafeName        string
	DisplayName     string
	OverallStatus   string
	StatusText      string
	Duration        string
	PassRate        int
	Regressions     int
	ShowRegressions bool
	TestCases       []TestCaseData
}

// TestCaseData represents a test case for the template
type TestCaseData struct {
	Name               string
	Endpoint           string
	Status             string
	StatusText         string
	Duration           string
	ShowRegressionInfo bool
	RegressionType     string
	RegressionText     string
	ChangeMetric       string
	ChangeMetricClass  string
	PriorityClass      string
	HasFailure         bool
	HasError           bool
	HasSkipped         bool
	HasDetails         bool
	HasMetrics         bool
	HasTestProperties  bool
	FailureMessage     string
	ErrorMessage       string
	SkippedMessage     string
	Metrics            []MetricData
	TestProperties     []PropertyData
}

// MetricData represents a performance metric with baseline comparison
type MetricData struct {
	Name          string
	CurrentValue  string
	BaselineValue string
	ChangePercent string
	ChangeClass   string
}

// PropertyData represents a test property
type PropertyData struct {
	Name  string
	Value string
}

const (
	DefaultReportTitle string = "OneBusAway API Validator"
)

var (
	TitleCaser cases.Caser = cases.Title(language.English)
)

// ProcessJUnitTemplate processes a JUnit XML file and generates an HTML report
func ProcessJUnitTemplate(xmlPath, templatePath, outputPath string, options ProcessOptions) error {
	// Parse the JUnit XML
	testsuites, err := junitparser.ParseJunit(xmlPath)
	if err != nil {
		return fmt.Errorf("failed to parse JUnit XML: %w", err)
	}

	// Convert to template data
	templateData := convertToTemplateData(testsuites, options)

	// Create template with custom functions
	funcMap := template.FuncMap{
		"hasSuffix": strings.HasSuffix,
		"hasPrefix": strings.HasPrefix,
		"printf":    fmt.Sprintf,
		"eq":        func(a, b string) bool { return a == b },
		"ne":        func(a, b string) bool { return a != b },
	}

	// Load and parse the template
	tmpl := template.New("junit-report-template.html").Funcs(funcMap)
	tmpl, err = tmpl.ParseFiles(templatePath)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	// Create output file
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	// Execute template
	if err := tmpl.Execute(outputFile, templateData); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

// ProcessOptions contains options for processing the template
type ProcessOptions struct {
	ReportTitle     string
	ReportSubtitle  string
	ShowRegressions bool
	ShowSuiteStats  bool
	ReportFooter    string
	ReportSource    string
}

// convertToTemplateData converts JUnit data to template data
func convertToTemplateData(testsuites *junitparser.Testsuites, options ProcessOptions) TemplateData {
	totalTests := testsuites.TotalCases()
	totalPassed := testsuites.TotalPassed()
	totalSkipped := testsuites.TotalSkipped()

	passRate := 0
	if totalTests > 0 {
		passRate = (totalPassed * 100) / totalTests
	}

	// Determine pass rate card class
	passRateCardClass := "success"
	if passRate < 100 {
		if passRate >= 80 {
			passRateCardClass = "warning"
		} else {
			passRateCardClass = "danger"
		}
	}

	// Count regressions if enabled
	totalRegressions := 0
	if options.ShowRegressions {
		totalRegressions = countRegressions(testsuites)
	}

	regressionCardClass := "success"
	if totalRegressions > 0 {
		regressionCardClass = "danger"
	}

	// Convert test suites
	var testSuitesData []TestSuiteData
	var suiteStats []SuiteStatData

	for _, suite := range testsuites.Suites {
		suiteData := convertTestSuite(suite, options.ShowRegressions)
		testSuitesData = append(testSuitesData, suiteData)

		if options.ShowSuiteStats {
			suitePassed := suite.Tests - suite.Failures - suite.Errors - suite.Skipped
			statusClass := "text-success"
			if suite.Failures > 0 || suite.Errors > 0 {
				statusClass = "text-danger"
			} else if suite.Skipped > 0 {
				statusClass = "text-warning"
			}

			suiteStats = append(suiteStats, SuiteStatData{
				Name:        cleanSuiteName(suite.Name),
				Total:       suite.Tests,
				Passed:      suitePassed,
				StatusClass: statusClass,
			})
		}
	}

	return TemplateData{
		ReportTitle:          options.ReportTitle,
		ReportSubtitle:       options.ReportSubtitle,
		TotalTests:           totalTests,
		TotalPassed:          totalPassed,
		FailedCount:          testsuites.Failures,
		ErrorCount:           testsuites.Errors,
		SkippedCount:         totalSkipped,
		PassRatePercent:      passRate,
		PassRateCardClass:    passRateCardClass,
		TotalDuration:        formatDuration(testsuites.Time),
		ShowRegressions:      options.ShowRegressions,
		AllRegressionTypes:   getRegressionTypes(testsuites),
		TotalRegressions:     totalRegressions,
		RegressionCardClass:  regressionCardClass,
		ShowTestSuiteStats:   options.ShowSuiteStats,
		SuiteStats:           suiteStats,
		TestSuites:           testSuitesData,
		ShowRegressionFilter: options.ShowRegressions,
		GeneratedTime:        time.Now().Format("January 2, 2006 at 3:04 PM MST"),
		ReportFooter:         options.ReportFooter,
		ReportSource:         options.ReportSource,
	}
}

// convertTestSuite converts a JUnit test suite to template data
func convertTestSuite(suite junitparser.Testsuite, showRegressions bool) TestSuiteData {
	passed := suite.Tests - suite.Failures - suite.Errors - suite.Skipped
	passRate := 0
	if suite.Tests > 0 {
		passRate = (passed * 100) / suite.Tests
	}

	overallStatus := "passed"
	statusText := fmt.Sprintf("%d/%d passed", passed, suite.Tests)

	if suite.Failures > 0 || suite.Errors > 0 {
		overallStatus = "failed"
	} else if suite.Skipped > 0 {
		overallStatus = "skipped"
	}

	regressions := 0
	if showRegressions {
		regressions = countSuiteRegressions(suite)
	}

	var testCases []TestCaseData
	for _, testCase := range suite.Testcases {
		testCases = append(testCases, convertTestCase(testCase, showRegressions))
	}

	return TestSuiteData{
		SafeName:        makeSafeName(suite.Name),
		DisplayName:     cleanSuiteName(suite.Name),
		OverallStatus:   overallStatus,
		StatusText:      statusText,
		Duration:        formatDuration(suite.Time),
		PassRate:        passRate,
		Regressions:     regressions,
		ShowRegressions: showRegressions,
		TestCases:       testCases,
	}
}

// convertTestCase converts a JUnit test case to template data
func convertTestCase(testCase junitparser.Testcase, showRegressions bool) TestCaseData {
	status := "passed"
	statusText := "Passed"
	priorityClass := ""

	if testCase.Failure != nil {
		status = "failed"
		statusText = "Failed"
		priorityClass = "priority"
	} else if testCase.Error != nil {
		status = "error"
		statusText = "Error"
		priorityClass = "priority"
	} else if testCase.Skipped != nil {
		status = "skipped"
		statusText = "Skipped"
	}

	// Extract regression info from properties
	regressionType := "none"
	regressionText := "Stable"
	changeMetric := ""
	changeMetricClass := "neutral"

	// Process properties into metrics and test properties
	metrics, testProperties := processProperties(testCase.Properties)

	if testCase.Properties != nil {
		for _, prop := range *testCase.Properties {
			switch prop.Name {
			case "regression_type":
				regressionText = formatRegressionText(prop.Value)
				regressionType = regressionText // keep both same for now
			case "regression_highlight":
				metricProp := getMetricProp(&testCase, "regression_highlight")
				if metricProp == nil {
					continue
				}
				actualMetric := getMetricData(metrics, metricProp.Value)
				if actualMetric == nil {
					continue
				}

				if val, err := strconv.ParseFloat(actualMetric.ChangePercent, 64); err == nil {
					if val > 0 {
						changeMetric = fmt.Sprintf("+%.1f%% %s", val, actualMetric.Name)
					} else if val < 0 {
						changeMetric = fmt.Sprintf("%.1f%% %s", val, actualMetric.Name)
					}
					changeMetricClass = actualMetric.ChangeClass
				}
			}
		}
	}

	return TestCaseData{
		Name:               testCase.Name,
		Endpoint:           extractEndpoint(testCase.Name, testCase.Classname),
		Status:             status,
		StatusText:         statusText,
		Duration:           formatDuration(testCase.Time),
		ShowRegressionInfo: showRegressions,
		RegressionType:     regressionType,
		RegressionText:     regressionText,
		ChangeMetric:       changeMetric,
		ChangeMetricClass:  changeMetricClass,
		PriorityClass:      priorityClass,
		HasFailure:         testCase.Failure != nil,
		HasError:           testCase.Error != nil,
		HasSkipped:         testCase.Skipped != nil,
		HasDetails:         testCase.Properties != nil && len(*testCase.Properties) > 0,
		HasMetrics:         len(metrics) > 0,
		HasTestProperties:  len(testProperties) > 0,
		FailureMessage:     getFailureMessage(testCase.Failure),
		ErrorMessage:       getErrorMessage(testCase.Error),
		SkippedMessage:     getSkippedMessage(testCase.Skipped),
		Metrics:            metrics,
		TestProperties:     testProperties,
	}
}

func getMetricProp(tc *junitparser.Testcase, name string) *junitparser.Property {
	if tc.Properties == nil {
		return nil
	}
	for _, v := range *tc.Properties {
		if v.Name == name {
			return &v
		}
	}
	return nil
}

func getMetricData(md []MetricData, name string) *MetricData {
	for _, v := range md {
		if v.Name == name {
			return &v
		}
	}
	return nil
}

// processProperties separates properties into metrics and test properties
func processProperties(properties *[]junitparser.Property) ([]MetricData, []PropertyData) {
	if properties == nil {
		return nil, nil
	}

	var metrics []MetricData
	var testProperties []PropertyData
	propertyMap := make(map[string]string)

	// First pass: create a map of all properties
	for _, prop := range *properties {
		propertyMap[prop.Name] = prop.Value
	}

	// Second pass: identify metrics and separate test properties
	processedMetrics := make(map[string]bool)
	for _, prop := range *properties {
		// Skip special properties that should be in test properties
		if prop.Name == "regression_type" || prop.Name == "baseline_status" {
			testProperties = append(testProperties, PropertyData{
				Name:  prop.Name,
				Value: prop.Value,
			})
			continue
		}

		// Skip change percent and baseline properties in this pass
		if strings.HasSuffix(prop.Name, "_change_percent") || strings.HasPrefix(prop.Name, "baseline_") {
			continue
		}

		// Check if this property has a baseline counterpart
		baselineName := "baseline_" + prop.Name
		changeName := prop.Name + "_change_percent"

		if baselineValue, hasBaseline := propertyMap[baselineName]; hasBaseline && !processedMetrics[prop.Name] {
			// This is a metric with baseline comparison
			changePercent := ""
			changeClass := "neutral"

			if changeValue, hasChange := propertyMap[changeName]; hasChange {
				changePercent = changeValue
				if strings.HasPrefix(changeValue, "-") {
					changeClass = "positive"
				} else if changeValue != "0" && changeValue != "0.0" {
					changeClass = "negative"
				}
			}

			metrics = append(metrics, MetricData{
				Name:          prop.Name,
				CurrentValue:  prop.Value,
				BaselineValue: baselineValue,
				ChangePercent: changePercent,
				ChangeClass:   changeClass,
			})
			processedMetrics[prop.Name] = true
		} else if !processedMetrics[prop.Name] {
			testProperties = append(testProperties, PropertyData{
				Name:  prop.Name,
				Value: prop.Value,
			})
		}
	}

	return metrics, testProperties
}

// Helper functions
func countRegressions(testsuites *junitparser.Testsuites) int {
	count := 0
	for _, suite := range testsuites.Suites {
		count += countSuiteRegressions(suite)
	}
	return count
}

func countSuiteRegressions(suite junitparser.Testsuite) int {
	count := 0
	for _, testCase := range suite.Testcases {
		if testCase.Properties != nil {
			for _, prop := range *testCase.Properties {
				if prop.Name == "regression_type" &&
					strings.ToLower(prop.Value) != "none" &&
					strings.ToLower(prop.Value) != "performance_improvement" {
					count++
					break
				}
			}
		}
	}
	return count
}

func cleanSuiteName(name string) string {
	// Extract the last part of the package name
	parts := strings.Split(name, "/")
	if len(parts) > 0 {
		lastPart := parts[len(parts)-1]
		// Remove common prefixes
		lastPart = strings.TrimPrefix(lastPart, "tests/")
		lastPart = strings.TrimPrefix(lastPart, "test/")
		// Convert underscores to spaces and title case
		return TitleCaser.String(strings.ReplaceAll(lastPart, "_", " "))
	}
	return name
}

func makeSafeName(name string) string {
	// Create a safe name for HTML attributes
	reg := regexp.MustCompile(`[^a-zA-Z0-9_-]`)
	safe := reg.ReplaceAllString(name, "_")
	return strings.Trim(safe, "_")
}

func formatDuration(timeStr string) string {
	if timeStr == "" {
		return "0s"
	}

	// Try to parse as float (seconds)
	if seconds, err := strconv.ParseFloat(timeStr, 64); err == nil {
		if seconds < 1 {
			return fmt.Sprintf("%.0fms", seconds*1000)
		} else if seconds < 60 {
			return fmt.Sprintf("%.1fs", seconds)
		} else {
			minutes := int(seconds / 60)
			remainingSeconds := seconds - float64(minutes*60)
			return fmt.Sprintf("%dm %.1fs", minutes, remainingSeconds)
		}
	}

	return timeStr
}

func formatRegressionText(regressionType string) string {
	return TitleCaser.String(strings.ReplaceAll(regressionType, "_", " "))
}

func getRegressionTypes(tests *junitparser.Testsuites) []string {
	reg := map[string]bool{}
	for _, suite := range tests.Suites {
		for _, testcase := range suite.Testcases {
			if testcase.Properties == nil {
				continue
			}
			for _, prop := range *testcase.Properties {
				if prop.Name == "regression_type" {
					reg[formatRegressionText(prop.Value)] = true
				}
			}
		}
	}

	result := []string{}
	for k, v := range reg {
		if v {
			result = append(result, k)
		}
	}
	return result
}

func extractEndpoint(testName, className string) string {
	// Try to extract endpoint information from test name or class
	if strings.Contains(testName, "/api/") {
		// Extract API endpoint
		re := regexp.MustCompile(`/api/[^?\s]*`)
		if match := re.FindString(testName); match != "" {
			return match
		}
	}

	if strings.Contains(className, "benchmark") {
		return "Performance Benchmark"
	}

	return ""
}

func getFailureMessage(failure *junitparser.Failure) string {
	if failure == nil {
		return ""
	}
	if failure.Body != "" {
		return failure.Body
	}
	return failure.Message
}

func getErrorMessage(error *junitparser.Error) string {
	if error == nil {
		return ""
	}
	if error.Body != "" {
		return error.Body
	}
	return error.Message
}

func getSkippedMessage(skipped *junitparser.Skipped) string {
	if skipped == nil {
		return ""
	}
	if skipped.Body != "" {
		return skipped.Body
	}
	return skipped.Message
}
