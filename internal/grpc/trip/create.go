package trip

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tripv1 "github.com/razrabbesezdav-art/template/internal/generated/trip/v1"
	grpcdomainerror "github.com/razrabbesezdav-art/template/internal/grpc/domainerror"
	createuc "github.com/razrabbesezdav-art/template/internal/usecase/trip/create"
)

func (s *Server) CreateTrip(ctx context.Context, req *tripv1.CreateTripRequest) (*tripv1.Trip, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	driverID, err := uuid.Parse(req.GetDriverId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid driver_id")
	}

	startLat, startLon := coordinatesFromProto(req.GetStartPoint())
	endLat, endLon := coordinatesFromProto(req.GetEndPoint())

	result, err := s.createUC.Create(ctx, createuc.Request{
		UserID:   userID,
		DriverID: driverID,
		StartLat: startLat,
		StartLon: startLon,
		EndLat:   endLat,
		EndLon:   endLon,
		Price:    req.GetPrice(),
	})
	if err != nil {
		return nil, grpcdomainerror.Status(err)
	}

	return tripToProto(result), nil
}