package model

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
)

type OCRWord struct {
	Text       string
	Left       int
	Top        int
	Width      int
	Height     int
	Confidence float64
}

// ParseOCRTSV parses the TSV output from Tesseract OCR and returns a slice of OCRWord structs.
func ParseOCRTSV(data []byte) ([]OCRWord, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))

	var words []OCRWord
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		// The first line contains column names.
		if lineNumber == 1 {
			continue
		}

		if strings.TrimSpace(line) == "" {
			continue
		}

		// Split the line into columns. Tesseract's TSV output has 12 columns.
		columns := strings.SplitN(line, "\t", 12)

		if len(columns) != 12 {
			return nil, fmt.Errorf(
				"OCR line %d: expected 12 columns, got %d",
				lineNumber, len(columns),
			)
		}

		// Level 5 represents an individual word.
		if columns[0] != "5" {
			continue
		}

		text := strings.TrimSpace(columns[11])
		if text == "" {
			continue
		}

		left, err := strconv.Atoi(columns[6])
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid left: %w", lineNumber, err)
		}

		top, err := strconv.Atoi(columns[7])
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid top: %w", lineNumber, err)
		}

		width, err := strconv.Atoi(columns[8])
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid width: %w", lineNumber, err)
		}

		// Parse the height, which is an integer.
		height, err := strconv.Atoi(columns[9])
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid height: %w", lineNumber, err)
		}

		// Parse the confidence score, which is a float between 0 and 100.
		confidence, err := strconv.ParseFloat(columns[10], 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid confidence: %w", lineNumber, err)
		}

		// Validate the extracted values.
		if left < 0 || top < 0 || width <= 0 || height <= 0 {
			return nil, fmt.Errorf("line %d: invalid word rectangle", lineNumber)
		}

		if math.IsNaN(confidence) || confidence < 0 || confidence > 100 {
			return nil, fmt.Errorf("line %d: invalid confidence score", lineNumber)
		}

		word := OCRWord{
			Text:       text,
			Left:       left,
			Top:        top,
			Width:      width,
			Height:     height,
			Confidence: confidence,
		}

		words = append(words, word)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading OCR output: %w", err)
	}

	return words, nil
}

// FindWordsByText searches for words in the OCR output that match the target text (case-insensitive).
// It returns a slice of matching OCRWord structs.
func FindWordsByText(words []OCRWord, target string) []OCRWord {
	var matches []OCRWord

	target = strings.TrimSpace(target)
	if target == "" {
		return matches
	}

	for _, word := range words {
		if strings.EqualFold(strings.TrimSpace(word.Text), target) {
			matches = append(matches, word)
		}
	}

	return matches
}

// FindTableCellWords identifies words that are located in the same table cell as the specified rowMarker and colMarker.
// It returns a slice of OCRWord structs that are in the same row as the rowMarker and in the same column as the colMarker.
func FindTableCellWords(words []OCRWord,rowMarker OCRWord,colMarker OCRWord,) []OCRWord {
	var matches []OCRWord

	for _, word := range words {
		// Does the word overlap the rowMarker number vertically?
		inRow := word.Top < rowMarker.Top+rowMarker.Height &&
			word.Top+word.Height > rowMarker.Top

		// Does the word overlap the colMarker horizontally?
		inColumn := word.Left < colMarker.Left+colMarker.Width &&
			word.Left+word.Width > colMarker.Left

		belowColMarker := word.Top >= colMarker.Top+colMarker.Height

		if inRow && inColumn && belowColMarker {
			matches = append(matches, word)
		}
	}

	return matches
}

// FindTableCellText locates the text associated with a specific rowMatches and colMatches in the OCR output.
// It returns the text as a string if found, or an error if not found or if multiple candidates are found.
func FindTableCellText(words []OCRWord, rowWord string, colWord string) (string, error) {
	// Find the row marker and column marker in the OCR output.
	rowMatches := FindWordsByText(words, rowWord)
	// Find the column marker in the OCR output.
	colMatches := FindWordsByText(words, colWord)

	// Validate that exactly one row marker and one column marker were found.
	if len(rowMatches) != 1 || len(colMatches) != 1 {
		return "", fmt.Errorf("could not identify one row marker and one column marker")
	}

	candidates := FindTableCellWords(words, rowMatches[0], colMatches[0])

	if len(candidates) != 1 {
		return "", fmt.Errorf("expected one text candidate, found %d", len(candidates))
	}

	return candidates[0].Text, nil
}

// RecognizeWords performs OCR on the provided image bytes using Tesseract and returns a slice of OCRWord structs.
func RecognizeWords(image []byte, ctx context.Context) ([]OCRWord, error) {
	cmd := exec.CommandContext(
		ctx,
		"tesseract",
		"stdin",
		"stdout",
		"-l", "eng",
		"tsv",
	)

	// Send the screenshot bytes to Tesseract.
	cmd.Stdin = bytes.NewReader(image)

	// Keep diagnostic messages separate from recognized text.
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics

	// Start Tesseract and wait for its output.
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("OCR failed: %w\n%s", err, diagnostics.String())
	}

	parsedWords, err := ParseOCRTSV(output)
	if err != nil {
		return nil, fmt.Errorf("error parsing OCR output: %w", err)
	}

	return parsedWords, nil

}