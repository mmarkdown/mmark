package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestHTMLHead runs mmark itself, so that the renderer options set in main are tested.
func TestHTMLHead(t *testing.T) {
	dir := t.TempDir()
	head := filepath.Join(dir, "head.html")
	if err := os.WriteFile(head, []byte("  <meta name=\"robots\" content=\"noindex\">\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc := filepath.Join(dir, "index.md")
	if err := os.WriteFile(doc, []byte("# Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("go", "run", ".", "-html", "-head", head, doc)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("mmark failed: %v\n%s", err, stderr.String())
	}

	expected := `  <meta name="GENERATOR" content="github.com/mmarkdown/mmark Mmark Markdown Processor - mmark.miek.nl">
  <meta charset="utf-8">
  <meta name="robots" content="noindex">
</head>
`
	if !strings.Contains(string(out), expected) {
		t.Errorf("\nExpected to contain[%s]\nActual  [%s]", expected, out)
	}
}
