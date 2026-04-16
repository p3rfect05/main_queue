package rules_service

import (
	"context"
	"main_queue/internal/repository/inmemory"
	"time"
)

func (s *Service) StartUpdatingRules(ctx context.Context, timeout time.Duration) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(timeout):
				rules, err := s.storage.GetRulesForAllNamespaces(ctx)

				if err != nil {
					// TODO log
				} else {
					inmemory.SetRulesOfNamespace(rules)
				}
			}
		}
	}()
}
