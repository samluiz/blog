package types

import "time"

type GithubOAuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

type GithubUserResponse struct {
	Name      string `json:"name"`
	ID        int    `json:"id"`
	Login     string `json:"login"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}

type GithubRepo struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	HTMLURL     string    `json:"html_url"`
	Language    string    `json:"language"`
	Stars       int       `json:"stargazers_count"`
	Topics      []string  `json:"topics"`
	Fork        bool      `json:"fork"`
	PushedAt    time.Time `json:"pushed_at"`
}
