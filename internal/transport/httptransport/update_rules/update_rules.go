package update_rules

import (
	"context"
	"main_queue/gen/serverhttp"
	"main_queue/internal/dto"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/samber/lo"
)

type Handler struct {
	ruleService RuleService
}

type RuleService interface {
	SaveNamespaceRules(ctx context.Context, namespace string, rules dto.NamespaceRules) error
}

func New(ruleService RuleService) *Handler {
	return &Handler{
		ruleService: ruleService,
	}
}

func (h *Handler) UpdateRules(e echo.Context) error {
	ctx := e.Request().Context()
	var req serverhttp.UpdateRulesRequest
	if err := e.Bind(&req); err != nil {
		return e.JSON(http.StatusBadRequest, serverhttp.ErrorResponse{
			Message: err.Error(),
		})
	}

	rules := rulesFromRequest(req)

	if err := h.ruleService.SaveNamespaceRules(ctx, req.Namespace, rules); err != nil {
		return e.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{
			Message: err.Error(),
		})
	}

	return e.JSON(http.StatusOK, nil)
}

func rulesFromRequest(req serverhttp.UpdateRulesRequest) dto.NamespaceRules {
	return dto.NamespaceRules{
		PriorityScale: req.PriorityScale,
		HeaderRules: lo.MapEntries(req.HeaderRules, func(headerName string, rule serverhttp.HeaderRule) (string, dto.HeaderRule) {
			return headerName, dto.HeaderRule{
				DefaultPriority: rule.DefaultPriority,
				ValueToPriority: rule.ValueToPriority,
			}
		}),
		DefaultPriority: req.DefaultPriority,
		Strategy: dto.Strategy{
			StrategyType: lo.Switch[serverhttp.StrategyStrategyType, dto.StrategyType](req.Strategy.StrategyType).
				Case(serverhttp.MAX, dto.MAX).
				Case(serverhttp.MIN, dto.MIN).
				Case(serverhttp.AVG, dto.AVG).
				Case(serverhttp.FIRSTMATCH, dto.FIRSTMATCH).
				Default(dto.StrategyType(0)),
			HeaderOrder: req.Strategy.HeaderOrder,
			AvgAlgorithm: lo.If(req.Strategy.AvgAlgorithm == nil, (*dto.AvgAlgorithm)(nil)).
				ElseF(func() *dto.AvgAlgorithm {
					return lo.ToPtr(lo.Switch[serverhttp.StrategyAvgAlgorithm, dto.AvgAlgorithm](*req.Strategy.AvgAlgorithm).
						Case(serverhttp.Ceil, dto.Ceil).
						Case(serverhttp.Floor, dto.Floor).
						Case(serverhttp.Round, dto.Round).
						Default(dto.AvgAlgorithm(0)))
				}),
		},
	}
}
