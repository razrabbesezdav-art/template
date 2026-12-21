package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/razrabbesezdav-art/template/internal/config"
	"github.com/razrabbesezdav-art/template/internal/container"
	api "github.com/razrabbesezdav-art/template/internal/generated"
	tripv1 "github.com/razrabbesezdav-art/template/internal/generated/trip/v1"
	grpcinterceptor "github.com/razrabbesezdav-art/template/internal/grpc/interceptor"
	grpctrip "github.com/razrabbesezdav-art/template/internal/grpc/trip"
	httplayer "github.com/razrabbesezdav-art/template/internal/http"
	"github.com/razrabbesezdav-art/template/internal/http/middleware"
	"github.com/razrabbesezdav-art/template/internal/http/trip/create"
	"github.com/razrabbesezdav-art/template/internal/http/trip/finish"
	"github.com/razrabbesezdav-art/template/internal/http/trip/get"
	"github.com/razrabbesezdav-art/template/internal/http/trip/position"
	"github.com/razrabbesezdav-art/template/internal/infra/telemetry"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger, shutdownTelemetry, err := telemetry.Init(ctx, "trip-service", cfg.LogLevel)
	if err != nil {
		log.Fatalf("init telemetry: %v", err)
	}
	defer func() {
		_ = shutdownTelemetry(context.Background())
	}()

	c, err := container.New(ctx, cfg, logger)
	if err != nil {
		log.Fatalf("init container: %v", err)
	}
	defer c.DB.Close()

	defer func() {
		if c.Producer != nil {
			if err := c.Producer.Close(); err != nil {
				logger.Error("close kafka producer", slog.String("error", err.Error()))
			}
		}
	}()

	createHandler := create.NewHandler(c.CreateUC)
	getHandler := get.NewHandler(c.GetUC)
	finishHandler := finish.NewHandler(c.FinishUC)
	positionHandler := position.NewHandler(c.PositionSaveUC, c.PositionGetUC)

	router := httplayer.NewRouter(createHandler, getHandler, finishHandler, positionHandler)
	chiRouter := chi.NewRouter()
	chiRouter.Use(middleware.Logging(logger))
	chiRouter.Use(middleware.Metrics())
	api.HandlerFromMux(router, chiRouter)

	tracedRouter := otelhttp.NewHandler(chiRouter, "http.server",
		otelhttp.WithMessageEvents(otelhttp.ReadEvents, otelhttp.WriteEvents))

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           tracedRouter,
		ReadTimeout:       cfg.HTTPReadTimeout,
		ReadHeaderTimeout: cfg.HTTPReadTimeout,
		WriteTimeout:      cfg.HTTPWriteTimeout,
		IdleTimeout:       cfg.HTTPIdleTimeout,
	}

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			grpcinterceptor.Recover(logger),
			grpcinterceptor.Logging(logger),
			grpcinterceptor.Metrics(),
		),
	)

	tripServer := grpctrip.NewServer(c.CreateUC, c.GetUC, c.FinishUC, c.PositionSaveUC, c.PositionGetUC)
	tripv1.RegisterTripServiceServer(grpcServer, tripServer)

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatalf("listen grpc: %v", err)
	}

	scannerCtx, scannerCancel := context.WithCancel(ctx)
	go c.PositionScanner.Run(scannerCtx)
	c.PositionPool.Start(scannerCtx, cfg.PositionWorkers)

	httpErr := make(chan error, 1)
	go func() {
		logger.Info("HTTP server listening", slog.String("addr", cfg.HTTPAddr))
		httpErr <- server.ListenAndServe()
	}()

	grpcErr := make(chan error, 1)
	go func() {
		logger.Info("gRPC server listening", slog.String("addr", cfg.GRPCAddr))
		grpcErr <- grpcServer.Serve(lis)
	}()

	select {
	case err := <-httpErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", slog.String("error", err.Error()))
		}
	case err := <-grpcErr:
		if err != nil {
			logger.Error("gRPC server error", slog.String("error", err.Error()))
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	logger.Info("starting graceful shutdown")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown failed", slog.String("error", err.Error()))
	}

	grpcDone := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(grpcDone)
	}()
	select {
	case <-grpcDone:
	case <-shutdownCtx.Done():
		logger.Warn("gRPC graceful stop timed out, forcing stop")
		grpcServer.Stop()
	}

	scannerCancel()
	c.PositionPool.Stop()

	logger.Info("shutdown complete")
}