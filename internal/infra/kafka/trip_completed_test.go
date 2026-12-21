package kafka

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/razrabbesezdav-art/template/internal/domain/trip"
)

type fakePublisher struct {
	topic   string
	key     string
	value   []byte
	headers map[string]string
}

func (f *fakePublisher) Publish(ctx context.Context, topic, key string, value []byte, headers map[string]string) error {
	f.topic = topic
	f.key = key
	f.value = value
	f.headers = headers
	return nil
}

func TestTripCompletedPublisher_Publish(t *testing.T) {
	fp := &fakePublisher{}
	pub := NewTripCompletedPublisher(fp, "trip.events.v1")

	id := uuid.New()
	userID := uuid.New()
	driverID := uuid.New()
	started := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	finished := time.Date(2026, 8, 24, 12, 18, 0, 0, time.UTC)

	tr := trip.Restore(id, userID, driverID, 0, 0, 0, 0, 1450, trip.StatusCompleted, started, &finished)

	if err := pub.Publish(context.Background(), tr); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	if fp.topic != "trip.events.v1" {
		t.Errorf("topic = %q, want trip.events.v1", fp.topic)
	}
	if fp.key != id.String() {
		t.Errorf("key = %q, want %q", fp.key, id.String())
	}
	if fp.headers["event_type"] != "trip.completed" {
		t.Errorf("event_type = %q", fp.headers["event_type"])
	}
	if fp.headers["content-type"] != "application/json" {
		t.Errorf("content-type = %q", fp.headers["content-type"])
	}

	var ev TripCompletedEvent
	if err := json.Unmarshal(fp.value, &ev); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	if ev.EventID == "" || ev.EventID != fp.headers["event_id"] {
		t.Errorf("event_id header = %q, body = %q", fp.headers["event_id"], ev.EventID)
	}
	if ev.TripID != id.String() || ev.UserID != userID.String() || ev.DriverID != driverID.String() {
		t.Errorf("ids mismatch: %+v", ev)
	}
	if ev.Price != 1450 {
		t.Errorf("price = %d, want 1450", ev.Price)
	}
	if !ev.StartedAt.Equal(started) || !ev.FinishedAt.Equal(finished) {
		t.Errorf("times mismatch: %+v", ev)
	}
}
