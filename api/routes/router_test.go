package routes

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
)

func newTestApp() *fiber.App {
	app := fiber.New(fiber.Config{
		Views: &noopViews{},
	})
	store := session.New()
	r := NewRouter(app, store, nil)

	app.Get("/healthz", r.Healthz)
	app.Get("/robots.txt", r.RobotsTxt)
	app.Get("/sitemap.xml", r.SitemapXML)
	app.Get("/rss.xml", r.RssXML)
	app.Use(r.NotFoundPage)
	return app
}

type noopViews struct{}

func (n *noopViews) Load() error { return nil }
func (n *noopViews) Render(w io.Writer, name string, binding interface{}, layouts ...string) error {
	_, err := io.WriteString(w, name)
	return err
}

func TestHealthz(t *testing.T) {
	app := newTestApp()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("unexpected healthz body: %s", body)
	}
}

func TestRobotsTxt(t *testing.T) {
	app := newTestApp()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/robots.txt", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	s := string(body)
	for _, want := range []string{"Allow: /", "Disallow: /dashboard", "Disallow: /internal", "Disallow: /auth", "Sitemap: https://blog.samluiz.com/sitemap.xml"} {
		if !strings.Contains(s, want) {
			t.Errorf("robots.txt missing %q", want)
		}
	}
}

func TestSitemapXML(t *testing.T) {
	app := newTestApp()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil), 5000)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "xml") {
		t.Errorf("expected xml content-type, got %q", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "<urlset") || !strings.Contains(string(body), "https://blog.samluiz.com/") {
		t.Fatalf("unexpected sitemap body: %s", body)
	}
}

func TestRssXML(t *testing.T) {
	app := newTestApp()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/rss.xml", nil), 5000)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "rss+xml") {
		t.Errorf("expected rss+xml content-type, got %q", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `<rss version="2.0"`) {
		t.Fatalf("unexpected rss body: %s", body)
	}
}

func TestNotFoundReturns404(t *testing.T) {
	app := newTestApp()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}
