package utils

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type App interface {
	Start(ctx context.Context)
	Stop(ctx context.Context)
	GetShutdownTimeout() time.Duration
}

func Run(rootContext context.Context, a App) {
	startCtx, startCancel := context.WithCancel(rootContext)
	defer startCancel()

	a.Start(startCtx)

	quitCh := make(chan os.Signal, 1)
	signal.Notify(quitCh, os.Interrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	<-quitCh

	stopCtx, stopCancel := context.WithTimeout(context.Background(), a.GetShutdownTimeout())
	defer stopCancel()

	a.Stop(stopCtx)
}
