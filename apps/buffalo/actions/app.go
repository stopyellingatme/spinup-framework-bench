package actions

import (
	"sync"

	"bench/models"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/buffalo-pop/v3/pop/popmw"
	"github.com/gobuffalo/envy"
	"github.com/gobuffalo/middleware/contenttype"
	"github.com/gobuffalo/middleware/forcessl"
	"github.com/rs/cors"
	"github.com/unrolled/secure"
)

// ENV is used to help switch settings based on where the
// application is being run. Default is "development".
var ENV = envy.Get("GO_ENV", "development")

var (
	app     *buffalo.App
	appOnce sync.Once
)

// App is where all routes and middleware for buffalo
// should be defined. This is the nerve center of your
// application.
//
// The scaffold of `buffalo new bench --api --db-type postgres` set the session store to
// sessions.Null{} and added the param logger. This app uses the default session store
// (the signed gorilla cookie store) and leaves out the param logger (see CONFIG.md).
func App() *buffalo.App {
	appOnce.Do(func() {
		app = buffalo.New(buffalo.Options{
			Env: ENV,
			PreWares: []buffalo.PreWare{
				cors.Default().Handler,
			},
			SessionName: "_bench_session",
		})

		// Not in the scaffold of buffalo new: the health route, with no session, no
		// transaction, and no database call (workload W1).
		app.GET("/healthz", HealthHandler)

		// Redirect to SSL. The benchmark uses plain HTTP, so the redirect is off.
		app.Use(forceSSL())

		// Set the request content type to JSON
		app.Use(contenttype.Set("application/json"))

		// Wraps each request in a transaction.
		//   c.Value("tx").(*pop.Connection)
		tx := popmw.Transaction(models.DB)
		app.Use(tx)

		// The block of the buffalo-auth plugin.
		app.Use(SetCurrentUser)
		app.Use(Authorize)

		app.Middleware.Skip(tx, HealthHandler)
		app.Middleware.Skip(SetCurrentUser, HealthHandler)
		app.Middleware.Skip(Authorize, HealthHandler)

		// Routes for auth.
		auth := app.Group("/api/auth")
		auth.POST("/register", UsersCreate)
		auth.POST("/login", AuthCreate)
		auth.DELETE("/logout", AuthDestroy)
		auth.Middleware.Skip(Authorize, UsersCreate, AuthCreate)

		// Routes for the resource notes.
		app.GET("/api/notes", NotesList)
	})

	return app
}

// forceSSL will return a middleware that will redirect an incoming request
// if it is not HTTPS. "http://example.com" => "https://example.com".
// The scaffold sets SSLRedirect to true in production. The benchmark has no TLS (ADR 0042,
// section 10, item 3), so SSLRedirect is false. The middleware stays in the stack.
func forceSSL() buffalo.MiddlewareFunc {
	return forcessl.Middleware(secure.Options{
		SSLRedirect:     false,
		SSLProxyHeaders: map[string]string{"X-Forwarded-Proto": "https"},
	})
}
