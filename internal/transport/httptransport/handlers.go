package httptransport

import (
	"main_queue/internal/transport/httptransport/ack_entry"
	"main_queue/internal/transport/httptransport/get_priority"
	"main_queue/internal/transport/httptransport/get_queue"
	"main_queue/internal/transport/httptransport/get_rules"
	"main_queue/internal/transport/httptransport/post_queue"
	"main_queue/internal/transport/httptransport/update_rules"
)

type (
	GetQueueHandler    = get_queue.Handler
	PostQueueHandler   = post_queue.Handler
	AckEntryHandler    = ack_entry.Handler
	GetPriorityHandler = get_priority.Handler
	GetRulesHandler    = get_rules.Handler
	UpdateRulesHandler = update_rules.Handler
)
type Handlers struct {
	*GetQueueHandler
	*PostQueueHandler
	*AckEntryHandler
	*GetPriorityHandler
	*GetRulesHandler
	*UpdateRulesHandler
}

func New(
	getQueueHandler *GetQueueHandler,
	postQueueHandler *PostQueueHandler,
	ackEntryHandler *AckEntryHandler,
	getPriorityHandler *GetPriorityHandler,
	getRulesHandler *GetRulesHandler,
	updateRulesHandler *UpdateRulesHandler,
) *Handlers {
	return &Handlers{
		GetQueueHandler:    getQueueHandler,
		PostQueueHandler:   postQueueHandler,
		AckEntryHandler:    ackEntryHandler,
		GetPriorityHandler: getPriorityHandler,
		GetRulesHandler:    getRulesHandler,
		UpdateRulesHandler: updateRulesHandler,
	}
}
