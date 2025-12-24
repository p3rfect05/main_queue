package post_queue

import (
	"context"
	"io"
	"log"
	"main_queue/gen/serverhttp"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// Handler implements the OpenAPI server interface using the queue use case.

type QueueService interface {
	PostEntry(ctx context.Context, namespace string, headers map[string]string, payload []byte) error
}

type Handler struct {
	queueService QueueService
}

// New wires a new handler instance.
func New(queueService QueueService) *Handler {
	return &Handler{queueService: queueService}
}

func (h *Handler) PostEnqueue(c echo.Context, params serverhttp.PostEnqueueParams) error {
	ctx := c.Request().Context()

	payload, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "invalid request body"})
	}

	headers := make(map[string]string, len(c.Request().Header))
	for key, values := range c.Request().Header {
		headers[key] = strings.Join(values, ",")
	}

	if params.Namespace == "" {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "namespace is required"})
	}

	err = h.queueService.PostEntry(ctx, params.Namespace, headers, payload)

	if err != nil {
		log.Println(err)
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to post message"})
	}

	return c.NoContent(http.StatusOK)
}
