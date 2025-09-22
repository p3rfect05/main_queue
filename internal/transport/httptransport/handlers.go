package httptransport

import (
	"priorityMQ/internal/transport/httptransport/get_queue"
	"priorityMQ/internal/transport/httptransport/post_queue"
)

type (
	GetQueue  = get_queue.Handler
	PostQueue = post_queue.Handler
)
type Handlers struct {
	*GetQueue
	*PostQueue
}

func New(
	getQueue *GetQueue,
	postQueue *PostQueue,
) *Handlers {
	return &Handlers{
		GetQueue:  getQueue,
		PostQueue: postQueue,
	}
}
