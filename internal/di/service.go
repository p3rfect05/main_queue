package di

import (
	"main_queue/internal/service/priority_service"
	"main_queue/internal/service/queue_service"
	"main_queue/internal/service/rules_service"
)

func (d *DI) QueueService() *queue_service.Service {
	return queue_service.New(d.GetPostgresStorage(), d.GetPriorityService())
}

func (d *DI) GetPriorityService() *priority_service.Service {
	return priority_service.New(d.GetRulesService())
}

func (d *DI) GetRulesService() *rules_service.Service {
	return rules_service.New(d.GetPostgresStorage())
}
