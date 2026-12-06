package models

import "time"

// Tag groups documents by topic.
type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Documents []Document `json:"documents,omitzero" model:"belongs_to_many"`
}
