package processor

import (
	"testing"
	"time"
)

func sampleInputV1(collectedDate, collectedTime, processedDate, processedTime string) *SamplesInput {
	return &SamplesInput{
		Result: SamplesResult{
			CustomerID:   "C01234",
			CustomerName: "Nature Metrics UK Digital",
			Projects: []Project{
				{
					ProjectID:   "PROJ01234",
					ProjectName: "Example Project Name",
					Samples: []Sample{
						{
							SampleID:            "55191_3",
							CustomerSampleID:    "Rocky JunKyard A",
							Location:            Location{Coordinates: "57.889304,-5.182286"},
							SampleCollectedDate: collectedDate,
							SampleCollectedTime: collectedTime,
							SampleProcessedDate: processedDate,
							SampleProcessedTime: processedTime,
						},
					},
				},
			},
		},
	}
}

func TestTransformReturnsFlattenedRecordForV1Sample(t *testing.T) {
	input := sampleInputV1("13th January 2025", "14:32", "20th January 2025", "14:32")
	transformer := NewTransformer()
	records, err := transformer.Transform(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	expectedCollected := time.Date(2025, 1, 13, 14, 32, 0, 0, time.UTC)
	expectedProcessed := time.Date(2025, 1, 20, 14, 32, 0, 0, time.UTC)
	if !records[0].SampleCollectedDateTime.Equal(expectedCollected) {
		t.Errorf("collected mismatch: want %v got %v", expectedCollected, records[0].SampleCollectedDateTime)
	}
	if !records[0].SampleProcessedDateTime.Equal(expectedProcessed) {
		t.Errorf("processed mismatch: want %v got %v", expectedProcessed, records[0].SampleProcessedDateTime)
	}
	if records[0].ProcessingTimeDays != 7 {
		t.Errorf("expected processing days 7, got %d", records[0].ProcessingTimeDays)
	}
}

func TestTransformErrorsOnInvalidCoordinates(t *testing.T) {
	input := &SamplesInput{
		Result: SamplesResult{
			Projects: []Project{{
				Samples: []Sample{{
					SampleID:            "S",
					CustomerSampleID:    "CS",
					Location:            Location{Coordinates: "invalid"},
					SampleCollectedDate: "1st January 2025",
					SampleCollectedTime: "00:00",
					SampleProcessedDate: "2nd January 2025",
					SampleProcessedTime: "00:00",
				}},
			}},
		},
	}
	transformer := NewTransformer()
	_, err := transformer.Transform(input)
	if err == nil {
		t.Fatal("expected error for invalid coordinates, got nil")
	}
}

func TestTransformErrorsWhenDateTimesMissing(t *testing.T) {
	input := &SamplesInput{
		Result: SamplesResult{
			Projects: []Project{{Samples: []Sample{{
				SampleID:         "S",
				CustomerSampleID: "CS",
				Location:         Location{Coordinates: "1.0,2.0"},
				// no date/time fields
			}}}},
		},
	}
	transformer := NewTransformer()
	_, err := transformer.Transform(input)
	if err == nil {
		t.Fatal("expected error for missing datetime fields, got nil")
	}
}

func TestTransformErrorsWhenProcessedDateMissing(t *testing.T) {
	// Missing processed date/time should error
	input := &SamplesInput{
		Result: SamplesResult{
			Projects: []Project{{Samples: []Sample{{
				SampleID:            "S",
				CustomerSampleID:    "CS",
				Location:            Location{Coordinates: "1.0,2.0"},
				SampleCollectedDate: "1st January 2025",
				SampleCollectedTime: "00:00",
			}}}},
		},
	}
	transformer := NewTransformer()
	_, err := transformer.Transform(input)
	if err == nil {
		t.Fatal("expected error for missing processed datetime, got nil")
	}
}
