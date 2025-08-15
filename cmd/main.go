package main

import (
"fmt"
"log"
"os"
"path/filepath"
"time"

"reporter/internal/htmlreport"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	xmlPath := os.Args[1]

	// Set default paths
	templatePath := "./internal/htmlreport/junit-report-template.html"
	outputPath := "test-report.html"
	reportTitle := "JUnit Test Report"

	// Parse optional arguments
	if len(os.Args) > 2 {
		outputPath = os.Args[2]
	}
	if len(os.Args) > 3 {
		reportTitle = os.Args[3]
	}

	// Check if template exists
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		log.Fatalf("Template file not found: %s", templatePath)
	}

	// Check if XML file exists
	if _, err := os.Stat(xmlPath); os.IsNotExist(err) {
		log.Fatalf("JUnit XML file not found: %s", xmlPath)
	}

	// Generate report subtitle from file info
	xmlFile := filepath.Base(xmlPath)
	reportSubtitle := fmt.Sprintf("Generated from %s • %s",
		xmlFile,
		time.Now().Format("January 2, 2006 at 3:04 PM MST"))

	// Set up processing options
	options := htmlreport.ProcessOptions{
		ReportTitle:     reportTitle,
		ReportSubtitle:  reportSubtitle,
		ShowRegressions: true,
		ShowSuiteStats:  true,
		ReportFooter:    "",
		ReportSource:    fmt.Sprintf("Generated from JUnit XML: %s", xmlFile),
	}

	// Generate the report
	fmt.Printf("Processing JUnit XML: %s\n", xmlPath)
	fmt.Printf("Using template: %s\n", templatePath)

	if err := htmlreport.ProcessJUnitTemplate(xmlPath, templatePath, outputPath, options); err != nil {
		log.Fatalf("Error generating report: %v", err)
	}

	fmt.Printf("✅ HTML report generated successfully: %s\n", outputPath)
	fmt.Printf("Open the file in your browser to view the report.\n")
}

func printUsage() {
	fmt.Printf(`JUnit HTML Report Generator

Usage: %s <junit-xml-path> [output-html-path] [report-title]

Arguments:
  junit-xml-path     Path to the JUnit XML file to process
  output-html-path   Path for the generated HTML report (default: test-report.html)  
  report-title       Title for the report (default: "JUnit Test Report")

Examples:
  %s report.xml
  %s report.xml my-report.html
  %s report.xml my-report.html "API Validation Tests"

The template file 'junit-report-template.html' must be in the current directory.
`, os.Args[0], os.Args[0], os.Args[0], os.Args[0])
}
