package parsers

import (
	"strings"
	"testing"
)

func TestMarkdownToHTMLSanitizesXSS(t *testing.T) {
	md := []byte("# Hello\n\n<script>alert(1)</script>\n\n[evil](javascript:alert(1))\n\n<img src=x onerror=alert(1)>")
	out := string(MarkdownToHTML(md))

	if strings.Contains(out, "<script") {
		t.Fatalf("expected <script> to be stripped, got: %s", out)
	}
	if strings.Contains(out, "javascript:") {
		t.Fatalf("expected javascript: URL to be stripped, got: %s", out)
	}
	if strings.Contains(out, "onerror") {
		t.Fatalf("expected onerror handler to be stripped, got: %s", out)
	}
}

func TestMarkdownToHTMLPreservesCodeLanguageAndLinks(t *testing.T) {
	md := []byte("```go\nfmt.Println(\"hi\")\n```\n\n[Go](https://go.dev)")
	out := string(MarkdownToHTML(md))

	if !strings.Contains(out, `class="language-go"`) {
		t.Fatalf("expected language-go class to be preserved, got: %s", out)
	}
	if !strings.Contains(out, `href="https://go.dev"`) {
		t.Fatalf("expected https link to be preserved, got: %s", out)
	}
}
