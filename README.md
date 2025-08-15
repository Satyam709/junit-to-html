# JUnit HTML Report Generator

A generic template-based HTML report generator for JUnit XML test results, maintaining the same styling as the original kl.html report.

## Features

- **Generic Template**: Works with any JUnit XML format without requiring specific test suite modifications
- **Professional Styling**: Maintains the same clean, GitHub-inspired design as the original report
- **Interactive Features**: 
  - Filtering by test suite, status, and search
  - Expandable test details for failures/errors
  - Responsive design for different screen sizes
- **Regression Support**: Optional regression tracking with performance metrics
- **Customizable**: Easy to modify titles, subtitles, and other report elements

## Project Structure

```
├── cmd/
│   └── main.go                 # CLI tool entry point
├── internal/
│   ├── htmlreport/
│   │   ├── junit-report-template.html  # HTML template
│   │   └── template-processor.go       # Template processing logic
│   └── junitparser/
│       └── junitparser.go              # JUnit XML parsing
├── go.mod
├── junit-report-template.html          # Template (root copy)
├── junit-reporter                      # Compiled binary
└── README.md
```

## Usage

### Build the Tool

```bash
cd cmd && go build -o ../junit-reporter main.go
```

### Generate Reports

```bash
# Basic usage
./junit-reporter report.xml

# Custom output file
./junit-reporter report.xml my-report.html

# Custom output file and title
./junit-reporter report.xml my-report.html "API Test Results"
```

### Command Line Options

- `junit-xml-path`: Path to the JUnit XML file (required)
- `output-html-path`: Output HTML file path (optional, default: `test-report.html`)
- `report-title`: Custom report title (optional, default: "JUnit Test Report")

## Template Features

The template extracts and displays the following information from JUnit XML:

### Executive Summary
- Total tests passed/failed
- Overall pass rate percentage
- Total execution duration
- Regression count (if enabled)

### Test Suite Statistics
- Individual suite pass rates
- Suite-level duration and status

### Test Case Details
- Test name and endpoint (if available)
- Status indicators (passed/failed/error/skipped)
- Execution duration
- Regression information and performance metrics
- Expandable failure/error messages
- Test properties

### Interactive Controls
- Filter by test suite
- Filter by test status
- Search test names
- Quick filter badges
- Expandable test details

## Regression Tracking

The template supports regression tracking through test properties:

```xml
<testcase name="test_example">
  <properties>
    <property name="regression_type" value="performance"/>
    <property name="avg_response_time_change_percent" value="15.5"/>
  </properties>
</testcase>
```

Supported regression types:
- `none` - No regression
- `functional` - Functional regression
- `performance` - Performance regression
- `schema` - Schema regression
- `performance_improvement` - Performance improvement
- `new_test` - New test case

## Customization

### Template Options

The `ProcessOptions` struct allows customization:

```go
options := htmlreport.ProcessOptions{
    ReportTitle:     "Custom Report Title",
    ReportSubtitle:  "Generated on...",
    ShowRegressions: true,
    ShowSuiteStats:  true,
    ReportFooter:    "Custom footer message",
    ReportSource:    "Generated from XML file",
}
```

### Styling

The template uses CSS variables and classes that can be easily modified:
- Color scheme based on GitHub's design system
- Responsive breakpoints for mobile/tablet
- Status indicators with semantic colors
- Professional typography with system fonts

## Examples

### Perfect Test Run
```bash
./junit-reporter report_perfect.xml perfect-results.html "Perfect Test Results"
```

### Test Run with Errors
```bash
./junit-reporter report_with_errors.xml error-results.html "Test Results with Issues"
```

## Requirements

- Go 1.19 or higher
- JUnit XML files in standard format
- The `junit-report-template.html` file must be in the same directory as the binary

## Troubleshooting

1. **Template not found**: Ensure `junit-report-template.html` is in the same directory as the binary
2. **XML parsing errors**: Verify the XML file is valid JUnit format
3. **Template execution errors**: Check that all required fields are present in the XML

## Future Enhancements

- Support for multiple XML files in a single report
- Configuration file support
- Custom CSS themes
- Export to other formats (PDF, etc.)
- Integration with CI/CD pipelines
