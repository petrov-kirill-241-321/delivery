package models

import (
	"time"

	"github.com/google/uuid"
)

type CreateReviewRequest struct {
	Rating float64 `json:"rating"`
	Text   string  `json:"text"`
}

type Review struct {
	ID        uuid.UUID `json:"id" db:"id"`
	OrderID   uuid.UUID `json:"order_id" db:"order_id"`
	CourierID uuid.UUID `json:"courier_id" db:"courier_id"`
	Rating    float64   `json:"rating" db:"rating"`
	Text      string    `json:"text" db:"text"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
