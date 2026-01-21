package main

import (
	"fmt"
	"nm-pairing/processor"
	"os"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Check command line arguments
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: %s <input-file.json>", os.Args[0])
	}

	inputFile := os.Args[1]

	// Open input file
	file, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	// Parse JSON
	parser := processor.NewParser()
	input, err := parser.Parse(file)
	if err != nil {
		return fmt.Errorf("failed to parse input: %w", err)
	}

	// Transform to records
	transformer := processor.NewTransformer()
	records, err := transformer.Transform(input)
	if err != nil {
		return fmt.Errorf("failed to transform data: %w", err)
	}

	// Write CSV to stdout
	csvWriter := processor.NewCSVWriter(os.Stdout)
	if err := csvWriter.WriteToCSV(records); err != nil {
		return fmt.Errorf("failed to write CSV: %w", err)
	}

	return nil
}
