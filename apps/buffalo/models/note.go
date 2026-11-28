package models

import (
	"time"
)

// Note is the Pop model of the table notes. The JSON form has the five fields of the
// benchmark contract, so UserID stays out of it.
type Note struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"-" db:"user_id"`
	Title     string    `json:"title" db:"title"`
	Body      string    `json:"body" db:"body"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Notes is a list of notes.
type Notes []Note
