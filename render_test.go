package main

import (
	"os"
	"testing"
)

func TestRenderMarkdown_Heading(t *testing.T) {
	input := []byte("# Hello World")
	result, err := RenderMarkdown(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !contains(result, "<h1") {
		t.Errorf("expected h1 heading, got: %s", result)
	}
	if !contains(result, "Hello World") {
		t.Errorf("expected heading text, got: %s", result)
	}
}

func TestRenderMarkdown_CodeBlock(t *testing.T) {
	input := []byte("```go\nfmt.Println(\"hello\")\n```")
	result, err := RenderMarkdown(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !contains(result, "chroma") {
		t.Errorf("expected syntax highlighting (chroma class), got: %s", result)
	}
	if !contains(result, "fmt") {
		t.Errorf("expected code content, got: %s", result)
	}
}

func TestRenderMarkdown_Table(t *testing.T) {
	input := []byte("| Name | Age |\n|------|-----|\n| Bob  | 27  |")
	result, err := RenderMarkdown(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !contains(result, "<table>") {
		t.Errorf("expected table element, got: %s", result)
	}
	if !contains(result, "Bob") {
		t.Errorf("expected table content, got: %s", result)
	}
}

func TestRenderMarkdown_SanitizesScript(t *testing.T) {
	input := []byte("# Title\n<script>alert('xss')</script>")
	result, err := RenderMarkdown(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if contains(result, "<script>") {
		t.Errorf("expected script tag to be sanitized, got: %s", result)
	}
}

func TestRenderMarkdown_Link(t *testing.T) {
	input := []byte("[Wails](https://wails.io)")
	result, err := RenderMarkdown(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !contains(result, "href=\"https://wails.io\"") {
		t.Errorf("expected link href, got: %s", result)
	}
	if !contains(result, "target=\"_blank\"") {
		t.Errorf("expected target=_blank on external links, got: %s", result)
	}
}

func TestRenderMarkdown_Blockquote(t *testing.T) {
	input := []byte("> This is a quote")
	result, err := RenderMarkdown(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !contains(result, "<blockquote>") {
		t.Errorf("expected blockquote element, got: %s", result)
	}
}

func TestRenderMarkdown_SampleFile(t *testing.T) {
	content, err := os.ReadFile("testdata/sample.md")
	if err != nil {
		t.Skipf("sample.md not found: %v", err)
	}
	result, err := RenderMarkdown(content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should contain headings, code, table
	if !contains(result, "<h1") && !contains(result, "<h2") {
		t.Errorf("expected heading elements, got truncated: %s", truncate(result, 200))
	}
	if !contains(result, "chroma") {
		t.Errorf("expected syntax highlighting, got truncated: %s", truncate(result, 200))
	}
	if !contains(result, "<table>") {
		t.Errorf("expected table element, got truncated: %s", truncate(result, 200))
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
