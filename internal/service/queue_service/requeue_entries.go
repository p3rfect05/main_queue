package queue_service

import (
	"context"
	"main_queue/internal/logger"
	"time"

	"go.uber.org/zap"
)

func (s *Service) StartRequeue(ctx context.Context, timeout time.Duration, batchSize int) {
	l := logger.FromContext(ctx)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(timeout):
				requeued, err := s.postgresStorage.RequeueExpired(ctx, timeout, batchSize)

				if err != nil {
					l.Error("error while requeueing expired record", zap.Error(err))
				} else {
					l.Info("successfully requeued records", zap.Int("requeued", requeued))
				}
			}
		}
	}()
}
