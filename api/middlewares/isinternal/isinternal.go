package isinternal

import (
	"log"
	"net/url"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// New returns middleware ensuring requests to internal endpoints are same-origin.
// It validates Sec-Fetch-Site, Origin, and Referer headers when present rather than
// trusting the spoofable Host header.
func New() fiber.Handler {
	return func(c *fiber.Ctx) error {
		host := strings.ToLower(c.Hostname())

		if secFetchSite := strings.ToLower(strings.TrimSpace(c.Get("Sec-Fetch-Site"))); secFetchSite != "" {
			if secFetchSite != "same-origin" && secFetchSite != "none" {
				log.Printf("rejected internal request with Sec-Fetch-Site: %s", secFetchSite)
				return c.Status(fiber.StatusForbidden).SendString("Forbidden")
			}
		}

		if origin := strings.TrimSpace(c.Get("Origin")); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(u.Hostname(), host) {
				log.Printf("rejected internal request from cross-origin Origin: %s", origin)
				return c.Status(fiber.StatusForbidden).SendString("Forbidden")
			}
		}

		if referer := strings.TrimSpace(c.Get("Referer")); referer != "" {
			u, err := url.Parse(referer)
			if err != nil || !strings.EqualFold(u.Hostname(), host) {
				log.Printf("rejected internal request from cross-origin Referer: %s", referer)
				return c.Status(fiber.StatusForbidden).SendString("Forbidden")
			}
		}

		return c.Next()
	}
}
