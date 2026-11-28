package actions

import (
	"net/http"
	"strconv"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/envy"
	"github.com/gobuffalo/pop/v6"
	"github.com/pkg/errors"

	"bench/models"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

// The setting NOTES_DATA_PATH chooses the data path of the list route.
//
//	pop (default)  the Pop query builder, the idiomatic path of the headline row
//	raw            hand-written SQL on the database/sql transaction of Pop, with manual row scans
var notesDataPath = envy.Get("NOTES_DATA_PATH", "pop")

// NotesList returns the first notes of the session user in id order. The generated
// resource uses PaginateFromParams, which adds a COUNT query. The list uses Limit, so
// the route runs one SELECT.
func NotesList(c buffalo.Context) error {
	u, ok := c.Value("current_user").(*models.User)
	if !ok {
		return unauthorized(c)
	}
	limit := defaultLimit
	if s := c.Param("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > maxLimit {
			return c.Render(http.StatusBadRequest, r.JSON(map[string]string{"error": "limit must be 1 to 100"}))
		}
		limit = n
	}

	tx := c.Value("tx").(*pop.Connection)
	notes := models.Notes{}
	if notesDataPath == "raw" {
		rows, err := tx.TX.QueryContext(c, "SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = $1 ORDER BY id LIMIT $2", u.ID, limit)
		if err != nil {
			return errors.WithStack(err)
		}
		defer rows.Close()
		for rows.Next() {
			var n models.Note
			if err := rows.Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt, &n.UpdatedAt); err != nil {
				return errors.WithStack(err)
			}
			notes = append(notes, n)
		}
		if err := rows.Err(); err != nil {
			return errors.WithStack(err)
		}
	} else if err := tx.Where("user_id = ?", u.ID).Order("id").Limit(limit).All(&notes); err != nil {
		return errors.WithStack(err)
	}
	return c.Render(http.StatusOK, r.JSON(map[string]any{"items": notes}))
}
