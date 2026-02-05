package output

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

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
