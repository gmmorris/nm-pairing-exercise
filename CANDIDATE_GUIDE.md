# Pairing Exercise - Candidate Guide

Welcome! We're excited to pair with you on this exercise.

This document will help you get set up and understand what to expect. Please read through it before we begin.

## What to Expect

This is a **collaborative pairing session**, not a test where we watch you code alone. We'll be working together, ping-pong style:

- One person writes a test
- The other person makes it pass
- We swap roles and repeat

You'll sometimes be writing tests, sometimes implementing code. We'll trade off throughout the session. Think of it as two engineers working on a feature together.

We're not looking for perfection. We want to see how you think, how you communicate, and how you approach problems collaboratively.

## What We're Looking For

**Thinking about tests**: We're interested in seeing how you use tests to drive your implementation and verify your work. If you feel strongly that TDD isn't the right approach at some point, lets talk about it.

**Thinking about maintainability**: Write code that another engineer could pick up and understand. Clear names, sensible structure, no magic.

**Collaboration**: Ask questions. Share your thinking out loud. Disagree with us if you think we're wrong. This is a conversation, not a performance.

**Problem solving**: How do you break down a problem? How do you handle getting stuck?

We're less interested in whether you memorise Go syntax perfectly. If you need to look something up, that's fine.

## Setup Instructions

### Prerequisites

You'll need:
- The latest stable **Go** release
- A code editor you're comfortable with
- A terminal
- **Tuple** for screen sharing (see below)

### Install Tuple

We use [Tuple](https://tuple.app) for pairing. It's a screen sharing app designed for pair programming, allowing both participants to control the screen.

1. Download and install Tuple from https://tuple.app
2. Create a free account using any email address
3. **Let us know the email you used** before the interview so we can call you
4. Have Tuple open and ready to receive a call at the scheduled interview time

You don't need a paid subscription - we have a team account and will initiate the call. You just need the client installed and running.

### Clone and Verify

1. Clone the repository

2. Run the tests to verify everything works:
```bash
go test ./...
```
You should see all tests passing.

3. Run the application to see what it does:
```bash
go run . ./testdata/example_input.json
```
You should see CSV output with sample data.

### Optional: Set Up a Test Watcher

If you like having tests run automatically when you save, here's a quick option:

```bash
# Install reflex (a Go file watcher)
go install github.com/cespare/reflex@latest
export PATH="$(go env GOPATH)/bin:$PATH"

# Run tests on every file change
reflex -r '\.go$' -s -- sh -c 'go test ./...'
```

This is optional - you can also just run `go test ./...` manually.

### Familiarise Yourself

Take a few minutes to explore the codebase before we begin. Here's the structure:

```
.
├── main.go                      # CLI entry point
├── processor/
│   ├── models.go                # Data structures
│   ├── parser.go                # JSON parsing, date handling
│   ├── transformer.go           # Converts nested data to flat records
│   └── csv_writer.go            # Outputs CSV
└── testdata/
    └── example_input.json       # Sample input file
```

The application reads JSON sample data and outputs CSV. The interesting logic lives in the `processor/` package.

## The Task

Once we start, we'll be working on this feature together.

---

### User Story

**As a** Data Analyst  
**I want** the sample processor to accept timestamps in ISO 8601 format  
**So that** I can process data from our new laboratory systems without manual conversion

#### Background

Our laboratory data providers are migrating to a new format. Currently, sample collection and processing times arrive as separate date and time fields:

```json
{
  "sampleCollectedDate": "13th January 2025",
  "sampleCollectedTime": "14:32",
  "sampleProcessedDate": "20th January 2025",
  "sampleProcessedTime": "14:32"
}
```

The new systems will send combined ISO 8601 timestamps instead:

```json
{
  "sampleCollectedDateTime": "2025-01-13T14:32:00Z",
  "sampleProcessedDateTime": "2025-01-20T14:32:00Z"
}
```

During the migration period, we'll receive data in both formats. Some files may even contain a mix of both within the same record.

#### Acceptance Criteria

- [ ] Files using the old format (separate date/time fields) continue to work
- [ ] Files using the new format (ISO 8601 timestamps) are processed correctly
- [ ] When both formats are present in a record, the ISO 8601 timestamp takes precedence
- [ ] The CSV output format remains unchanged
- [ ] Clear error messages when neither format is present

---

### Technical Notes

- ISO 8601 format looks like: `2025-01-13T14:32:00Z`
- Go's `time` package has built-in support for this format (hint: `time.RFC3339`)
- The existing date parsing lives in `processor/parser.go`
- The transformation logic lives in `processor/transformer.go`

We'll discuss the approach together and work through it step by step.

## Questions?

We'll have time to discuss the requirements and clarify anything that's unclear. There are intentionally some details left open (user stories never specify everything), asking good questions is part of the process.

Some things you might want to ask about:
- Error handling behaviour
- Edge cases
- Priorities if we run short on time

## During the Session

- **Think out loud** - Share your reasoning as you go
- **Ask questions** - If something's unclear, ask
- **Take your time** - It's not a race
- **It's okay to not know things** - We all look things up

We'll guide you if you get stuck, and we'll share the keyboard throughout.

Looking forward to pairing with you!
