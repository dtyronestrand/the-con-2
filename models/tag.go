package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

type Tag struct {
	model.Model
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	Notes []Note `json:"notes,omitzero" model:"belongs_to_many,scope=Active"`
}

func (Tag) Active(q *model.Builder[Tag]) *model.Builder[Tag] {
	return q.WhereNull("deleted_at")
}
