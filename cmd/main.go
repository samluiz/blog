package main

import (
	"encoding/gob"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/template/html/v2"
	"github.com/samluiz/blog/api/middlewares/isinternal"
	"github.com/samluiz/blog/api/middlewares/islogged"
	"github.com/samluiz/blog/api/routes"
	"github.com/samluiz/blog/api/types"
	"github.com/samluiz/blog/pkg/config"
	"github.com/samluiz/blog/pkg/user"
)

func isProduction() bool {
	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	env := strings.ToLower(strings.TrimSpace(os.Getenv("ENV")))
	return appEnv == "production" || env == "production"
}

func main() {
	isProd := isProduction()

	// Database (optional for local preview when DATABASE_URL is unset)
	var userService user.Service
	if os.Getenv("DATABASE_URL") == "" {
		log.Println("WARNING: DATABASE_URL is empty; starting without database connection (auth/admin disabled)")
	} else {
		db, err := config.NewConnection()
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		userService = user.NewService(user.NewRepository(db))
	}

	// Session store (hardened cookie flags)
	store := session.New(session.Config{
		Expiration:     24 * time.Hour,
		CookieHTTPOnly: true,
		CookieSameSite: "Lax",
		CookieSecure:   isProd,
	})
	gob.Register(types.SessionUser{})

	// HTML template engine
	engine := html.New("views", ".html")

	// Fiber config
	cfg := fiber.Config{
		Views:        engine,
		ViewsLayout:  "layout",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}

			if code == fiber.StatusNotFound {
				data := routes.BaseTemplateData("404", "The page you are looking for could not be found.", c.Path(), "website", "en", false, nil, "")
				if renderErr := c.Status(fiber.StatusNotFound).Render("pages/not-found", data); renderErr != nil {
					log.Printf("error rendering 404 page: %v", renderErr)
					return c.Status(fiber.StatusNotFound).SendString("404 Not Found")
				}
				return nil
			}

			log.Printf("error: %v", err)
			msg := http.StatusText(code)
			if msg == "" {
				msg = "Internal Server Error"
			}
			data := routes.BaseTemplateData("error", msg, c.Path(), "website", "en", false, nil, msg)
			data["HttpStatus"] = code
			data["Message"] = msg

			if renderErr := c.Status(code).Render("pages/error", data); renderErr != nil {
				log.Printf("error rendering error page: %v", renderErr)
				return c.Status(code).SendString(msg)
			}
			return nil
		},
	}

	app := fiber.New(cfg)

	// Request ID must run before logger
	app.Use(requestid.New())
	app.Use(recover.New())
	app.Use(compress.New())

	// Security headers
	hstsMaxAge := 0
	if isProd {
		hstsMaxAge = 31536000
	}
	app.Use(helmet.New(helmet.Config{
		XFrameOptions:             "DENY",
		ReferrerPolicy:            "strict-origin-when-cross-origin",
		CrossOriginEmbedderPolicy: "unsafe-none",
		CrossOriginOpenerPolicy:   "same-origin",
		CrossOriginResourcePolicy: "cross-origin",
		HSTSMaxAge:                hstsMaxAge,
		ContentSecurityPolicy: strings.Join([]string{
			"default-src 'self'",
			"script-src 'self' 'unsafe-inline' 'unsafe-eval'",
			"style-src 'self' 'unsafe-inline'",
			"img-src 'self' https: data:",
			"font-src 'self' data:",
			"connect-src 'self'",
			"frame-ancestors 'none'",
			"base-uri 'self'",
			"form-action 'self' https://github.com",
		}, "; "),
	}))

	// Logger middleware
	app.Use(logger.New(logger.Config{
		Format: "${pid} ${locals:requestid} ${status} - ${method} ${path}\n",
	}))

	// Static assets with caching
	app.Static("/static", "static", fiber.Static{
		CacheDuration: 24 * time.Hour,
		MaxAge:        86400,
		Compress:      true,
	})

	// Middlewares
	isLoggedMiddleware := islogged.New(islogged.Config{
		Session: store,
	})
	isInternalMiddleware := isinternal.New()

	loginLimiter := limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
	})

	// Groups
	internal := app.Group("/internal")
	internal.Use(isInternalMiddleware)

	protected := app.Group("/dashboard")
	protected.Use(isLoggedMiddleware)

	errorRoutes := app.Group("/error")

	// Router
	router := routes.NewRouter(app, store, userService)

	// SEO / health / utility routes
	app.Get("/robots.txt", router.RobotsTxt)
	app.Get("/sitemap.xml", router.SitemapXML)
	app.Get("/rss.xml", router.RssXML)
	app.Get("/healthz", router.Healthz)
	app.Get("/favicon.ico", router.Favicon)

	// App root routes
	app.Get("/", router.HomePage)

	// Blog routes
	app.Get("/auth/login", router.LoginPage)
	app.Post("/auth/logout", router.Logout)
	app.Get("/auth/github/callback", router.GithubCallback)
	app.Get("/articles/:slug", router.ArticlePage)
	app.Get("/articles", router.ArticlesPage)

	// Error routes
	errorRoutes.Get("/", router.ErrorPage)
	errorRoutes.Get("/404", router.NotFoundPage)

	// Protected routes
	protected.Get("/", router.AdminDashboardPage)

	// Internal auth routes
	internal.Post("/auth/login", loginLimiter, router.Authenticate)
	internal.Post("/auth/logout", router.Logout)

	// Catch-all 404
	app.Use(router.NotFoundPage)

	// Server with graceful shutdown
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("Shutting down server...")
		if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
			log.Printf("error during shutdown: %v", err)
		}
	}()

	if err := app.Listen(":" + port); err != nil {
		log.Printf("server stopped: %v", err)
	}
}
