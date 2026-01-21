# Sample Processor - Pairing Exercise

Welcome!
Thank you for joining us for this journey.

This is a working Go application that processes laboratory sample data from JSON to CSV. Our goal is to collaboratively enhance this application to support a new data format while maintaining backward compatibility.

## Getting Started

First, familiarise yourself with the existing codebase:

```bash
# Verify all fast unit + CLI tests pass
go test ./...

# Run the application with example data
go run . ./testdata/example_input.json
```

You should see CSV output with sample data including processing times.

## Project Structure

```
.
├── main.go                      # CLI entry point
├── main_test.go                 # CLI tests (fast)
├── e2e_test.go                  # Integration/E2E (tagged: integration)
├── processor/
│   ├── models.go                # Data structures
│   ├── parser.go                # JSON parsing with date/coordinate handling
│   ├── parser_test.go           # Parser tests
│   ├── transformer.go           # Transforms nested JSON to flat records
│   ├── transformer_test.go      # Transformer tests
│   ├── csv_writer.go            # CSV output writer
│   └── csv_writer_test.go       # CSV writer tests
└── testdata/
    ├── example_input.json       # v1 format example
    └── example_input_v2.json    # v2 format example (for the exam/TDD)
```

## Testing

- Default (fast unit + CLI):
```bash
go test ./...
```

- Integration/E2E (opt-in via build tag):
```bash
go test -tags=integration ./...
```

### Watch Mode (TDD)

Run tests automatically on file changes without adding files to the repo:

Reflex (Go-based, quick to install):
```bash
go install github.com/cespare/reflex@latest
export PATH="$(go env GOPATH)/bin:$PATH"

# Watch all Go files and run default tests
reflex -r '\.go$' -s -- sh -c 'go test ./...'

# Only integration tests
reflex -r '\.go$' -s -- sh -c 'go test -tags=integration ./...'

# Focus a single package or test
reflex -r 'processor/.*\.go$' -s -- sh -c 'go test ./processor -run TestTransform'
```

entr (via Homebrew):
```bash
brew install entr
find . -name '*.go' | entr -c go test ./...
```

watchexec (via Homebrew):
```bash
brew install watchexec
watchexec -r -e go -- go test ./...
```

### Common Commands

Copy-paste friendly commands without requiring a Makefile:
```bash
# Run fast unit + CLI tests
go test ./...

# Run integration/E2E tests (opt-in via build tag)
go test -tags=integration ./...

# Run the app against the v1 example
go run . ./testdata/example_input.json

# Run the app against the v2 example (once implemented in the exam)
go run . ./testdata/example_input_v2.json
```

## Current Behavior (v1 Format)

The application currently processes date/time data as **separate fields**:

```json
{
  "sampleCollectedDate": "13th January 2025",
  "sampleCollectedTime": "14:32",
  "sampleProcessedDate": "20th January 2025",
  "sampleProcessedTime": "14:32"
}
```

The `ParseDateTime` function combines these into a single timestamp.

## Your Task: Support v2 Format (Backward Compatible)

The data provider is migrating to a new format (v2) that combines date and time into **ISO 8601 timestamps**:

```json
{
  "sampleCollectedDateTime": "2025-01-13T14:32:00Z",
  "sampleProcessedDateTime": "2025-01-20T14:32:00Z"
}
```

### Requirements

1. **Support BOTH formats** - The application must handle both v1 (separate fields) and v2 (combined timestamps)
2. **Maintain backward compatibility** - Existing v1 files must continue to work
3. **Prefer v2 when available** - If both formats are present, use v2 timestamps
4. **Same output** - CSV output format remains unchanged
5. **Use TDD** - Write tests before implementation

### Success Criteria

You should be able to process files in either format:

**v1 Format (existing):**
```json
{
  "sampleCollectedDate": "13th January 2025",
  "sampleCollectedTime": "14:32",
  "sampleProcessedDate": "20th January 2025",
  "sampleProcessedTime": "14:32"
}
```

**v2 Format (new):**
```json
{
  "sampleCollectedDateTime": "2025-01-13T14:32:00Z",
  "sampleProcessedDateTime": "2025-01-20T14:32:00Z"
}
```

**Mixed format (should prefer v2):**
```json
{
  "sampleCollectedDate": "13th January 2025",
  "sampleCollectedTime": "14:32",
  "sampleCollectedDateTime": "2025-01-13T14:32:00Z",
  "sampleProcessedDate": "20th January 2025",
  "sampleProcessedTime": "14:32",
  "sampleProcessedDateTime": "2025-01-20T14:32:00Z"
}
```

All should produce the same CSV output:
```
customerId,customerName,projectId,projectName,sampleId,customerSampleId,latitude,longitude,sampleCollectedDateTime,sampleProcessedDateTime,processingTimeDays
C01234,Nature Metrics UK Digital,PROJ01234,Example Project Name,55191_3,Rocky JunKyard A,57.889304,-5.182286,2025-01-13T14:32:00Z,2025-01-20T14:32:00Z,7
```

## Suggested Approach

Here's a possible step-by-step approach (feel free to use your own!):

1. **Add new fields to the Sample struct** (models.go)
   - Add optional `SampleCollectedDateTime` and `SampleProcessedDateTime` fields

2. **Create a parser function for ISO 8601 timestamps**
   - Write tests for parsing valid ISO 8601 strings
   - Implement the parser

3. **Update the transformer to check for v2 fields first**
   - Write tests for v2 format samples
   - Write tests for v1 format samples (ensure no regression)
   - Write tests for mixed format (v2 should take precedence)
   - Implement the logic

4. **Handle edge cases**
   - Test: What if both formats are missing?
   - Test: What if only one timestamp is in v2 format?
   - Implement appropriate error handling

5. **Create test data files**
  - Add a v2 format example file to `testdata/`
  - Verify end-to-end when implemented, e.g. `go run . testdata/example_input_v2.json`

## Tips

- Run tests frequently: `go test ./...`
- Focus on one small step at a time
- Write the test first, see it fail, then implement
- The existing code structure should guide where changes belong
- Don't be afraid to refactor as you go

Good luck!
