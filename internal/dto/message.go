package dto

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	Id        uuid.UUID
	Priority  string
	CreatedAt time.Time
	Namespace string
	Payload   []byte
}
