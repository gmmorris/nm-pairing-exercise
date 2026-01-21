package processor

import (
	"encoding/csv"
	"fmt"
	"io"
)

// CSVWriter handles writing SampleRecords to CSV format
type CSVWriter struct {
	writer *csv.Writer
}

func NewCSVWriter(w io.Writer) *CSVWriter {
	return &CSVWriter{
		writer: csv.NewWriter(w),
	}
}

func (w *CSVWriter) WriteToCSV(records []SampleRecord) error {
	// Write header
	header := []string{
		"customerId",
		"customerName",
		"projectId",
		"projectName",
		"sampleId",
		"customerSampleId",
		"latitude",
		"longitude",
		"sampleCollectedDateTime",
		"sampleProcessedDateTime",
		"processingTimeDays",
	}

	if err := w.writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Write records
	for _, record := range records {
		row := []string{
			record.CustomerID,
			record.CustomerName,
			record.ProjectID,
			record.ProjectName,
			record.SampleID,
			record.CustomerSampleID,
			record.Latitude,
			record.Longitude,
			record.SampleCollectedDateTime.Format("2006-01-02T15:04:05Z"),
			record.SampleProcessedDateTime.Format("2006-01-02T15:04:05Z"),
			fmt.Sprintf("%d", record.ProcessingTimeDays),
		}

		if err := w.writer.Write(row); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	w.writer.Flush()

	if err := w.writer.Error(); err != nil {
		return fmt.Errorf("csv writer error: %w", err)
	}

	return nil
}
