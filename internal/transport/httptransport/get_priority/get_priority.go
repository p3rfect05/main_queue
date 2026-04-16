package get_priority

import (
	"context"
	"main_queue/gen/serverhttp"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	priorityService PriorityService
}

type PriorityService interface {
	GetPriorityForNamespace(ctx context.Context, headers map[string]string, namespace string) (string, error)
}

func New(priorityService PriorityService) *Handler {
	return &Handler{
		priorityService: priorityService,
	}
}

func (h *Handler) GetPriority(e echo.Context) error {
	ctx := e.Request().Context()
	var req serverhttp.GetPriorityRequest
	if err := e.Bind(&req); err != nil {
		return e.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{
			Message: err.Error(),
		})
	}

	priority, err := h.priorityService.GetPriorityForNamespace(ctx, req.Headers, req.Namespace)
	if err != nil {
		return e.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{
			Message: err.Error(),
		})
	}

	return e.JSON(http.StatusOK, serverhttp.GetPriorityResponse{
		Priority: priority,
	})
}
