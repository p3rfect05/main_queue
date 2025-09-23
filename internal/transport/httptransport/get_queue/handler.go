package get_queue

import (
	"context"
	"github.com/labstack/echo/v4"
	"github.com/samber/lo"
	"log"
	"net/http"
	"priorityMQ/internal/dto"

	"priorityMQ/gen/serverhttp"
)

// Handler implements the OpenAPI server interface using the queue use case.

type QueueService interface {
	GetEntriesByPriority(ctx context.Context, priority int) ([]dto.Message, error)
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

	msgs, err := h.queueService.GetEntriesByPriority(ctx, params.Priority)

	if err != nil {
		log.Println(err)
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to retrieve message"})
	}

	return c.JSON(http.StatusOK, lo.Map(msgs, func(msg dto.Message, _ int) serverhttp.MessageResponse {
		return serverhttp.MessageResponse{
			Id:        msg.Id.String(),
			Priority:  msg.Priority,
			Payload:   msg.Payload,
			CreatedAt: msg.CreatedAt,
		}
	}))
}
