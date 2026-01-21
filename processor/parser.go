package processor

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// Parser handles parsing of input JSON files
type Parser struct{}

func NewParser() *Parser {
	return &Parser{}
}

// Parse reads JSON from the reader and returns the parsed Input
func (p *Parser) Parse(r io.Reader) (*SamplesInput, error) {
	var input SamplesInput
	decoder := json.NewDecoder(r)
	if err := decoder.Decode(&input); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}
	return &input, nil
}

// ParseDateTime combines date and time strings into a time.Time
func ParseDateTime(date, timeStr string) (time.Time, error) {
	// Parse date like "13th January 2025"
	date = strings.ReplaceAll(date, "st ", " ")
	date = strings.ReplaceAll(date, "nd ", " ")
	date = strings.ReplaceAll(date, "rd ", " ")
	date = strings.ReplaceAll(date, "th ", " ")

	dateTimeStr := fmt.Sprintf("%s %s", date, timeStr)

	t, err := time.Parse("2 January 2006 15:04", dateTimeStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to parse datetime '%s': %w", dateTimeStr, err)
	}

	return t, nil
}

// ParseCoordinates splits coordinate string into latitude and longitude
func ParseCoordinates(coords string) (latitude, longitude string, err error) {
	parts := strings.Split(coords, ",")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid coordinates format: %s", coords)
	}
	return parts[0], parts[1], nil
}
