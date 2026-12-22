package article

import (
	"math"
	"regexp"
	"strings"

	"github.com/samluiz/blog/api/types"
)

var nonAlnumRegex = regexp.MustCompile(`[^A-Za-z0-9\s]+`)

// GetReadTime estimates reading time in minutes (minimum 1 for non-empty content).
func GetReadTime(article types.ArticleResponse) int {
	formattedContent := nonAlnumRegex.ReplaceAllString(article.BodyMarkdown, " ")
	words := len(strings.Fields(formattedContent))
	if words == 0 {
		return 0
	}
	minutes := int(math.Ceil(float64(words) / 200.0))
	if minutes < 1 {
		return 1
	}
	return minutes
}
