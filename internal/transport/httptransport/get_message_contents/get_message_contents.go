package get_message_contents

import (
	"context"
	"errors"
	"main_queue/gen/serverhttp"
	"main_queue/internal/service/queue_service"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type QueueService interface {
	GetMessageContentById(ctx context.Context, id uuid.UUID) ([]byte, error)
}
type Handler struct {
	queueService QueueService
}

func New(queueService QueueService) *Handler {
	return &Handler{queueService: queueService}
}

func (h *Handler) GetMessageContent(c echo.Context, id openapi_types.UUID) error {
	ctx := c.Request().Context()

	contents, err := h.queueService.GetMessageContentById(ctx, id)

	switch {
	case err == nil:
	case errors.Is(err, queue_service.ErrRecordNotFound):
		return c.JSON(http.StatusNotFound, serverhttp.ErrorResponse{Message: "not found"})
	default:
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: err.Error()})
	}

	return c.Blob(http.StatusNotFound, "application/octet-stream", contents)
}
