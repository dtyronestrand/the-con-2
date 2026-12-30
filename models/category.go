package models

import (
	"uuid"

	"go.laravel.com/model"
)

type Category struct {
	model.Model

	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`

	Services []Service `json:"services,omitzero" model:"has_many"`
}
