package grpcapi

import (
	"context"
	"net"
	"testing"

	priorityv1 "github.com/carlinhosdantass/ReportCity/services/priority/gen/reportcity/priority/v1"
	"github.com/carlinhosdantass/ReportCity/services/priority/priority"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func client(t *testing.T) priorityv1.PriorityServiceClient {
	t.Helper()
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	calculator := priority.NewCalculator(priority.DefaultAnalyzers()...)
	priorityv1.RegisterPriorityServiceServer(server, NewServer(calculator))
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(server.Stop)

	connection, err := grpc.NewClient("passthrough:///buffer",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	return priorityv1.NewPriorityServiceClient(connection)
}

func TestCalculatePriorityThroughGRPC(t *testing.T) {
	response, err := client(t).CalculatePriority(context.Background(), &priorityv1.CalculatePriorityRequest{
		Title: "Risco urgente", Description: "Avenida bloqueada perto do hospital",
		Neighborhood: "Centro", CategoryId: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetLevel() != "CRITICAL" || len(response.GetSignals()) != 3 {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestInvalidReportBecomesInvalidArgument(t *testing.T) {
	_, err := client(t).CalculatePriority(context.Background(), &priorityv1.CalculatePriorityRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected INVALID_ARGUMENT, got %v", err)
	}
}
