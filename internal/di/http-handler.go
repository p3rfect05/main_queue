package di

import (
	"main_queue/internal/transport/httptransport"
	"main_queue/internal/transport/httptransport/ack_entry"
	"main_queue/internal/transport/httptransport/get_priority"
	"main_queue/internal/transport/httptransport/get_queue"
	"main_queue/internal/transport/httptransport/get_rules"
	"main_queue/internal/transport/httptransport/post_queue"
	"main_queue/internal/transport/httptransport/update_rules"
)

func (d *DI) GetHTTPHandlers() *httptransport.Handlers {
	return httptransport.New(
		d.GetQueueHandler(),
		d.PostQueueHandler(),
		d.AckEntryHandler(),
		d.GetPriorityHandler(),
		d.GetRulesHandler(),
		d.UpdateRulesHandler(),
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

func (d *DI) GetPriorityHandler() *get_priority.Handler {
	return get_priority.New(d.GetPriorityService())
}

func (d *DI) GetRulesHandler() *get_rules.Handler {
	return get_rules.New(d.GetRulesService())
}

func (d *DI) UpdateRulesHandler() *update_rules.Handler {
	return update_rules.New(d.GetRulesService())
}
