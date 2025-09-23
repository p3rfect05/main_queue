package post_queue

import (
	"context"
	"github.com/labstack/echo/v4"
	"log"
	"priorityMQ/gen/serverhttp"
)

// Handler implements the OpenAPI server interface using the queue use case.

type QueueService interface {
	PostEntries(ctx context.Context, payloads ...string) error
}

type Handler struct {
	queueService QueueService
}

// New wires a new handler instance.
func New(queueService QueueService) *Handler {
	return &Handler{queueService: queueService}
}

func (h *Handler) PostEnqueue(c echo.Context) error {
	ctx := c.Request().Context()

	req := &serverhttp.EnqueueMessageRequest{}

	if err := c.Bind(req); err != nil {
		return c.JSON(400, serverhttp.ErrorResponse{Message: "invalid request"})
	}

	err := h.queueService.PostEntries(ctx, req.Payload)

	if err != nil {
		log.Println(err)
		return c.JSON(500, serverhttp.ErrorResponse{Message: "failed to post message"})
	}

	return c.JSON(200, nil)
}
