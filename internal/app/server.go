package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/sachinms27/go-dig-lookup-svc/internal/cache"
	"github.com/sachinms27/go-dig-lookup-svc/internal/resolv"
	c "github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	pb "github.com/sachinms27/go-dig-lookup-svc/pkg/types"
	"google.golang.org/grpc"
	"net"
)

const SettingAppGrpcPort = "app.grpc.port"

type DNSServer struct {
	pb.UnimplementedDnsServiceServer
	port int

	resolver *resolv.Resolver
	cache    cache.Client
	hosts    *resolv.Hosts
	logger   log.Logger
}

func NewDnsServer(ctx context.Context, cfg c.Configuration) (*DNSServer, error) {
	logger := log.FromContext(ctx)
	logger.Info("initializing grpc app")
	port := c.GetSettingAsInt(cfg, SettingAppGrpcPort, 5001)

	resolver, err := resolv.NewResolver(ctx, cfg)
	if err != nil {
		logger.Error("failed to initialize resolv resolver", log.Error(err))
		return nil, err
	}

	dbConf, err := cache.InitDbConf(cfg)
	if err != nil {
		logger.Error("failed to initialize remote cache config", log.Error(err))
		return nil, err
	}

	cacheClient, err := cache.NewClient(cfg, dbConf)
	if err != nil {
		logger.Error("failed to initialize cache client", log.Error(err))
		return nil, err
	}

	logSvr := &DNSServer{
		port:     port,
		resolver: resolver,
		cache:    cacheClient,
		hosts:    resolv.NewHosts(ctx, cfg, dbConf),
		logger:   logger,
	}

	//graceful shutdown
	go func() {
		<-ctx.Done()
	}()
	return logSvr, nil
}

func (s *DNSServer) Start(ctx context.Context) error {
	//Register gRPC app
	logger := log.FromContext(ctx)
	logger.Info("registering grpc listener...", log.Int("port", s.port))
	conn, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", s.port))
	if err != nil {
		return err
	}
	defer func(l net.Listener) {
		_ = l.Close()
	}(conn)

	//Create RPC app
	var opts []grpc.ServerOption
	//Add grpc app options such as read/write buffer size etc.
	opts = append(opts, grpc.EmptyServerOption{})
	grpcServer := grpc.NewServer(opts...)

	//Register RPC app
	pb.RegisterDnsServiceServer(grpcServer, s)
	err = grpcServer.Serve(conn)
	if err != nil {
		return errors.New(fmt.Sprintf("failed to listen on gRPC port %d", s.port))
	}
	return nil
}
