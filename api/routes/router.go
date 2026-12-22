package routes

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/samluiz/blog/api/integrations"
	"github.com/samluiz/blog/api/parsers"
	apiTypes "github.com/samluiz/blog/api/types"
	"github.com/samluiz/blog/common/logger"
	"github.com/samluiz/blog/common/providers"
	"github.com/samluiz/blog/common/redirect"
	"github.com/samluiz/blog/pkg/types"
	"github.com/samluiz/blog/pkg/user"
	"golang.org/x/crypto/bcrypt"
)

const (
	IS_LOGGED      = "is_logged"
	DASHBOARD_URL  = "/dashboard"
	OAUTH_STATE    = "github_oauth_state"
	SITE_BASE_URL  = "https://blog.samluiz.com"
	GITHUB_ACCOUNT = "samluiz"
)

var (
	LOGGER = logger.New(os.Stdout, logger.DebugLevel, "[ROUTER]")
	// Precomputed dummy bcrypt hash (cost 12) for timing-attack mitigation when user is not found.
	dummyBcryptHash = []byte("$2a$12$R9h/cIPz0gi.URNNX3kh2OPST9/PgBkqquzi.Ss7KIUgO2t0jWMUW")
	assetVersion    = computeAssetVersion("static/css/tailwind.css")
)

func computeAssetVersion(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return strconv.FormatInt(time.Now().Unix(), 36)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:4])
}

type Router interface {
	HomePage(c *fiber.Ctx) error
	ArticlePage(c *fiber.Ctx) error
	ArticlesPage(c *fiber.Ctx) error
	LoginPage(c *fiber.Ctx) error
	AdminDashboardPage(c *fiber.Ctx) error
	AdminArticlesPartial(c *fiber.Ctx) error
	Authenticate(c *fiber.Ctx) error
	Logout(c *fiber.Ctx) error
	GithubCallback(c *fiber.Ctx) error
	NotFoundPage(c *fiber.Ctx) error
	ErrorPage(c *fiber.Ctx) error
	RobotsTxt(c *fiber.Ctx) error
	SitemapXML(c *fiber.Ctx) error
	RssXML(c *fiber.Ctx) error
	Healthz(c *fiber.Ctx) error
	Favicon(c *fiber.Ctx) error
}

type router struct {
	app         *fiber.App
	store       *session.Store
	userService user.Service
}

func NewRouter(app *fiber.App, store *session.Store, userService user.Service) Router {
	return &router{app, store, userService}
}

func (r *router) sessionState(c *fiber.Ctx) (bool, interface{}) {
	if r.store == nil {
		return false, nil
	}
	sess, err := r.store.Get(c)
	if err != nil {
		LOGGER.Error("error getting session: %v", err)
		return false, nil
	}
	logged, _ := sess.Get(IS_LOGGED).(bool)
	return logged, sess.Get("user")
}

func BaseTemplateData(pageTitle, description, route, ogType, lang string, isLogged bool, usr interface{}, errMsg string) fiber.Map {
	trimmedRoute := strings.TrimPrefix(strings.TrimSpace(route), "/")
	canonical := SITE_BASE_URL + "/"
	if trimmedRoute != "" {
		canonical = SITE_BASE_URL + "/" + trimmedRoute
	}
	if ogType == "" {
		ogType = "website"
	}
	if lang == "" {
		lang = "en"
	}
	return fiber.Map{
		"PageTitle":    pageTitle,
		"Description":  description,
		"Route":        trimmedRoute,
		"CanonicalURL": canonical,
		"OGType":       ogType,
		"Lang":         lang,
		"IsLogged":     isLogged,
		"User":         usr,
		"Year":         time.Now().Year(),
		"AssetVersion": assetVersion,
		"Error":        errMsg,
	}
}

func (r *router) baseData(c *fiber.Ctx, pageTitle, description, route, ogType, lang, errMsg string) fiber.Map {
	isLogged, usr := r.sessionState(c)
	return BaseTemplateData(pageTitle, description, route, ogType, lang, isLogged, usr, errMsg)
}

