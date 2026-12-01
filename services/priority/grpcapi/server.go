package grpcapi

import (
	"context"
	"errors"

	priorityv1 "github.com/carlinhosdantass/ReportCity/services/priority/gen/reportcity/priority/v1"
	"github.com/carlinhosdantass/ReportCity/services/priority/priority"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	priorityv1.UnimplementedPriorityServiceServer
	calculator *priority.Calculator
}

func NewServer(calculator *priority.Calculator) *Server {
	return &Server{calculator: calculator}
}

func (s *Server) CalculatePriority(ctx context.Context, request *priorityv1.CalculatePriorityRequest) (*priorityv1.CalculatePriorityResponse, error) {
	result, err := s.calculator.Calculate(ctx, priority.Report{
		Title: request.GetTitle(), Description: request.GetDescription(),
		Neighborhood: request.GetNeighborhood(), CategoryID: request.GetCategoryId(),
	})
	if errors.Is(err, priority.ErrInvalidReport) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return nil, status.Error(codes.DeadlineExceeded, err.Error())
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "priority calculation failed")
	}

	response := &priorityv1.CalculatePriorityResponse{Level: result.Level, Score: int32(result.Score)}
	for _, signal := range result.Signals {
		response.Signals = append(response.Signals, &priorityv1.PrioritySignal{Name: signal.Name, Score: int32(signal.Score)})
	}
	return response, nil
}
