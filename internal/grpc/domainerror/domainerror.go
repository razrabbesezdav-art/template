package domainerror

import (
    "errors"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"

    "github.com/razrabbesezdav-art/template/internal/domain/trip"
)

func Status(err error) error {
    switch {
    case errors.Is(err, trip.ErrInvalidLatitude),
        errors.Is(err, trip.ErrInvalidLongitude),
        errors.Is(err, trip.ErrRecordedInFuture):
        return status.Error(codes.InvalidArgument, err.Error())
    case errors.Is(err, trip.ErrTripNotFound):
        return status.Error(codes.NotFound, err.Error())
    case errors.Is(err, trip.ErrTripCompleted):
        return status.Error(codes.FailedPrecondition, err.Error())
    case errors.Is(err, trip.ErrDriverBusy):
        return status.Error(codes.AlreadyExists, err.Error())
    default:
        return status.Error(codes.Internal, "internal error")
    }
}