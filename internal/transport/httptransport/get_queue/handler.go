package get_queue

import (
	"context"
	"log"
	"main_queue/gen/serverhttp"
	"net/http"
	"strconv"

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

	priority := c.QueryParam("priority")
	if priority == "" {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "priority is required"})
	}

	numberOfMessagesRaw := c.QueryParam("number_of_messages")
	if numberOfMessagesRaw == "" {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "number_of_messages is required"})
	}

	numberOfMessages, err := strconv.Atoi(numberOfMessagesRaw)
	if err != nil || numberOfMessages < 1 {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "number_of_messages must be a positive integer"})
	}

	namespace := c.QueryParam("namespace")
	if namespace == "" {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "namespace is required"})
	}

	ids, err := h.queueService.GetEntriesByPriority(ctx, namespace, priority, numberOfMessages)

	if err != nil {
		log.Println(err)
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to retrieve message"})
	}

	return c.JSON(http.StatusOK, ids)
}
