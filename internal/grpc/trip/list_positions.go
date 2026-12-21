package trip

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tripv1 "github.com/razrabbesezdav-art/template/internal/generated/trip/v1"
	grpcdomainerror "github.com/razrabbesezdav-art/template/internal/grpc/domainerror"
)

func (s *Server) ListPositions(ctx context.Context, req *tripv1.ListPositionsRequest) (*tripv1.ListPositionsResponse, error) {
	tripID, err := uuid.Parse(req.GetTripId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid trip_id")
	}

	positions, err := s.posGetUC.GetPositions(ctx, tripID)
	if err != nil {
		return nil, grpcdomainerror.Status(err)
	}

	resp := &tripv1.ListPositionsResponse{
		Positions: make([]*tripv1.Position, 0, len(positions)),
	}
	for _, p := range positions {
		resp.Positions = append(resp.Positions, positionToProto(p))
	}

	return resp, nil
}