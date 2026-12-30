package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

type SubTask struct {
	model.Model
	ID        uuid.UUID  `json:"id"`
	TaskID    uuid.UUID  `json:"task_id"`
	Name      string     `json:"name"`
	Done      bool       `json:"done"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	Task *Task `json:"task,omitzero" model:"belongs_to"`
}

func (SubTask) Active(q *model.Builder[SubTask]) *model.Builder[SubTask] {
	return q.WhereNull("deleted_at")
}
