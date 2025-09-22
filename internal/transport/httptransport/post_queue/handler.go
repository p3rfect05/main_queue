package post_queue

import (
	"github.com/labstack/echo/v4"
)

// Handler implements the OpenAPI server interface using the queue use case.

type QueueService interface {
}

type Handler struct {
	queueService QueueService
}

// New wires a new handler instance.
func New(queueService QueueService) *Handler {
	return &Handler{queueService: queueService}
}

func (h *Handler) PostEnqueue(c echo.Context) error {
	_ = c.Request().Context()

	return nil
}
