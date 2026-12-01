package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	priorityv1 "github.com/carlinhosdantass/ReportCity/services/priority/gen/reportcity/priority/v1"
	"github.com/carlinhosdantass/ReportCity/services/priority/grpcapi"
	"github.com/carlinhosdantass/ReportCity/services/priority/priority"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthv1 "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	port := os.Getenv("PRIORITY_GRPC_PORT")
	if port == "" {
		port = "50051"
	}
	if len(os.Args) > 1 && os.Args[1] == "health" {
		os.Exit(checkHealth(port))
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		slog.Error("could not listen", "error", err)
		os.Exit(1)
	}

	server := grpc.NewServer()
	calculator := priority.NewCalculator(priority.DefaultAnalyzers()...)
	priorityv1.RegisterPriorityServiceServer(server, grpcapi.NewServer(calculator))
	healthServer := health.NewServer()
	healthv1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus(priorityv1.PriorityService_ServiceDesc.ServiceName, healthv1.HealthCheckResponse_SERVING)
	reflection.Register(server)

	go func() {
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
		<-signals
		healthServer.Shutdown()
		server.GracefulStop()
	}()

	slog.Info("priority service started", "port", port)
	if err := server.Serve(listener); err != nil {
		slog.Error("priority service stopped", "error", err)
		os.Exit(1)
	}
}

func checkHealth(port string) int {
	connection, err := grpc.NewClient("localhost:"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return 1
	}
	defer connection.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	response, err := healthv1.NewHealthClient(connection).Check(ctx, &healthv1.HealthCheckRequest{})
	if err != nil || response.GetStatus() != healthv1.HealthCheckResponse_SERVING {
		return 1
	}
	return 0
}
