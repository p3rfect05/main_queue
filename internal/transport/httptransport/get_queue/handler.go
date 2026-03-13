package get_queue

import (
	"context"
	"log"
	"main_queue/gen/serverhttp"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// Handler implements the OpenAPI server interface using the queue use case.

type QueueService interface {
	GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfMessages int) ([]uuid.UUID, error)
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

	if params.Priority == "" {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "priority is required"})
	}

	if params.NumberOfMessages < 1 {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "number_of_messages must be a positive integer"})
	}

	if params.Priority == "" {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "namespace is required"})
	}

	ids, err := h.queueService.GetEntriesByPriority(ctx, params.Namespace, params.Priority, params.NumberOfMessages)

	if err != nil {
		log.Println(err)
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to retrieve message"})
	}

	serverhttp.MessagesResponse{}
	return c.JSON(http.StatusOK, ids)
}
