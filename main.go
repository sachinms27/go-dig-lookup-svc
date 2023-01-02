package main

import (
	"context"
	"github.com/sachinms27/go-dig-lookup-svc/internal/app"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	"os"
	"os/signal"
	"syscall"

	"github.com/sachinms27/go-dig-lookup-svc/docs"
	logger "github.com/sachinms27/go-dig-lookup-svc/pkg/log"
)

const (
	product     = "go-dig"
	component   = "lookup-svc"
	version     = "1.0"
	environment = "dev"
)

func main() {
	docs.SwaggerInfo.Version = version

	//Detect app configuration
	cfg := config.Detect()

	//initialize main context
	ctx, cancel := context.WithCancel(context.Background())

	//initialize logger
	log, _ := logger.InitializeLogging(product, component, version, environment, cfg)
	ctx = log.NewContext(ctx)

	//initialize grpc app
	log.Info("starting gRPC app...")
	g, err := app.NewDnsServer(ctx, cfg)
	if err != nil {
		log.Fatal("failed to initialize http app", logger.Error(err))
	}

	//start grpc app in background
	go func() {
		if err = g.Start(ctx); err != nil {
			log.Fatal("failed to start gRPC app", logger.Error(err))
		}
	}()

	//listen for signal termination on main routine
	termChan := make(chan os.Signal)
	signal.Notify(termChan, syscall.SIGINT, syscall.SIGTERM)

	<-termChan
	log.Info("initiating graceful shutdown...")
	//cancel context
	cancel()
}
