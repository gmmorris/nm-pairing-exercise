package processor

import "time"

// SamplesInput represents the JSON structure from the input file
type SamplesInput struct {
	TorbayUUID    string        `json:"torbayUuid"`
	TorbayVersion string        `json:"torbayVersion"`
	TorbayHash    string        `json:"torbayHash"`
	Result        SamplesResult `json:"result"`
}

type SamplesResult struct {
	CustomerID   string    `json:"customerId"`
	CustomerName string    `json:"customerName"`
	Projects     []Project `json:"projects"`
}

type Project struct {
	ProjectID      string         `json:"projectId"`
	RunID          string         `json:"runId"`
	ProjectName    string         `json:"projectName"`
	ProjectDetails ProjectDetails `json:"projectDetails"`
	Assays         []Assay        `json:"assays"`
	Features       []Feature      `json:"features"`
	Samples        []Sample       `json:"samples"`
}

type ProjectDetails struct {
	ProjectStartDate string   `json:"projectStartDate"`
	Countries        []string `json:"countries"`
}

type Assay struct {
	AssayID   string `json:"assayId"`
	AssayName string `json:"assayName"`
}

type Feature struct {
	FeatureKey  string `json:"featureKey"`
	FeatureName string `json:"featureName"`
}

type Sample struct {
	SampleID            string   `json:"sampleId"`
	CustomerSampleID    string   `json:"customerSampleId"`
	KitBarcode          string   `json:"kitBarcode"`
	Location            Location `json:"location"`
	SampleCollectedDate string   `json:"sampleCollectedDate"`
	SampleCollectedTime string   `json:"sampleCollectedTime"`
	SampleProcessedDate string   `json:"sampleProcessedDate"`
	SampleProcessedTime string   `json:"sampleProcessedTime"`
}

type Location struct {
	Coordinates string `json:"coordinates"`
	Type        string `json:"type"`
}

// SampleRecord represents a flattened CSV row
type SampleRecord struct {
	CustomerID              string
	CustomerName            string
	ProjectID               string
	ProjectName             string
	SampleID                string
	CustomerSampleID        string
	Latitude                string
	Longitude               string
	SampleCollectedDateTime time.Time
	SampleProcessedDateTime time.Time
	ProcessingTimeDays      int
}
