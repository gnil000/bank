package entities

import "github.com/google/uuid"

type Wallet struct {
	ID     uuid.UUID
	UserID uuid.UUID
	USD    float32
	RUB    float32
	EUR    float32
}
