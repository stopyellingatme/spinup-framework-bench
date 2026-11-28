package actions

import (
	"net/http"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/pop/v6"
	"github.com/pkg/errors"

	"bench/models"
)

// credentials is the JSON body of the sign-up and the sign-in.
type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func unauthorized(c buffalo.Context) error {
	return c.Render(http.StatusUnauthorized, r.JSON(map[string]string{"error": "unauthorized"}))
}

// UsersCreate registers a new user with the application. The buffalo-auth version renders
// an HTML form and redirects. This version takes JSON and answers JSON.
func UsersCreate(c buffalo.Context) error {
	var cr credentials
	if err := c.Bind(&cr); err != nil {
		return c.Render(http.StatusBadRequest, r.JSON(map[string]string{"error": "invalid JSON body"}))
	}
	u := &models.User{Email: cr.Email, Password: cr.Password}

	tx := c.Value("tx").(*pop.Connection)
	verrs, err := u.Create(tx)
	if err != nil {
		return errors.WithStack(err)
	}
	if verrs.HasAny() {
		return c.Render(http.StatusUnprocessableEntity, r.JSON(verrs))
	}

	c.Session().Set("current_user_id", u.ID)
	return c.Render(http.StatusCreated, r.JSON(map[string]any{"user": u}))
}

// SetCurrentUser attempts to find a user based on the current_user_id
// in the session. If one is found it is set on the context.
func SetCurrentUser(next buffalo.Handler) buffalo.Handler {
	return func(c buffalo.Context) error {
		if uid := c.Session().Get("current_user_id"); uid != nil {
			u := &models.User{}
			tx := c.Value("tx").(*pop.Connection)
			err := tx.Find(u, uid)
			if err != nil {
				c.Logger().Warnf("user attempted to access with current_user_id '%v' that is not found: %v", uid, err)
				c.Session().Delete("current_user_id")
				return unauthorized(c)
			}
			c.Set("current_user", u)
		}
		return next(c)
	}
}

// Authorize require a user be logged in before accessing a route
func Authorize(next buffalo.Handler) buffalo.Handler {
	return func(c buffalo.Context) error {
		if uid := c.Session().Get("current_user_id"); uid == nil {
			return unauthorized(c)
		}
		return next(c)
	}
}
