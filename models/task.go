package models

import (
	"time"
	"uuid"

	"go.laravel.com/model"
)

type Task struct {
	model.Model
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Name      string     `json:"name"`
	Notes     *string    `json:"notes"`
	Done      bool       `json:"done"`
	DueDate   *time.Time `json:"due_date"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	User        *User        `json:"user,omitzero" model:"belongs_to"`
	SubTasks    []SubTask    `json:"sub_tasks,omitzero" model:"has_many,scope=Active"`
	Attachments []Attachment `json:"attachments,omitzero" model:"has_many,scope=Active"`
}

func (Task) Active(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNull("deleted_at")
}
