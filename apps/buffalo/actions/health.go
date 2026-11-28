package actions

import (
	"net/http"

	"github.com/gobuffalo/buffalo"
)

// HealthHandler answers the health route. It writes to the response directly, because
// c.Render saves the session and so it would send a Set-Cookie header.
func HealthHandler(c buffalo.Context) error {
	res := c.Response()
	res.Header().Set("Content-Type", "text/plain; charset=utf-8")
	res.WriteHeader(http.StatusOK)
	_, err := res.Write([]byte("ok"))
	return err
}
