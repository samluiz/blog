package article

import (
	"strings"
	"testing"

	"github.com/samluiz/blog/api/types"
)

func TestGetReadTime(t *testing.T) {
	if got := GetReadTime(types.ArticleResponse{BodyMarkdown: ""}); got != 0 {
		t.Fatalf("expected 0 for empty content, got %d", got)
	}

	if got := GetReadTime(types.ArticleResponse{BodyMarkdown: "Hello world!"}); got != 1 {
		t.Fatalf("expected 1 for short content, got %d", got)
	}

	longText := strings.Repeat("word ", 401)
	if got := GetReadTime(types.ArticleResponse{BodyMarkdown: longText}); got != 3 {
		t.Fatalf("expected 3 for 401 words, got %d", got)
	}
}
