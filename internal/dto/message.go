package dto

import "time"

type Message struct {
	Id        int
	Priority  int
	CreatedAt time.Time
	Payload   int
}
