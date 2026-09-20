// Package eventbus provides durable delivery for cross-service video events.
package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

const (
	StreamName          = "VIDEO_EVENTS"
	UploadQueuedSubject = "video.upload.queued"
	TranscodedSubject   = "video.transcoded.success"
)

// VideoUploadEvent is intentionally small: video bytes stay in object/shared
// storage and only the immutable job metadata travels through the broker.
type VideoUploadEvent struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	RawPath    string    `json:"raw_path"`
	SizeBytes  int64     `json:"size_bytes"`
	UploadedAt time.Time `json:"uploaded_at"`
	Status     string    `json:"status"`
}

type Bus struct {
	nc *nats.Conn
	js nats.JetStreamContext
}

func Connect(url string) (*Bus, error) {
	nc, err := nats.Connect(url, nats.Name("streampulse"), nats.Timeout(5*time.Second))
	if err != nil {
		return nil, fmt.Errorf("connect to NATS: %w", err)
	}

	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("create JetStream context: %w", err)
	}

	if _, err := js.StreamInfo(StreamName); err != nil {
		if err != nats.ErrStreamNotFound {
			nc.Close()
			return nil, fmt.Errorf("inspect event stream: %w", err)
		}
		_, err = js.AddStream(&nats.StreamConfig{
			Name:      StreamName,
			Subjects:  []string{"video.>"},
			Storage:   nats.FileStorage,
			Retention: nats.LimitsPolicy,
			MaxAge:    7 * 24 * time.Hour,
		})
		if err != nil && err != nats.ErrStreamNameAlreadyInUse {
			nc.Close()
			return nil, fmt.Errorf("create event stream: %w", err)
		}
	}

	return &Bus{nc: nc, js: js}, nil
}

func (b *Bus) Close() {
	if b != nil && b.nc != nil {
		b.nc.Drain()
		b.nc.Close()
	}
}

func (b *Bus) Publish(ctx context.Context, subject string, event VideoUploadEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	msg := nats.NewMsg(subject)
	msg.Data = payload
	// JetStream de-duplicates messages with the same ID for its configured window.
	msg.Header.Set(nats.MsgIdHdr, event.ID+":"+event.Status)
	if _, err := b.js.PublishMsg(msg, nats.Context(ctx)); err != nil {
		return fmt.Errorf("publish %s: %w", subject, err)
	}
	return nil
}

func (b *Bus) SubscribeUploadJobs(durableName string, handler func(context.Context, VideoUploadEvent) error) (*nats.Subscription, error) {
	return b.js.Subscribe(UploadQueuedSubject, func(msg *nats.Msg) {
		var event VideoUploadEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			_ = msg.Term()
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		if err := handler(ctx, event); err != nil {
			// No ACK means JetStream redelivers this durable job.
			return
		}
		_ = msg.Ack()
	}, nats.Durable(durableName), nats.ManualAck(), nats.AckWait(30*time.Minute), nats.BindStream(StreamName))
}
