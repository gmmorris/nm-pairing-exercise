package processor

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCSVWriterOutputsHeaderAndRows(t *testing.T) {
	recs := []SampleRecord{
		{
			CustomerID:              "C01234",
			CustomerName:            "Nature Metrics UK Digital",
			ProjectID:               "PROJ01234",
			ProjectName:             "Example Project Name",
			SampleID:                "55191_3",
			CustomerSampleID:        "Rocky JunKyard A",
			Latitude:                "57.889304",
			Longitude:               "-5.182286",
			SampleCollectedDateTime: time.Date(2025, 1, 13, 14, 32, 0, 0, time.UTC),
			SampleProcessedDateTime: time.Date(2025, 1, 20, 14, 32, 0, 0, time.UTC),
			ProcessingTimeDays:      7,
		},
	}

	var buf bytes.Buffer
	w := NewCSVWriter(&buf)
	if err := w.WriteToCSV(recs); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 lines, got %d", len(lines))
	}

	header := lines[0]
	if !strings.Contains(header, "customerId,customerName,projectId,projectName,sampleId,customerSampleId,latitude,longitude,sampleCollectedDateTime,sampleProcessedDateTime,processingTimeDays") {
		t.Errorf("unexpected header: %s", header)
	}

	row := lines[1]
	if !strings.Contains(row, "C01234,Nature Metrics UK Digital,PROJ01234,Example Project Name,55191_3,Rocky JunKyard A,57.889304,-5.182286,2025-01-13T14:32:00Z,2025-01-20T14:32:00Z,7") {
		t.Errorf("unexpected row: %s", row)
	}
}

type alwaysErrorWriter struct{ err error }

func (w *alwaysErrorWriter) Write(p []byte) (int, error) { return 0, w.err }

type failOnSecondNewline struct{ newlines int }

func (w *failOnSecondNewline) Write(p []byte) (int, error) {
	w.newlines += strings.Count(string(p), "\n")
	if w.newlines >= 2 {
		return 0, errors.New("simulated write failure")
	}
	return len(p), nil
}

func TestCSVWriterReturnsErrorWhenHeaderWriteFails(t *testing.T) {
	w := NewCSVWriter(&alwaysErrorWriter{err: errors.New("header write failed")})
	err := w.WriteToCSV([]SampleRecord{{}})
	if err == nil {
		t.Fatalf("expected header write error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "failed to write header") && !strings.Contains(err.Error(), "csv writer error") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestCSVWriterReturnsErrorWhenRowWriteFails(t *testing.T) {
	// Allow header row (first newline) to succeed, fail when first record completes (second newline)
	w := NewCSVWriter(&failOnSecondNewline{})
	recs := []SampleRecord{{
		SampleCollectedDateTime: time.Unix(0, 0).UTC(),
		SampleProcessedDateTime: time.Unix(0, 0).UTC(),
	}}
	err := w.WriteToCSV(recs)
	if err == nil {
		t.Fatalf("expected record write error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "failed to write record") && !strings.Contains(err.Error(), "csv writer error") {
		t.Fatalf("unexpected error message: %v", err)
	}
}
