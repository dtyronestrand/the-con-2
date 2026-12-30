package models

import (
	"uuid"

	"go.laravel.com/model"
)

type Service struct {
	model.Model
	ID         uuid.UUID `json:"id"`
	CategoryID uuid.UUID `json:"category_id"`
	Name       string    `json:"name"`
	URL        string    `json:"url"`
	Icon       string    `json:"icon"`

	Category *Category `json:"category,omitzero" model:"belongs_to"`
}
