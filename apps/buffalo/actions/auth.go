package actions

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/pop/v6"
	"github.com/pkg/errors"

	"bench/models"
)

// AuthCreate attempts to log the user in with an existing account. The buffalo-auth
// version renders an HTML form and redirects. This version takes JSON and answers JSON.
func AuthCreate(c buffalo.Context) error {
	var cr credentials
	if err := c.Bind(&cr); err != nil {
		return c.Render(http.StatusBadRequest, r.JSON(map[string]string{"error": "invalid JSON body"}))
	}

	tx := c.Value("tx").(*pop.Connection)
	u := &models.User{}

	// find a user with the email
	err := tx.Where("email = ?", strings.ToLower(strings.TrimSpace(cr.Email))).First(u)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// no user with this email. Spend the time of one hash check.
			models.DummyCheck(cr.Password)
			return unauthorized(c)
		}
		return errors.WithStack(err)
	}

	// confirm that the given password matches the hashed password from the db
	if !models.CheckPassword(u.PasswordHash, cr.Password) {
		return unauthorized(c)
	}
	c.Session().Set("current_user_id", u.ID)

	return c.Render(http.StatusOK, r.JSON(map[string]any{"user": u}))
}

// AuthDestroy clears the session and logs a user out
func AuthDestroy(c buffalo.Context) error {
	c.Session().Clear()
	return c.Render(http.StatusOK, r.JSON(map[string]bool{"ok": true}))
}
