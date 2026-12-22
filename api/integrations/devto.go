package integrations

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/samluiz/blog/api/types"
	"github.com/samluiz/blog/common/cache"
	"github.com/samluiz/blog/common/date"
)

const (
	DEV_TO_API_BASE_URL = "https://dev.to/api"
	DEV_TO_USERNAME     = "samluiz"
	devToCacheTTL       = 10 * time.Minute
)

var (
	httpClient       = &http.Client{Timeout: 10 * time.Second}
	articleCache     = cache.New[string, *types.ArticleResponse]()
	articlesCache    = cache.New[string, []types.ArticleResponse]()
	ErrArticleAbsent = errors.New("article not found")
)

func GetArticleBySlugDevTo(slug string) (*types.ArticleResponse, error) {
	if cached, ok := articleCache.Get(slug); ok {
		return cached, nil
	}

	endpoint := fmt.Sprintf("%s/articles/%s/%s", DEV_TO_API_BASE_URL, url.PathEscape(DEV_TO_USERNAME), url.PathEscape(slug))
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "samluiz-blog/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		if stale, ok := articleCache.GetStale(slug); ok {
			log.Printf("dev.to error for %q, serving stale cache: %v", slug, err)
			return stale, nil
		}
		return nil, fmt.Errorf("error getting article from dev.to: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		if stale, ok := articleCache.GetStale(slug); ok {
			return stale, nil
		}
		return nil, err
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrArticleAbsent
	}
	if resp.StatusCode != http.StatusOK {
		if stale, ok := articleCache.GetStale(slug); ok {
			log.Printf("dev.to status %d for %q, serving stale cache", resp.StatusCode, slug)
			return stale, nil
		}
		return nil, fmt.Errorf("error getting article from dev.to: status %d", resp.StatusCode)
	}

	var raw types.GetArticleByPathResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	article := &types.ArticleResponse{
		ID:                 raw.ID,
		Title:              raw.Title,
		Description:        raw.Description,
		Slug:               raw.Slug,
		TagList:            raw.TagList,
		PublishedAtRaw:     raw.PublishedAt,
		PublishedAt:        date.FormatDate(raw.PublishedAt),
		ReadingTimeMinutes: raw.ReadingTimeMinutes,
		BodyMarkdown:       raw.BodyMarkdown,
		Lang:               DetectLanguage(raw.Title, raw.Description),
	}

	articleCache.Set(slug, article, devToCacheTTL)
	return article, nil
}

func GetArticlesFromDevTo(page, perPage int) ([]types.ArticleResponse, error) {
	cacheKey := fmt.Sprintf("page=%d&per_page=%d", page, perPage)
	if cached, ok := articlesCache.Get(cacheKey); ok {
		return cached, nil
	}

	u, err := url.Parse(DEV_TO_API_BASE_URL + "/articles/me/published")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("page", strconv.Itoa(page))
	q.Set("per_page", strconv.Itoa(perPage))
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "samluiz-blog/1.0")
	if apiKey := os.Getenv("DEV_TO_API_KEY"); apiKey != "" {
		req.Header.Set("api-key", apiKey)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		if stale, ok := articlesCache.GetStale(cacheKey); ok {
			log.Printf("dev.to error listing articles, serving stale cache: %v", err)
			return stale, nil
		}
		return nil, fmt.Errorf("error getting articles from dev.to: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		if stale, ok := articlesCache.GetStale(cacheKey); ok {
			return stale, nil
		}
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		if stale, ok := articlesCache.GetStale(cacheKey); ok {
			log.Printf("dev.to status %d listing articles, serving stale cache", resp.StatusCode)
			return stale, nil
		}
		return nil, fmt.Errorf("error getting articles from dev.to: status %d", resp.StatusCode)
	}

	var rawArticles []types.GetArticlesResponse
	if err := json.Unmarshal(body, &rawArticles); err != nil {
		return nil, err
	}

	articles := make([]types.ArticleResponse, 0, len(rawArticles))
	for _, a := range rawArticles {
		articles = append(articles, types.ArticleResponse{
			ID:                 a.ID,
			Title:              a.Title,
			Description:        a.Description,
			Slug:               a.Slug,
			TagList:            a.TagList,
			PublishedAtRaw:     a.PublishedAt,
			PublishedAt:        date.FormatDate(a.PublishedAt),
			ReadingTimeMinutes: a.ReadingTimeMinutes,
			BodyMarkdown:       a.BodyMarkdown,
			Lang:               DetectLanguage(a.Title, a.Description),
		})
	}

	articlesCache.Set(cacheKey, articles, devToCacheTTL)
	return articles, nil
}
