package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Note struct {
	model.Model
	ID           uuid.UUID       `json:"id"`
	UserID       uuid.UUID       `json:"user_id"`
	Title        string          `json:"title"`
	Content      *string         `json:"content"`
	Color        string          `json:"color" db:",default"`
	Pinned       bool            `json:"pinned"`
	Archived     bool            `json:"archived"`
	DemotedTasks db.JSON[[]Task] `json:"demoted_tasks" db:",default"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	DeletedAt    *time.Time      `json:"deleted_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
	Tags []Tag `json:"tags,omitzero" model:"belongs_to_many,scope=Active"`
}

func (Note) Active(q *model.Builder[Note]) *model.Builder[Note] {
	return q.WhereNull("deleted_at")
}
