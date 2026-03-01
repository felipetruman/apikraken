package utils

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestEnsureDir(t *testing.T) {
	tmpDir := t.TempDir()
	testDir := tmpDir + "/test/nested/dir"

	err := EnsureDir(testDir)
	if err != nil {
		t.Errorf("EnsureDir failed: %v", err)
	}

	// Check if directory exists
	if _, err := os.Stat(testDir); os.IsNotExist(err) {
		t.Error("Directory was not created")
	}
}

func TestReadLines(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := tmpDir + "/test.txt"

	// Create test file
	content := "line1\nline2\n# comment\n\nline3\n"
	err := os.WriteFile(testFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	lines, err := ReadLines(testFile)
	if err != nil {
		t.Errorf("ReadLines failed: %v", err)
	}

	// Should have 3 non-empty, non-comment lines
	if len(lines) != 3 {
		t.Errorf("Expected 3 lines, got %d", len(lines))
	}

	expected := []string{"line1", "line2", "line3"}
	for i, line := range lines {
		if line != expected[i] {
			t.Errorf("Expected line %d to be %q, got %q", i, expected[i], line)
		}
	}
}

func TestWriteLines(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := tmpDir + "/output.txt"

	lines := []string{"line1", "line2", "line3"}
	err := WriteLines(testFile, lines)
	if err != nil {
		t.Errorf("WriteLines failed: %v", err)
	}

	// Read back and verify
	content, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	expected := "line1\nline2\nline3\n"
	if string(content) != expected {
		t.Errorf("Expected content %q, got %q", expected, string(content))
	}
}

func TestHTTPClient(t *testing.T) {
	client := HTTPClient(5 * time.Second)
	if client == nil {
		t.Error("HTTPClient returned nil")
	}

	if client.Timeout != 5*time.Second {
		t.Errorf("Expected timeout 5s, got %v", client.Timeout)
	}
}

func TestRunCmd(t *testing.T) {
	// Test simple command
	output, err := RunCmd(context.Background(), "echo", []string{"hello", "world"}, 5*time.Second)
	if err != nil {
		t.Errorf("RunCmd failed: %v", err)
	}

	if !strings.Contains(output, "hello world") {
		t.Errorf("Expected output to contain 'hello world', got %q", output)
	}
}

func TestRunCmdLines(t *testing.T) {
	// Test command that returns multiple lines
	output, err := RunCmdLines(context.Background(), "echo", []string{"line1\nline2\nline3"}, 5*time.Second)
	if err != nil {
		t.Errorf("RunCmdLines failed: %v", err)
	}

	// Should have at least 1 line
	if len(output) < 1 {
		t.Errorf("Expected at least 1 line, got %d", len(output))
	}
}

func TestRunCmdTimeout(t *testing.T) {
	// Test command that times out (sleep for longer than timeout)
	_, err := RunCmd(context.Background(), "sleep", []string{"10"}, 100*time.Millisecond)
	if err == nil {
		t.Error("Expected timeout error, got nil")
	}

	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("Expected timeout error, got %v", err)
	}
}
