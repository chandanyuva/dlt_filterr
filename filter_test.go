package main

import (
	"os"
	"regexp"
	"testing"
)

func TestLoadTemplates(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "events-*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	content := `[
		{"name": "test1", "match": "error|fail"},
		{"name": "test2", "match": "timeout"}
	]`
	if _, err := tmpFile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	templates, err := LoadTemplates(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadTemplates failed: %v", err)
	}

	if len(templates) != 2 {
		t.Fatalf("expected 2 templates, got %d", len(templates))
	}
}

func TestMatchLine(t *testing.T) {
	templates := []*Template{
		{Name: "error", Match: "error|fail", compiled: regexp.MustCompile("error|fail")},
		{Name: "timeout", Match: "timeout", compiled: regexp.MustCompile("timeout")},
	}

	tests := []struct {
		line     string
		expected string
	}{
		{"something error happened", "error"},
		{"connection timeout", "timeout"},
		{"normal line here", ""},
		{"task failed successfully", "error"},
	}

	for _, tt := range tests {
		result := MatchLine(tt.line, templates)
		if tt.expected == "" && result != nil {
			t.Errorf("expected no match for %q, got %s", tt.line, result.Name)
		} else if tt.expected != "" && (result == nil || result.Name != tt.expected) {
			t.Errorf("expected %s for %q, got %v", tt.expected, tt.line, result)
		}
	}
}
