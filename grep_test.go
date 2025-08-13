package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestGrepProcessor_BasicMatching(t *testing.T) {
	input := "line1\nline2\nline3\nline4\nline5"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern: "line2",
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !strings.Contains(output.String(), "line2") {
		t.Errorf("Expected output to contain 'line2', got: %s", output.String())
	}
}

func TestGrepProcessor_IgnoreCase(t *testing.T) {
	input := "Line1\nLINE2\nline3\nLine4\nline5"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern:    "line",
		IgnoreCase: true,
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	expectedLines := []string{"Line1", "LINE2", "line3", "Line4", "line5"}
	for _, expected := range expectedLines {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("Expected output to contain '%s', got: %s", expected, output.String())
		}
	}
}

func TestGrepProcessor_LineNumbers(t *testing.T) {
	input := "line1\nline2\nline3\nline4\nline5"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern:     "line2",
		LineNumbers: true,
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !strings.Contains(output.String(), "2:line2") {
		t.Errorf("Expected output to contain line number, got: %s", output.String())
	}
}

func TestGrepProcessor_CountOnly(t *testing.T) {
	input := "line1\nline2\nline3\nline4\nline5"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern:   "line",
		CountOnly: true,
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if !strings.Contains(output.String(), "5") {
		t.Errorf("Expected output to contain count '5', got: %s", output.String())
	}
}

func TestGrepProcessor_Invert(t *testing.T) {
	input := "line1\nline2\nline3\nline4\nline5"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern: "line2",
		Invert:  true,
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	expectedLines := []string{"line1", "line3", "line4", "line5"}
	for _, expected := range expectedLines {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("Expected output to contain '%s', got: %s", expected, output.String())
		}
	}

	if strings.Contains(output.String(), "line2") {
		t.Errorf("Expected output to NOT contain 'line2', got: %s", output.String())
	}
}

func TestGrepProcessor_Context(t *testing.T) {
	input := "line1\nline2\nline3\nline4\nline5\nline6\nline7"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern:       "line4",
		BeforeContext: 2,
		AfterContext:  1,
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	expectedLines := []string{"line2", "line3", "line4", "line5"}
	for _, expected := range expectedLines {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("Expected output to contain '%s', got: %s", expected, output.String())
		}
	}
}

func TestGrepProcessor_FixedString(t *testing.T) {
	input := "line1\nline2\nline3\nline4\nline5"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern:     "line.",
		FixedString: true,
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if strings.TrimSpace(output.String()) != "" {
		t.Errorf("Expected no output for fixed string 'line.', got: %s", output.String())
	}
}

func TestGrepProcessor_RegexMatching(t *testing.T) {
	input := "line1\nline2\nline3\nline4\nline5"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern: "line[2-4]",
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	expectedLines := []string{"line2", "line3", "line4"}
	for _, expected := range expectedLines {
		if !strings.Contains(output.String(), expected) {
			t.Errorf("Expected output to contain '%s', got: %s", expected, output.String())
		}
	}
}

func TestGrepProcessor_EmptyInput(t *testing.T) {
	input := ""

	processor := NewGrepProcessor(&GrepOptions{
		Pattern: "line",
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if strings.TrimSpace(output.String()) != "" {
		t.Errorf("Expected no output for empty input, got: %s", output.String())
	}
}

func TestGrepProcessor_NoMatches(t *testing.T) {
	input := "line1\nline2\nline3"

	processor := NewGrepProcessor(&GrepOptions{
		Pattern: "nonexistent",
	})

	reader := strings.NewReader(input)

	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := processor.ProcessReader(reader, "test")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if strings.TrimSpace(output.String()) != "" {
		t.Errorf("Expected no output for no matches, got: %s", output.String())
	}
}
