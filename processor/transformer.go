package processor

import (
	"fmt"
	"math"
	"time"
)

// Transformer converts Input data into flattened SampleRecords
type Transformer struct{}

func NewTransformer() *Transformer {
	return &Transformer{}
}

// Transform converts Input into a slice of SampleRecords
func (t *Transformer) Transform(input *SamplesInput) ([]SampleRecord, error) {
	var records []SampleRecord

	for _, project := range input.Result.Projects {
		for _, sample := range project.Samples {
			record, err := t.transformSample(input.Result, project, sample)
			if err != nil {
				return nil, fmt.Errorf("failed to transform sample %s: %w", sample.SampleID, err)
			}
			records = append(records, record)
		}
	}

	return records, nil
}

func (t *Transformer) transformSample(result SamplesResult, project Project, sample Sample) (SampleRecord, error) {
	// Parse coordinates
	lat, lon, err := ParseCoordinates(sample.Location.Coordinates)
	if err != nil {
		return SampleRecord{}, fmt.Errorf("failed to parse coordinates: %w", err)
	}

	// Parse collected datetime
	collectedTime, err := ParseDateTime(sample.SampleCollectedDate, sample.SampleCollectedTime)
	if err != nil {
		return SampleRecord{}, fmt.Errorf("failed to parse collected datetime: %w", err)
	}

	// Parse processed datetime
	processedTime, err := ParseDateTime(sample.SampleProcessedDate, sample.SampleProcessedTime)
	if err != nil {
		return SampleRecord{}, fmt.Errorf("failed to parse processed datetime: %w", err)
	}

	// Calculate processing time in days
	processingDays := calculateProcessingDays(collectedTime, processedTime)

	return SampleRecord{
		CustomerID:              result.CustomerID,
		CustomerName:            result.CustomerName,
		ProjectID:               project.ProjectID,
		ProjectName:             project.ProjectName,
		SampleID:                sample.SampleID,
		CustomerSampleID:        sample.CustomerSampleID,
		Latitude:                lat,
		Longitude:               lon,
		SampleCollectedDateTime: collectedTime,
		SampleProcessedDateTime: processedTime,
		ProcessingTimeDays:      processingDays,
	}, nil
}

func calculateProcessingDays(collected, processed time.Time) int {
	duration := processed.Sub(collected)
	days := duration.Hours() / 24
	return int(math.Round(days))
}
