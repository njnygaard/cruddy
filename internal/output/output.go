package output

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/njnygaard/cruddy/internal/sensitive"
)

// PrettyJSON attempts to format data as indented JSON.
// Returns the formatted string and true if successful,
// or the original string and false if data is not valid JSON.
func PrettyJSON(data string) (string, bool) {
	var v any
	if err := json.Unmarshal([]byte(data), &v); err != nil {
		return data, false
	}
	pretty, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return data, false
	}
	return string(pretty), true
}

// ExtractionTable writes a box-drawing table of extracted variables to w.
// Sensitive values are masked.
func ExtractionTable(w io.Writer, extracted map[string]string) {
	if len(extracted) == 0 {
		return
	}

	// Sort keys for consistent output
	keys := make([]string, 0, len(extracted))
	for k := range extracted {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Calculate column widths
	varWidth := len("Variable")
	valWidth := len("Value")
	for _, k := range keys {
		if len(k) > varWidth {
			varWidth = len(k)
		}
		v := sensitive.Mask(k, extracted[k])
		if len(v) > valWidth {
			valWidth = len(v)
		}
	}

	// Print table
	printLine := func(left, mid, right, fill string) {
		fmt.Fprintf(w, "%s%s%s%s%s\n", left, repeat(fill, varWidth+2), mid, repeat(fill, valWidth+2), right)
	}

	printRow := func(col1, col2 string) {
		fmt.Fprintf(w, "│ %-*s │ %-*s │\n", varWidth, col1, valWidth, col2)
	}

	printLine("┌", "┬", "┐", "─")
	printRow("Variable", "Value")
	printLine("├", "┼", "┤", "─")
	for _, k := range keys {
		v := sensitive.Mask(k, extracted[k])
		printRow(k, v)
	}
	printLine("└", "┴", "┘", "─")
}

func repeat(s string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += s
	}
	return result
}

// ResponseSummary writes a box-drawing table with status code, duration, and size.
// Status is color-coded: green for 2xx, red for 4xx/5xx, yellow for others.
func ResponseSummary(w io.Writer, statusCode int, duration float64, size int64) {
	status := fmt.Sprintf("%d", statusCode)
	dur := formatDuration(duration)
	sz := formatSize(size)

	// Color the status code
	var coloredStatus string
	switch {
	case statusCode >= 200 && statusCode < 300:
		coloredStatus = fmt.Sprintf("\033[32m%s\033[0m", status)
	case statusCode >= 400:
		coloredStatus = fmt.Sprintf("\033[31m%s\033[0m", status)
	default:
		coloredStatus = fmt.Sprintf("\033[33m%s\033[0m", status)
	}

	// Column widths (based on display width, not byte length)
	statusWidth := max(len(status), len("Status"))
	durWidth := max(len(dur), len("Duration"))
	sizeWidth := max(len(sz), len("Size"))

	printLine := func(left, mid1, mid2, right, fill string) {
		fmt.Fprintf(w, "%s%s%s%s%s%s%s\n", left, repeat(fill, statusWidth+2), mid1, repeat(fill, durWidth+2), mid2, repeat(fill, sizeWidth+2), right)
	}

	printLine("┌", "┬", "┬", "┐", "─")
	fmt.Fprintf(w, "│ %-*s │ %-*s │ %-*s │\n", statusWidth, "Status", durWidth, "Duration", sizeWidth, "Size")
	printLine("├", "┼", "┼", "┤", "─")
	// Colored status has ANSI escapes, so pad based on raw length
	statusPad := statusWidth - len(status)
	fmt.Fprintf(w, "│ %s%*s │ %-*s │ %-*s │\n", coloredStatus, statusPad, "", durWidth, dur, sizeWidth, sz)
	printLine("└", "┴", "┴", "┘", "─")
}

// BodyPreview returns body truncated to maxLines. If the body is valid JSON,
// it is pretty-printed first. If truncated, a dim note is appended.
func BodyPreview(body string, maxLines int) string {
	display := body
	if pretty, ok := PrettyJSON(body); ok {
		display = pretty
	}

	lines := strings.Split(display, "\n")
	if len(lines) <= maxLines {
		return display
	}

	truncated := strings.Join(lines[:maxLines], "\n")
	remaining := len(lines) - maxLines
	truncated += fmt.Sprintf("\n\033[2m(%d more lines — use --raw for full output)\033[0m", remaining)
	return truncated
}

func formatDuration(seconds float64) string {
	ms := seconds * 1000
	if ms < 1000 {
		return fmt.Sprintf("%.0fms", ms)
	}
	return fmt.Sprintf("%.2fs", seconds)
}

func formatSize(bytes int64) string {
	switch {
	case bytes < 1024:
		return fmt.Sprintf("%d B", bytes)
	case bytes < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(bytes)/(1024*1024))
	}
}
