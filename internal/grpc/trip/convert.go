package trip

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/razrabbesezdav-art/template/internal/domain/trip"
	tripv1 "github.com/razrabbesezdav-art/template/internal/generated/trip/v1"
)

func coordinatesFromProto(c *tripv1.Coordinates) (lat, lon float64) {
	if c == nil {
		return 0, 0
	}
	return c.GetLatitude(), c.GetLongitude()
}

func coordinatesToProto(lat, lon float64) *tripv1.Coordinates {
	return &tripv1.Coordinates{
		Latitude:  lat,
		Longitude: lon,
	}
}

func timeFromProto(t *timestamppb.Timestamp) time.Time {
	if t == nil {
		return time.Time{}
	}
	return t.AsTime()
}

func timeValueToProto(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

func timePtrToProto(t *time.Time) *timestamppb.Timestamp {
	if t == nil || t.IsZero() {
		return nil
	}
	return timestamppb.New(*t)
}

func statusFromDomain(s trip.Status) tripv1.TripStatus {
	switch s {
	case trip.StatusActive:
		return tripv1.TripStatus_TRIP_STATUS_ACTIVE
	case trip.StatusCompleted:
		return tripv1.TripStatus_TRIP_STATUS_COMPLETED
	default:
		return tripv1.TripStatus_TRIP_STATUS_UNSPECIFIED
	}
}

func tripToProto(t *trip.Trip) *tripv1.Trip {
	return &tripv1.Trip{
		Id:             fmt.Sprint(t.ID()),
		UserId:         fmt.Sprint(t.UserID()),
		DriverId:       fmt.Sprint(t.DriverID()),
		StartPoint:     coordinatesToProto(t.StartLat(), t.StartLon()),
		EndPoint:       coordinatesToProto(t.EndLat(), t.EndLon()),
		Price:          t.Price(),
		Status:         statusFromDomain(t.Status()),
		StartedAt:      timeValueToProto(t.StartedAt()),
		FinishedAt:     timePtrToProto(t.FinishedAt()),
		LastPositionAt: timePtrToProto(t.LastPositionAt()),
	}
}

func positionToProto(p *trip.Position) *tripv1.Position {
	return &tripv1.Position{
		Id:          p.ID(),
		TripId:      fmt.Sprint(p.TripID()),
		Coordinates: coordinatesToProto(p.Latitude(), p.Longitude()),
		RecordedAt:  timeValueToProto(p.RecordedAt()),
	}
}