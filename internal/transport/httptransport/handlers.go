package httptransport

import (
	"priorityMQ/internal/transport/httptransport/get_queue"
	"priorityMQ/internal/transport/httptransport/post_queue"
)

type (
	GetQueueHandler  = get_queue.Handler
	PostQueueHandler = post_queue.Handler
)
type Handlers struct {
	*GetQueueHandler
	*PostQueueHandler
}

func New(
	getQueueHandler *GetQueueHandler,
	postQueueHandler *PostQueueHandler,
) *Handlers {
	return &Handlers{
		GetQueueHandler:  getQueueHandler,
		PostQueueHandler: postQueueHandler,
	}
}