func (r *router) HomePage(c *fiber.Ctx) error {
	var errMsg string

	articles, articlesErr := integrations.GetArticlesFromDevTo(1, 3)
	if articlesErr != nil {
		LOGGER.Error("%v", articlesErr)
		errMsg = "Unable to load latest articles right now."
	}

	bio, bioErr := integrations.GetGithubBio(GITHUB_ACCOUNT)
	if bioErr != nil {
		LOGGER.Error("%v", bioErr)
		bio = "Software Engineer."
	}

	repos, reposErr := integrations.GetGithubRepos(GITHUB_ACCOUNT, 6)
	if reposErr != nil {
		LOGGER.Error("%v", reposErr)
	}

	data := r.baseData(
		c,
		"home",
		"My personal portfolio, but also a blog about software development, programming, and technology. Articles about web development, backend, frontend, and whatever i wanna share.",
		"",
		"website",
		"en",
		errMsg,
	)
	data["Articles"] = articles
	data["Bio"] = bio
	data["Repos"] = repos

	return c.Render("pages/home", data)
}

func (r *router) ArticlePage(c *fiber.Ctx) error {
	slug := c.Params("slug")
	article, articleErr := integrations.GetArticleBySlugDevTo(slug)

	if articleErr != nil || article == nil {
		if errors.Is(articleErr, integrations.ErrArticleAbsent) || article == nil && articleErr == nil {
			data := r.baseData(c, "404", "Article not found.", "articles/"+slug, "website", "en", "")
			return c.Status(fiber.StatusNotFound).Render("pages/not-found", data)
		}
		LOGGER.Error("error loading article %q: %v", slug, articleErr)
		data := r.baseData(c, "error", "Failed to load article.", "articles/"+slug, "website", "en", "Failed to load article.")
		data["HttpStatus"] = fiber.StatusBadGateway
		data["Message"] = "Failed to load article from upstream."
		return c.Status(fiber.StatusBadGateway).Render("pages/error", data)
	}

	markdownContent := template.HTML(parsers.MarkdownToHTML([]byte(article.BodyMarkdown)))

	lang := article.Lang
	if lang == "" {
		lang = "en"
	}

	data := r.baseData(c, article.Title, article.Description, "articles/"+article.Slug, "article", lang, "")
	data["Article"] = article
	data["Markdown"] = markdownContent

	return c.Render("pages/article", data)
}

func (r *router) ArticlesPage(c *fiber.Ctx) error {
	var errMsg string
	articles, articlesErr := integrations.GetArticlesFromDevTo(1, 20)
	if articlesErr != nil {
		LOGGER.Error("%v", articlesErr)
		errMsg = "Unable to load articles right now."
	}

	data := r.baseData(
		c,
		"articles",
		"Articles about web development, backend, frontend, and whatever i wanna share.",
		"articles",
		"website",
		"en",
		errMsg,
	)
	data["Articles"] = articles

	return c.Render("pages/articles", data)
}

func generateOAuthState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (r *router) LoginPage(c *fiber.Ctx) error {
	safeRedirect := redirect.SafeRedirect(c.Query("redirect"), "/")
	if safeRedirect == "/auth/login" {
		safeRedirect = "/"
	}

	sess, err := r.store.Get(c)
	if err != nil {
		LOGGER.Error("error getting session: %v", err)
		return fiber.ErrInternalServerError
	}

	if isLogged, _ := sess.Get(IS_LOGGED).(bool); isLogged {
		LOGGER.Info("user is already logged in. redirecting to dashboard.")
		return c.Redirect(DASHBOARD_URL)
	}

	state, err := generateOAuthState()
	if err != nil {
		LOGGER.Error("error generating oauth state: %v", err)
		return fiber.ErrInternalServerError
	}
	sess.Set(OAUTH_STATE, state)
	if err := sess.Save(); err != nil {
		LOGGER.Error("error saving oauth state in session: %v", err)
		return fiber.ErrInternalServerError
	}

	githubURL := integrations.GetGithubAuthURL(state)

	data := r.baseData(c, "login", "Sign in to manage articles.", "auth/login", "website", "en", "")
	data["GithubURL"] = githubURL
	data["Redirect"] = safeRedirect

	return c.Render("pages/login", data)
}

func (r *router) AdminDashboardPage(c *fiber.Ctx) error {
	isLogged, usr := r.sessionState(c)
	if !isLogged {
		return c.Redirect("/auth/login?redirect=" + DASHBOARD_URL)
	}

	sessionUser, ok := usr.(apiTypes.SessionUser)
	if !ok || !sessionUser.IsAdmin {
		data := BaseTemplateData("error", "Forbidden", "dashboard", "website", "en", isLogged, usr, "Access denied.")
		data["HttpStatus"] = fiber.StatusForbidden
		data["Message"] = "You do not have permission to access this page."
		return c.Status(fiber.StatusForbidden).Render("pages/error", data)
	}

	data := BaseTemplateData("dashboard", "Admin dashboard.", "dashboard", "website", "en", isLogged, sessionUser, "")
	return c.Render("pages/dashboard", data)
}

