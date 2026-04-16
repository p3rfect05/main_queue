package get_rules

import (
	"context"
	"errors"
	"main_queue/gen/serverhttp"
	"main_queue/internal/dto"
	"main_queue/internal/service/rules_service"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/samber/lo"
)

type Handler struct {
	ruleService RuleService
}

type RuleService interface {
	GetRulesByNamespace(ctx context.Context, namespace string) (dto.NamespaceRules, error)
}

func New(ruleService RuleService) *Handler {
	return &Handler{
		ruleService: ruleService,
	}
}

func (h *Handler) GetRules(e echo.Context, params serverhttp.GetRulesParams) error {
	ctx := e.Request().Context()
	rules, err := h.ruleService.GetRulesByNamespace(ctx, params.Namespace)
	if err != nil {
		if errors.Is(err, rules_service.ErrRecordNotFound) {
			return e.JSON(http.StatusNotFound, serverhttp.ErrorResponse{
				Message: err.Error(),
			})
		}

		return e.JSON(http.StatusInternalServerError, serverhttp.ErrorResponse{
			Message: err.Error(),
		})
	}

	return e.JSON(http.StatusOK, serverhttp.RulesResponse{
		DefaultPriority: rules.DefaultPriority,
		HeaderRules: lo.MapEntries(rules.HeaderRules, func(headerName string, rule dto.HeaderRule) (string, serverhttp.HeaderRule) {
			return headerName, serverhttp.HeaderRule{
				DefaultPriority: rule.DefaultPriority,
				ValueToPriority: rule.ValueToPriority,
			}
		}),
		PriorityScale: rules.PriorityScale,
		Strategy: serverhttp.Strategy{
			AvgAlgorithm: lo.ToPtr(lo.Switch[dto.AvgAlgorithm, serverhttp.StrategyAvgAlgorithm](*rules.Strategy.AvgAlgorithm).
				Case(dto.Ceil, serverhttp.Ceil).
				Case(dto.Floor, serverhttp.Floor).
				Case(dto.Round, serverhttp.Round).
				Default("")),
			HeaderOrder: rules.Strategy.HeaderOrder,
			StrategyType: lo.Switch[dto.StrategyType, serverhttp.StrategyStrategyType](rules.Strategy.StrategyType).
				Case(dto.MAX, serverhttp.MAX).
				Case(dto.MIN, serverhttp.MIN).
				Case(dto.AVG, serverhttp.AVG).
				Case(dto.FIRSTMATCH, serverhttp.FIRSTMATCH).
				Default(""),
		},
	})
}
