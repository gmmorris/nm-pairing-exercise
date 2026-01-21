package processor

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestParseDateTimeParsesOrdinals(t *testing.T) {
	got, err := ParseDateTime("13th January 2025", "14:32")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2025, 1, 13, 14, 32, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestParseDateTimeRejectsInvalid(t *testing.T) {
	_, err := ParseDateTime("13 January", "bad")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestParseCoordinatesSplitsLatLon(t *testing.T) {
	lat, lon, err := ParseCoordinates("57.889304,-5.182286")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lat != "57.889304" || lon != "-5.182286" {
		t.Errorf("unexpected lat/lon: %s %s", lat, lon)
	}
}

func TestParser_Parse_DecodesJSON(t *testing.T) {
	// Minimal valid JSON structure
	raw := `{"torbayUuid":"u","torbayVersion":"v","torbayHash":"h","result":{"customerId":"C","customerName":"N","projects":[{"projectId":"P","runId":"R","projectName":"PN","projectDetails":{"projectStartDate":"d","countries":["UK"]},"assays":[],"features":[],"samples":[{"sampleId":"S","customerSampleId":"CS","kitBarcode":"KB","location":{"coordinates":"1.0,2.0","type":"Point"},"sampleCollectedDate":"1st January 2025","sampleCollectedTime":"00:00","sampleProcessedDate":"2nd January 2025","sampleProcessedTime":"00:00"}]}]}}`
	dec := json.NewDecoder(strings.NewReader(raw))
	var parsed SamplesInput
	if err := dec.Decode(&parsed); err != nil {
		t.Fatalf("unexpected decode error: %v", err)
	}

	// Also exercise Parser.Parse API
	p := NewParser()
	parsed2, err := p.Parse(bytes.NewReader([]byte(raw)))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if parsed2.Result.CustomerID != "C" {
		t.Errorf("expected customerId C, got %s", parsed2.Result.CustomerID)
	}
}
