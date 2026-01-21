# Sample Processor - Pairing Exercise

Welcome!
Thank you for joining us for this journey.

This is a working Go application that processes laboratory sample data from JSON to CSV. Our goal is to collaboratively enhance this application to support a new data format while maintaining backward compatibility.

## Before You Start

Read the [CANDIDATE_GUIDE.md](CANDIDATE_GUIDE.md) for important information about the exercise and how to prepare before the call.

## Getting Started

First, familiarise yourself with the existing codebase:

```bash
# Verify all fast unit + CLI tests pass
go test ./...

# Run the application with example data
go run . ./testdata/example_input.json
```

You should see CSV output with sample data including processing times.

### Common Commands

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
