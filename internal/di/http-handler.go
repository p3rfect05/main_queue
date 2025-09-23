package di

import (
	"priorityMQ/internal/transport/httptransport"
	"priorityMQ/internal/transport/httptransport/ack_entry"
	"priorityMQ/internal/transport/httptransport/get_queue"
	"priorityMQ/internal/transport/httptransport/post_queue"
)

func (d *DI) GetHTTPHandlers() *httptransport.Handlers {
	return httptransport.New(
		d.GetQueueHandler(),
		d.PostQueueHandler(),
		d.AckEntryHandler(),
	)
}

func (d *DI) GetQueueHandler() *get_queue.Handler {
	return get_queue.New(d.QueueService())
}

func (d *DI) PostQueueHandler() *post_queue.Handler {
	return post_queue.New(d.QueueService())
}

func (d *DI) AckEntryHandler() *ack_entry.Handler {
	return ack_entry.New(d.QueueService())
}
