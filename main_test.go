package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestRunReturnsUsageErrorWhenNoArgs(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	os.Args = []string{"nm-pairing"} // no input file provided
	if err := run(); err == nil {
		t.Fatal("expected usage error, got nil")
	}
}

func TestRunOutputsCSVWhenInputProvided(t *testing.T) {
	// Ensure example_input.json exists in testdata
	if _, err := os.Stat("testdata/example_input.json"); err != nil {
		t.Skip("testdata/example_input.json not found; skipping")
	}

	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"nm-pairing", "testdata/example_input.json"}

	// Capture stdout
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe error: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	// Run
	err = run()
	// Close writer end to finish reader
	w.Close()
	if err != nil {
		t.Fatalf("unexpected run error: %v", err)
	}

	// Read captured output
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("copy stdout error: %v", err)
	}
	out := buf.String()

	if !strings.Contains(out, "customerId,customerName,projectId") {
		t.Fatalf("expected CSV header in stdout, got: %q", out)
	}
}
