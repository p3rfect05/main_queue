package di

import "main_queue/internal/service/queue_service"

func (d *DI) QueueService() *queue_service.Service {
	return queue_service.New(d.GetPostgresStorage(), d.GetPriorityStorage())
}
