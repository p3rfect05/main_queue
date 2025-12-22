package post_queue

import (
	"context"
	"github.com/labstack/echo/v4"
	"github.com/samber/lo"
	"log"
	"main_queue/gen/serverhttp"
	"net/http"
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

	var reqs []serverhttp.EnqueueMessageRequest

	if err := c.Bind(reqs); err != nil {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "invalid request"})
	}

	err := h.queueService.PostEntries(ctx, lo.Map(reqs, func(item serverhttp.EnqueueMessageRequest, _ int) string {
		return item.Payload
	})...)

	if err != nil {
		log.Println(err)
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to post message"})
	}

	return c.JSON(200, nil)
}
