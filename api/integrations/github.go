package integrations

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/samluiz/blog/api/types"
	"github.com/samluiz/blog/common/cache"
)

const (
	GITHUB_BASE_URL     = "https://github.com"
	GITHUB_API_BASE_URL = "https://api.github.com"
	githubBioCacheTTL   = 1 * time.Hour
	githubReposCacheTTL = 30 * time.Minute
)

var (
	githubBioCache   = cache.New[string, string]()
	githubReposCache = cache.New[string, []types.GithubRepo]()
)

// GetGithubAuthURL builds the GitHub OAuth authorization URL with a state parameter.
func GetGithubAuthURL(state string) string {
	clientID := os.Getenv("GITHUB_CLIENT_ID")
	redirectURI := os.Getenv("GITHUB_REDIRECT_URI")

	q := url.Values{}
	q.Set("client_id", clientID)
	if redirectURI != "" {
		q.Set("redirect_uri", redirectURI)
	}
	if state != "" {
		q.Set("state", state)
	}

	return GITHUB_BASE_URL + "/login/oauth/authorize?" + q.Encode()
}

// ExchangeGithubToken exchanges an OAuth authorization code for an access token via POST.
func ExchangeGithubToken(code string) (*types.GithubOAuthResponse, error) {
	clientID := os.Getenv("GITHUB_CLIENT_ID")
	clientSecret := os.Getenv("GITHUB_SECRET_KEY")

	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	if redirectURI := os.Getenv("GITHUB_REDIRECT_URI"); redirectURI != "" {
		form.Set("redirect_uri", redirectURI)
	}

	req, err := http.NewRequest(http.MethodPost, GITHUB_BASE_URL+"/login/oauth/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "samluiz-blog/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error exchanging code for token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error exchanging code for token: status %d", resp.StatusCode)
	}

	var githubResponse types.GithubOAuthResponse
	if err := json.Unmarshal(body, &githubResponse); err != nil {
		return nil, err
	}

	if githubResponse.AccessToken == "" {
		return nil, fmt.Errorf("github oauth response missing access_token")
	}

	return &githubResponse, nil
}

// GetGithubAuthUserInfo fetches the authenticated user's GitHub profile.
func GetGithubAuthUserInfo(accessToken string) (*types.GithubUserResponse, error) {
	req, err := http.NewRequest(http.MethodGet, GITHUB_API_BASE_URL+"/user", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", "samluiz-blog/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error getting user info from github: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error getting user info from github: status %d", resp.StatusCode)
	}

	var githubUserResponse types.GithubUserResponse
	if err := json.Unmarshal(body, &githubUserResponse); err != nil {
		return nil, err
	}

	return &githubUserResponse, nil
}

// GetGithubBio fetches and caches a GitHub user's bio (1h TTL, stale fallback).
func GetGithubBio(user string) (string, error) {
	if cached, ok := githubBioCache.Get(user); ok {
		return cached, nil
	}

	endpoint := fmt.Sprintf("%s/users/%s", GITHUB_API_BASE_URL, url.PathEscape(user))
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "samluiz-blog/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		if stale, ok := githubBioCache.GetStale(user); ok {
			log.Printf("github bio error for %q, serving stale cache: %v", user, err)
			return stale, nil
		}
		return "", fmt.Errorf("error getting github bio: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		if stale, ok := githubBioCache.GetStale(user); ok {
			return stale, nil
		}
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		if stale, ok := githubBioCache.GetStale(user); ok {
			log.Printf("github bio status %d for %q, serving stale cache", resp.StatusCode, user)
			return stale, nil
		}
		return "", fmt.Errorf("error getting github bio: status %d", resp.StatusCode)
	}

	var githubUserResponse types.GithubUserResponse
	if err := json.Unmarshal(body, &githubUserResponse); err != nil {
		return "", err
	}

	githubBioCache.Set(user, githubUserResponse.Bio, githubBioCacheTTL)
	return githubUserResponse.Bio, nil
}

// GetGithubRepos fetches and caches a user's non-fork public GitHub repos sorted by
// stars (descending) then pushed_at (descending).
func GetGithubRepos(username string, limit int) ([]types.GithubRepo, error) {
	if limit <= 0 {
		limit = 6
	}
	cacheKey := fmt.Sprintf("%s:%d", username, limit)
	if cached, ok := githubReposCache.Get(cacheKey); ok {
		return cached, nil
	}

	u, err := url.Parse(fmt.Sprintf("%s/users/%s/repos", GITHUB_API_BASE_URL, url.PathEscape(username)))
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("sort", "pushed")
	q.Set("per_page", "30")
	q.Set("type", "owner")
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "samluiz-blog/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		if stale, ok := githubReposCache.GetStale(cacheKey); ok {
			log.Printf("github repos error for %q, serving stale cache: %v", username, err)
			return stale, nil
		}
		return nil, fmt.Errorf("error getting github repos: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		if stale, ok := githubReposCache.GetStale(cacheKey); ok {
			return stale, nil
		}
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		if stale, ok := githubReposCache.GetStale(cacheKey); ok {
			log.Printf("github repos status %d for %q, serving stale cache", resp.StatusCode, username)
			return stale, nil
		}
		return nil, fmt.Errorf("error getting github repos: status %d", resp.StatusCode)
	}

	var allRepos []types.GithubRepo
	if err := json.Unmarshal(body, &allRepos); err != nil {
		return nil, err
	}

	filtered := make([]types.GithubRepo, 0, len(allRepos))
	for _, repo := range allRepos {
		if repo.Fork {
			continue
		}
		filtered = append(filtered, repo)
	}

	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Stars != filtered[j].Stars {
			return filtered[i].Stars > filtered[j].Stars
		}
		return filtered[i].PushedAt.After(filtered[j].PushedAt)
	})

	if len(filtered) > limit {
		filtered = filtered[:limit]
	}

	githubReposCache.Set(cacheKey, filtered, githubReposCacheTTL)
	return filtered, nil
}
