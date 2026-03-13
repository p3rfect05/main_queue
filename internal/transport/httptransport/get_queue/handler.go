package get_queue

import (
	"context"
	"log"
	"main_queue/gen/serverhttp"
	"main_queue/internal/dto"
	"net/http"

	"github.com/labstack/echo/v4"
)

// Handler implements the OpenAPI server interface using the queue use case.

type QueueService interface {
	GetEntriesByPriority(ctx context.Context, namespace, priority string, numberOfMessages int) ([]dto.Message, error)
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

	messages, err := h.queueService.GetEntriesByPriority(ctx, params.Namespace, params.Priority, params.NumberOfMessages)

	if err != nil {
		log.Println(err)
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to retrieve message"})
	}

	response, err := buildMessagesResponse(messages)
	if err != nil {
		log.Println(err)
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to decode message payload"})
	}

	return c.JSON(http.StatusOK, response)
}

func buildMessagesResponse(messages []dto.Message) (serverhttp.MessagesResponse, error) {
	response := serverhttp.MessagesResponse{
		Messages: make([]serverhttp.MessageResponse, 0, len(messages)),
	}

	for _, message := range messages {
		response.Messages = append(response.Messages, serverhttp.MessageResponse{
			Id:        message.Id,
			Priority:  message.Priority,
			CreatedAt: message.CreatedAt,
			Namespace: message.Namespace,
			Payload:   message.Payload,
		})
	}

	return response, nil
}
