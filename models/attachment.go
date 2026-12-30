package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

type Attachment struct {
	model.Model
	ID        uuid.UUID  `json:"id"`
	TaskID    uuid.UUID  `json:"task_id"`
	Name      string     `json:"name"`
	FilePath  string     `json:"file_path"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
}

func (Attachment) Active(q *model.Builder[Attachment]) *model.Builder[Attachment] {
	return q.WhereNull("deleted_at")
}
