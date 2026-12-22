package slug

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var (
	specialCharsRegex = regexp.MustCompile(`[^a-zA-Z0-9\s]`)
	multiSpaceRegex   = regexp.MustCompile(`\s+`)
)

func GenerateSlugId() string {
	return uuid.NewString()[:7]
}

func GenerateSlug(title string, slugId string) string {
	slug := removeSpecialChars(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ToLower(slug)
	return slug + "-" + slugId
}

func removeSpecialChars(s string) string {
	s = specialCharsRegex.ReplaceAllString(s, "")
	s = multiSpaceRegex.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
