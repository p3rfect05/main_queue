package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"main_queue/internal/di"
	"main_queue/internal/logger"
	"main_queue/internal/transport/httptransport"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"
)

const shutdownContextTimeout = 30 * time.Second

func main() {
	serverCtx, serverCancel := context.WithCancel(context.Background())

	// configs
	container := di.New(serverCtx)

	l := container.Logger()

	serverCtx = logger.NewContext(serverCtx, l)

	defer func(l *zap.Logger) {
		if err := l.Sync(); err != nil {
			log.Printf("can`t sync zap logs: %s", err)
		}
	}(l)

	container.QueueService().StartRequeue(serverCtx, container.Config().RequeueTimeoutSeconds, container.Config().RequeueBatch)

	container.GetRulesService().StartUpdatingRules(serverCtx, container.Config().UpdateRulesInMemory)
	
	httpServer := httptransport.NewServer(
		container.GetHTTPHandlers(),
	)

	l.Info("starting server...")

	go func() {
		if err := httpServer.Start(fmt.Sprintf(":%d", container.Config().HTTPServerListenPort)); !errors.Is(err, http.ErrServerClosed) {
			l.Fatal("can't start http server", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit

	l.Info("shutdown service")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownContextTimeout)
	defer cancel()

	var serverWg sync.WaitGroup

	shutdownServersFunc := []func(){
		func() {
			defer serverWg.Done()

			if err := httpServer.Shutdown(shutdownCtx); err != nil {
				l.Error("can't stop http server", zap.Error(err))
			}
		},
	}

	serverWg.Add(len(shutdownServersFunc))

	for _, shutdown := range shutdownServersFunc {
		go shutdown()
	}

	serverWg.Wait()

	serverCancel()

	container.Shutdown(shutdownCtx)
}
