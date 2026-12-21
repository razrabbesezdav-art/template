package finish

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/razrabbesezdav-art/template/internal/domain/trip"
)

const eventTypeTripCompleted = "trip.completed"

type EventPublisher interface {
	Publish(ctx context.Context, t *trip.Trip) error
}

type PublishMetrics interface {
	Published(eventType, result string)
}

type Option func(*UseCase)

func WithEventPublisher(p EventPublisher) Option {
	return func(uc *UseCase) { uc.publisher = p }
}

func WithLogger(l *slog.Logger) Option {
	return func(uc *UseCase) { uc.logger = l }
}

func WithMetrics(m PublishMetrics) Option {
	return func(uc *UseCase) { uc.metrics = m }
}

type UseCase struct {
	repo      tripRepository
	tx        txManager
	publisher EventPublisher
	logger    *slog.Logger
	metrics   PublishMetrics
}

func New(repo tripRepository, tx txManager, opts ...Option) *UseCase {
	uc := &UseCase{repo: repo, tx: tx}
	for _, opt := range opts {
		opt(uc)
	}
	return uc
}

func (uc *UseCase) Finish(ctx context.Context, id uuid.UUID) (*trip.Trip, error) {
	var t *trip.Trip

	err := uc.tx.Do(ctx, func(txCtx context.Context) error {
		found, err := uc.repo.Get(txCtx, id)
		if err != nil {
			return err
		}

		if err := found.Finish(time.Now().UTC()); err != nil {
			return err
		}

		if err := uc.repo.Update(txCtx, found); err != nil {
			return err
		}

		t = found
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("usecase finish trip: %w", err)
	}

	if uc.publisher != nil {
		if err := uc.publisher.Publish(ctx, t); err != nil {
			if uc.logger != nil {
				uc.logger.Error("publish trip completed event",
					slog.String("trip_id", t.ID().String()),
					slog.String("error", err.Error()),
				)
			}
			if uc.metrics != nil {
				uc.metrics.Published(eventTypeTripCompleted, "error")
			}
		} else if uc.metrics != nil {
			uc.metrics.Published(eventTypeTripCompleted, "ok")
		}
	}

	return t, nil
}