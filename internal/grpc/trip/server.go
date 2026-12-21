package trip

import (
	"context"

	"github.com/google/uuid"

	"github.com/razrabbesezdav-art/template/internal/domain/trip"
	tripv1 "github.com/razrabbesezdav-art/template/internal/generated/trip/v1"
	createuc "github.com/razrabbesezdav-art/template/internal/usecase/trip/create"
	positionuc "github.com/razrabbesezdav-art/template/internal/usecase/trip/position"
)

type CreateUseCase interface {
	Create(ctx context.Context, req createuc.Request) (*trip.Trip, error)
}

type GetUseCase interface {
	Get(ctx context.Context, id uuid.UUID) (*trip.Trip, error)
}

type FinishUseCase interface {
	Finish(ctx context.Context, id uuid.UUID) (*trip.Trip, error)
}

type PositionSaveUseCase interface {
	Save(ctx context.Context, req positionuc.Request) (*trip.Position, error)
}

type PositionGetUseCase interface {
	GetPositions(ctx context.Context, tripID uuid.UUID) ([]*trip.Position, error)
}

type Server struct {
	tripv1.UnimplementedTripServiceServer

	createUC  CreateUseCase
	getUC     GetUseCase
	finishUC  FinishUseCase
	posSaveUC PositionSaveUseCase
	posGetUC  PositionGetUseCase
}

func NewServer(
	createUC CreateUseCase,
	getUC GetUseCase,
	finishUC FinishUseCase,
	posSaveUC PositionSaveUseCase,
	posGetUC PositionGetUseCase,
) *Server {
	return &Server{
		createUC:  createUC,
		getUC:     getUC,
		finishUC:  finishUC,
		posSaveUC: posSaveUC,
		posGetUC:  posGetUC,
	}
}