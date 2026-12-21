package trip

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tripv1 "github.com/razrabbesezdav-art/template/internal/generated/trip/v1"
	grpcdomainerror "github.com/razrabbesezdav-art/template/internal/grpc/domainerror"
	positionuc "github.com/razrabbesezdav-art/template/internal/usecase/trip/position"
)

func (s *Server) AddPosition(ctx context.Context, req *tripv1.AddPositionRequest) (*tripv1.Position, error) {
	tripID, err := uuid.Parse(req.GetTripId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid trip_id")
	}

	lat, lon := coordinatesFromProto(req.GetCoordinates())

	result, err := s.posSaveUC.Save(ctx, positionuc.Request{
		TripID:     tripID,
		Latitude:   lat,
		Longitude:  lon,
		RecordedAt: timeFromProto(req.GetRecordedAt()),
	})
	if err != nil {
		return nil, grpcdomainerror.Status(err)
	}

	return positionToProto(result), nil
}