package httptransport

import (
	"main_queue/internal/transport/httptransport/ack_entry"
	"main_queue/internal/transport/httptransport/get_message_contents"
	"main_queue/internal/transport/httptransport/get_queue"
	"main_queue/internal/transport/httptransport/post_queue"
)

type (
	GetQueueHandler   = get_queue.Handler
	PostQueueHandler  = post_queue.Handler
	AckEntryHandler   = ack_entry.Handler
	GetMessageContentHandler = get_message_contents.Handler
)
type Handlers struct {
	*GetQueueHandler
	*PostQueueHandler
	*AckEntryHandler
	*GetMessageContentHandler
}

func New(
	getQueueHandler *GetQueueHandler,
	postQueueHandler *PostQueueHandler,
	ackEntryHandler *AckEntryHandler,
	getMessageContent *GetMessageContentHandler,
) *Handlers {
	return &Handlers{
		GetQueueHandler:   getQueueHandler,
		PostQueueHandler:  postQueueHandler,
		AckEntryHandler:   ackEntryHandler,
		GetMessageContentHandler: getMessageContent,
	}
}
