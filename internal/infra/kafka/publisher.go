package kafka

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
	"go.uber.org/fx"

	"backend/internal/domain/entities"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
)

const (
	TopicRawEvents        = "events.raw"
	TopicAttributedEvents = "events.attributed"
)

type EventMessage struct {
	Event     entities.Event `json:"event"`
	EventType string         `json:"event_type_key"`
}
type EventPublisher struct {
	writer *kafka.Writer
	logger *logger.Logger
}

func NewEventPublisher(cfg *config.Config, logger *logger.Logger, lc fx.Lifecycle) *EventPublisher {
	w := &kafka.Writer{
		Addr:                   kafka.TCP(cfg.Brokers...),
		Topic:                  TopicRawEvents,
		Balancer:               &kafka.Hash{},
		BatchTimeout:           cfg.ProducerBatchTimeout,
		RequiredAcks:           kafka.RequireOne,
		Compression:            kafka.Snappy,
		AllowAutoTopicCreation: true,
		Async:                  false,
	}
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			return w.Close()
		},
	})

	return &EventPublisher{
		writer: w,
		logger: logger,
	}
}

func (p *EventPublisher) Publish(ctx context.Context, e *entities.Event) error {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = p.logger
	}
	if e == nil {
		return nil
	}
	msg := EventMessage{Event: *e, EventType: string(e.EventType)}

	payload, err := json.Marshal(msg)
	if err != nil {
		log.Errorf("error marshalling event: %v", err)
		return &entities.DomainError{
			Message: "Failed to marshal event",
			Err:     err,
		}
	}
	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(e.DecideID),
		Value: payload,
	})
}
func (p *EventPublisher) Close() error { return p.writer.Close() }
