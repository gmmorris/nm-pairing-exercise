//go:build integration

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binaryPath string

func TestMain(m *testing.M) {
	// Build the binary once for all E2E tests
	tmpDir, err := os.MkdirTemp("", "nm-pairing-test")
	if err != nil {
		os.Stderr.WriteString("failed to create temp dir: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer os.RemoveAll(tmpDir)

	binaryPath = filepath.Join(tmpDir, "nm-pairing")
	cmd := exec.Command("go", "build", "-o", binaryPath, ".")
	if output, err := cmd.CombinedOutput(); err != nil {
		os.Stderr.WriteString("failed to build binary: " + err.Error() + "\n" + string(output))
		os.Exit(1)
	}

	os.Exit(m.Run())
}

func TestE2ERunsWithV1ExampleFile(t *testing.T) {
	cmd := exec.Command(binaryPath, "testdata/example_input.json")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("expected success, got error: %v\noutput: %s", err, output)
	}

	expected := "customerId,customerName,projectId,projectName,sampleId,customerSampleId,latitude,longitude,sampleCollectedDateTime,sampleProcessedDateTime,processingTimeDays\n" +
		"C01234,Nature Metrics UK Digital,PROJ01234,Example Project Name,55191_3,Rocky JunKyard A,57.889304,-5.182286,2025-01-13T14:32:00Z,2025-01-20T14:32:00Z,7\n" +
		"C01234,Nature Metrics UK Digital,PROJ01234,Example Project Name,55191_2,Rocky JunKyard B,57.789304,-5.182286,2025-01-14T12:32:00Z,2025-01-25T12:32:00Z,11\n"

	if string(output) != expected {
		t.Fatalf("unexpected CSV output.\n--- got ---\n%q\n--- want ---\n%q", string(output), expected)
	}
}

func TestE2EReturnsErrorForNonExistentFile(t *testing.T) {
	cmd := exec.Command(binaryPath, "testdata/does_not_exist.json")
	output, err := cmd.CombinedOutput()

	if err == nil {
		t.Fatal("expected non-zero exit code, got success")
	}
	if !strings.Contains(string(output), "failed to open input file") {
		t.Errorf("expected 'failed to open input file' error, got: %s", output)
	}
}
