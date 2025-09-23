package dto

import (
	"github.com/google/uuid"
	"time"
)

type Message struct {
	Id        uuid.UUID
	Priority  int
	CreatedAt time.Time
	Payload   string
}
