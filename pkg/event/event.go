package event

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

type Envelope struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Occurred time.Time      `json:"occurred_at"`
	UserID   int64          `json:"user_id"`
	Payload  map[string]any `json:"payload"`
}

func New(eventType string, userID int64, payload map[string]any) Envelope {
	return Envelope{
		ID:       uuid.NewString(),
		Type:     eventType,
		Occurred: time.Now().UTC(),
		UserID:   userID,
		Payload:  payload,
	}
}

type Publisher interface {
	Publish(ctx context.Context, topic string, envelope Envelope) error
}

type LogPublisher struct {
	Logger *slog.Logger
}

func (p LogPublisher) Publish(ctx context.Context, topic string, envelope Envelope) error {
	data, _ := json.Marshal(envelope)
	p.Logger.InfoContext(ctx, "event published", "topic", topic, "event", string(data))
	return nil
}
