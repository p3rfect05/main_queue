package get_queue

import (
	"context"
	"github.com/labstack/echo/v4"
	"net/http"
	"priorityMQ/internal/dto"

	"priorityMQ/gen/serverhttp"
)

// Handler implements the OpenAPI server interface using the queue use case.

type QueueService interface {
	GetEntryByPriority(ctx context.Context, priority int) (dto.Message, error)
}
type Handler struct {
	queueService QueueService
}

// New wires a new handler instance.
func New(queueService QueueService) *Handler {
	return &Handler{queueService: queueService}
}

// GetQueue handles GET /queue.
func (h *Handler) GetQueue(c echo.Context, params serverhttp.GetQueueParams) error {
	ctx := c.Request().Context()

	msg, err := h.queueService.GetEntryByPriority(ctx, params.Priority)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to retrieve message"})
	}

	return c.JSON(http.StatusOK, serverhttp.MessageResponse{
		Id:        msg.Id.String(),
		Priority:  msg.Priority,
		Payload:   msg.Payload,
		CreatedAt: msg.CreatedAt,
	})
}
