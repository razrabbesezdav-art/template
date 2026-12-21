package trip

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tripv1 "github.com/razrabbesezdav-art/template/internal/generated/trip/v1"
	grpcdomainerror "github.com/razrabbesezdav-art/template/internal/grpc/domainerror"
)

func (s *Server) FinishTrip(ctx context.Context, req *tripv1.FinishTripRequest) (*tripv1.Trip, error) {
	id, err := uuid.Parse(req.GetTripId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid trip_id")
	}

	result, err := s.finishUC.Finish(ctx, id)
	if err != nil {
		return nil, grpcdomainerror.Status(err)
	}

	return tripToProto(result), nil
}