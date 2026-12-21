package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/razrabbesezdav-art/template/internal/domain/trip"
)

const EventTypeTripCompleted = "trip.completed"

type TripCompletedEvent struct {
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	TripID     string    `json:"trip_id"`
	UserID     string    `json:"user_id"`
	DriverID   string    `json:"driver_id"`
	Price      int64     `json:"price"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	OccurredAt time.Time `json:"occurred_at"`
}

type MessagePublisher interface {
	Publish(ctx context.Context, topic, key string, value []byte, headers map[string]string) error
}

type TripCompletedPublisher struct {
	publisher MessagePublisher
	topic     string
	now       func() time.Time
}

func NewTripCompletedPublisher(publisher MessagePublisher, topic string) *TripCompletedPublisher {
	return &TripCompletedPublisher{
		publisher: publisher,
		topic:     topic,
		now:       func() time.Time { return time.Now().UTC() },
	}
}

func (p *TripCompletedPublisher) Publish(ctx context.Context, t *trip.Trip) error {
	finishedAt := p.now()
	if t.FinishedAt() != nil {
		finishedAt = *t.FinishedAt()
	}

	event := TripCompletedEvent{
		EventID:    uuid.NewString(),
		EventType:  EventTypeTripCompleted,
		TripID:     t.ID().String(),
		UserID:     t.UserID().String(),
		DriverID:   t.DriverID().String(),
		Price:      t.Price(),
		StartedAt:  t.StartedAt().UTC(),
		FinishedAt: finishedAt.UTC(),
		OccurredAt: p.now(),
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal trip completed event: %w", err)
	}

	headers := map[string]string{
		"event_type":   EventTypeTripCompleted,
		"event_id":     event.EventID,
		"content-type": "application/json",
	}

	return p.publisher.Publish(ctx, p.topic, t.ID().String(), body, headers)
}