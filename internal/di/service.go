package di

import "priorityMQ/internal/service/queue_service"

func (d *DI) QueueService() *queue_service.Service {
	return queue_service.New(d.GetMessageDataRepo(), d.GetMessagePriorityRepo())
}