func (r *router) AdminArticlesPartial(c *fiber.Ctx) error {
	return c.SendFile("views/partials/articles.html")
}

func (r *router) Authenticate(c *fiber.Ctx) error {
	const wrongCredentials = "Wrong credentials. Please try again."
	const unknownError = "Something went wrong. Please try again."

	if r.userService == nil {
		LOGGER.Warning("authentication attempted while database is unavailable")
		return c.Status(fiber.StatusServiceUnavailable).SendString("Authentication unavailable.")
	}

	username := c.FormValue("username")
	password := c.FormValue("password")

	usr, err := r.userService.FindUserByUsername(username)
	if err != nil {
		if errors.Is(err, types.ErrUserNotFound) {
			// Constant-time mitigation against username enumeration timing attacks.
			_ = bcrypt.CompareHashAndPassword(dummyBcryptHash, []byte(password))
			return c.Status(fiber.StatusUnauthorized).SendString(wrongCredentials)
		}
		LOGGER.Error("%v", err)
		return c.Status(fiber.StatusInternalServerError).SendString(unknownError)
	}

	if bcrypt.CompareHashAndPassword([]byte(usr.Password), []byte(password)) != nil {
		return c.Status(fiber.StatusUnauthorized).SendString(wrongCredentials)
	}

	sess, err := r.store.Get(c)
	if err != nil {
		LOGGER.Error("error getting session: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString(unknownError)
	}

	if err := sess.Regenerate(); err != nil {
		LOGGER.Error("error regenerating session: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString(unknownError)
	}

	sessionUser := apiTypes.SessionUser{
		ID:       usr.ID,
		Username: username,
		IsAdmin:  usr.IsAdmin,
		Avatar:   usr.Avatar,
	}
	sess.Set("user", sessionUser)
	sess.Set(IS_LOGGED, true)

	if err := sess.Save(); err != nil {
		LOGGER.Error("error saving session: %v", err)
		return c.Status(fiber.StatusInternalServerError).SendString(unknownError)
	}

	safeTarget := redirect.SafeRedirect(c.Get("X-Redirect"), DASHBOARD_URL)
	c.Set("HX-Redirect", safeTarget)

	return c.SendStatus(fiber.StatusOK)
}

func (r *router) Logout(c *fiber.Ctx) error {
	sess, err := r.store.Get(c)
	if err != nil {
		LOGGER.Error("error retrieving session: %v", err)
		return c.Redirect("/")
	}

	_ = sess.Destroy()
	return c.Redirect("/")
}

func (r *router) GithubCallback(c *fiber.Ctx) error {
	if r.userService == nil {
		LOGGER.Warning("github callback attempted while database is unavailable")
		return c.Redirect("/auth/login")
	}

	code := c.Query("code")
	state := c.Query("state")
	if code == "" || state == "" {
		return c.Redirect("/auth/login")
	}

	sess, err := r.store.Get(c)
	if err != nil {
		LOGGER.Error("error getting session: %v", err)
		return fiber.ErrInternalServerError
	}

	expectedState, _ := sess.Get(OAUTH_STATE).(string)
	sess.Delete(OAUTH_STATE)
	_ = sess.Save()

	if expectedState == "" || subtle.ConstantTimeCompare([]byte(state), []byte(expectedState)) != 1 {
		LOGGER.Warning("invalid oauth state parameter")
		return c.Redirect("/auth/login")
	}

	githubResponse, err := integrations.ExchangeGithubToken(code)
	if err != nil {
		LOGGER.Error("%v", err)
		return c.Redirect("/auth/login")
	}

	userInfo, err := integrations.GetGithubAuthUserInfo(githubResponse.AccessToken)
	if err != nil {
		LOGGER.Error("%v", err)
		return c.Redirect("/auth/login")
	}

	usr, err := r.userService.FindExternalUserByProviderId(userInfo.ID, providers.GITHUB)
	if err != nil {
		if errors.Is(err, types.ErrUserNotFound) {
			LOGGER.Info("user not found. creating user...")
			newUser := &types.CreateExternalUserInput{
				ProviderId: userInfo.ID,
				Name:       userInfo.Name,
				Username:   userInfo.Login,
				Provider:   providers.GITHUB,
				Avatar:     userInfo.AvatarURL,
			}
			usr, err = r.userService.SaveUser(newUser)
			if err != nil {
				LOGGER.Error("%v", err)
				return c.Redirect("/auth/login")
			}
		} else {
			LOGGER.Error("%v", err)
			return c.Redirect("/auth/login")
		}
	}

	if err := sess.Regenerate(); err != nil {
		LOGGER.Error("error regenerating session: %v", err)
		return fiber.ErrInternalServerError
	}

	sessionUser := apiTypes.SessionUser{
		ID:       usr.ID,
		Username: usr.Username,
		IsAdmin:  false,
		Provider: usr.Provider,
		Avatar:   usr.Avatar,
	}
	sess.Set("user", sessionUser)
	sess.Set(IS_LOGGED, true)

	if err := sess.Save(); err != nil {
		LOGGER.Error("error saving session: %v", err)
		return c.Redirect("/auth/login")
	}

	return c.Redirect("/")
}

func (r *router) NotFoundPage(c *fiber.Ctx) error {
	data := r.baseData(c, "404", "The page you are looking for could not be found.", c.Path(), "website", "en", "")
	return c.Status(fiber.StatusNotFound).Render("pages/not-found", data)
}

func (r *router) ErrorPage(c *fiber.Ctx) error {
	statusStr := c.Query("status")
	statusCode, err := strconv.Atoi(statusStr)
	if err != nil || statusCode < 400 || statusCode > 599 {
		statusCode = fiber.StatusInternalServerError
	}

	msg := http.StatusText(statusCode)
	if msg == "" {
		msg = "Something went wrong."
	}

	data := r.baseData(c, "error", msg, c.Path(), "website", "en", msg)
	data["HttpStatus"] = statusCode
	data["Message"] = msg

	return c.Status(statusCode).Render("pages/error", data)
}

func (r *router) RobotsTxt(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/plain; charset=utf-8")
	return c.SendString(
		"User-agent: *\n" +
			"Allow: /\n" +
			"Disallow: /dashboard\n" +
			"Disallow: /internal\n" +
			"Disallow: /auth\n\n" +
			"Sitemap: " + SITE_BASE_URL + "/sitemap.xml\n",
	)
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

func (r *router) SitemapXML(c *fiber.Ctx) error {
	urls := []sitemapURL{
		{Loc: SITE_BASE_URL + "/"},
		{Loc: SITE_BASE_URL + "/articles"},
	}

	articles, err := integrations.GetArticlesFromDevTo(1, 50)
	if err != nil {
		LOGGER.Warning("sitemap failed to fetch articles: %v", err)
	}
	for _, a := range articles {
		if a.Slug == "" {
			continue
		}
		lastMod := ""
		if a.PublishedAtRaw != "" {
			if t, err := time.Parse(time.RFC3339, a.PublishedAtRaw); err == nil {
				lastMod = t.Format("2006-01-02")
			}
		}
		urls = append(urls, sitemapURL{
			Loc:     SITE_BASE_URL + "/articles/" + a.Slug,
			LastMod: lastMod,
		})
	}

	doc := sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	}

	out, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}

	c.Set("Content-Type", "application/xml; charset=utf-8")
	return c.SendString(xml.Header + string(out))
}

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language,omitempty"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate,omitempty"`
	GUID        string `xml:"guid"`
}

func (r *router) RssXML(c *fiber.Ctx) error {
	articles, err := integrations.GetArticlesFromDevTo(1, 20)
	if err != nil {
		LOGGER.Warning("rss failed to fetch articles: %v", err)
	}

	items := make([]rssItem, 0, len(articles))
	for _, a := range articles {
		if a.Slug == "" {
			continue
		}
		link := SITE_BASE_URL + "/articles/" + a.Slug
		pubDate := ""
		if a.PublishedAtRaw != "" {
			if t, err := time.Parse(time.RFC3339, a.PublishedAtRaw); err == nil {
				pubDate = t.Format(time.RFC1123Z)
			}
		}
		items = append(items, rssItem{
			Title:       a.Title,
			Link:        link,
			Description: a.Description,
			PubDate:     pubDate,
			GUID:        link,
		})
	}

	feed := rssFeed{
		Version: "2.0",
		Channel: rssChannel{
			Title:       "samluiz — blog",
			Link:        SITE_BASE_URL + "/",
			Description: "Articles about software development, backend, frontend, and technology.",
			Language:    "en",
			Items:       items,
		},
	}

	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return err
	}

	c.Set("Content-Type", "application/rss+xml; charset=utf-8")
	return c.SendString(xml.Header + string(out))
}

func (r *router) Healthz(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}

func (r *router) Favicon(c *fiber.Ctx) error {
	return c.Redirect("/static/assets/img/logo_black.svg", fiber.StatusMovedPermanently)
}
