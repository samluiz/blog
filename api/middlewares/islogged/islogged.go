package islogged

import (
	"log"
	"net/url"

	"github.com/gofiber/fiber/v2"
	"github.com/samluiz/blog/api/routes"
	"github.com/samluiz/blog/common/redirect"
)

func New(config Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		session, err := config.Session.Get(c)
		if err != nil {
			log.Printf("error retrieving the session: %v", err)
			return c.Redirect("/")
		}

		isLogged := session.Get(routes.IS_LOGGED)
		if isLogged == nil || isLogged == false {
			target := redirect.SafeRedirect(c.Path(), "/")
			return c.Redirect("/auth/login?redirect=" + url.QueryEscape(target))
		}

		return c.Next()
	}
}
