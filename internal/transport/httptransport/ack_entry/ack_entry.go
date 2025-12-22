package ack_entry

import (
	"context"
	"main_queue/gen/serverhttp"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type QueueService interface {
	AckEntries(ctx context.Context, ids ...uuid.UUID) error
}
type Handler struct {
	queueService QueueService
}

func New(queueService QueueService) *Handler {
	return &Handler{queueService: queueService}
}

func (h *Handler) PostAck(c echo.Context) error {
	ctx := c.Request().Context()

	var reqs []serverhttp.AckMessageRequest

	if err := c.Bind(reqs); err != nil {
		return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "invalid request"})
	}

	uuids := make([]uuid.UUID, 0, len(reqs))

	for _, req := range reqs {
		id, err := uuid.Parse(req.Id)

		if err != nil {
			return c.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{Message: "invalid uuid"})
		}

		uuids = append(uuids, id)
	}

	err := h.queueService.AckEntries(ctx, uuids...)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{Message: "failed to retrieve message"})
	}

	return c.JSON(http.StatusOK, nil)
}
