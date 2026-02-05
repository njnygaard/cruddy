package extractor

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/itchyny/gojq"
)

// Extraction represents a key=.jq.path pair.
type Extraction struct {
	Key   string
	Query string
}

// ParseExtractions parses --extract flag values like "TOKEN=.data.token".
func ParseExtractions(specs []string) ([]Extraction, error) {
	var extractions []Extraction
	for _, spec := range specs {
		parts := strings.SplitN(spec, "=", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return nil, fmt.Errorf("invalid extraction spec %q: expected KEY=.jq.path", spec)
		}
		extractions = append(extractions, Extraction{
			Key:   parts[0],
			Query: parts[1],
		})
	}
	return extractions, nil
}

// Extract runs jq queries against JSON data and returns key-value results.
func Extract(jsonData string, extractions []Extraction) (map[string]string, error) {
	var input any
	if err := json.Unmarshal([]byte(jsonData), &input); err != nil {
		return nil, fmt.Errorf("parsing JSON response: %w", err)
	}

	results := make(map[string]string)
	for _, ext := range extractions {
		query, err := gojq.Parse(ext.Query)
		if err != nil {
			return nil, fmt.Errorf("parsing jq query %q: %w", ext.Query, err)
		}

		iter := query.Run(input)
		v, ok := iter.Next()
		if !ok {
			return nil, fmt.Errorf("extraction %q: no result from query %s", ext.Key, ext.Query)
		}
		if err, ok := v.(error); ok {
			return nil, fmt.Errorf("extraction %q: %w", ext.Key, err)
		}

		if v == nil {
			return nil, fmt.Errorf("extraction %q: query %s returned null", ext.Key, ext.Query)
		}

		results[ext.Key] = toString(v)
	}

	return results, nil
}

func toString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	default:
		data, _ := json.Marshal(val)
		return string(data)
	}
}
