package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/fx"

	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
	"backend/internal/infra/metrics"
)

const consumerGroupEventProcessor = "event-processor-group"

type EventProccessor struct {
	reader           *kafka.Reader
	attributedWriter *kafka.Writer

	deduplicateRepository repositories.DeduplicateRepository
	attributionRepository repositories.AttributionRepository
	cacheRepository       repositories.CacheRepository
	logger                *logger.Logger
}

func NewEventProcessor(
	cfg *config.Config,
	logger *logger.Logger,
	deduplicateRepository repositories.DeduplicateRepository,
	attributionRepository repositories.AttributionRepository,
	cacheRepository repositories.CacheRepository, lc fx.Lifecycle,
) *EventProccessor {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        consumerGroupEventProcessor,
		Topic:          TopicRawEvents,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
		StartOffset:    kafka.FirstOffset,
	})

	writer := &kafka.Writer{
		Addr:                   kafka.TCP(cfg.Brokers...),
		Topic:                  TopicAttributedEvents,
		Balancer:               &kafka.Hash{},
		BatchTimeout:           cfg.ProducerBatchTimeout,
		RequiredAcks:           kafka.RequireOne,
		Compression:            kafka.Snappy,
		AllowAutoTopicCreation: false,
		Async:                  false,
	}
	ep := &EventProccessor{
		reader:                reader,
		attributedWriter:      writer,
		deduplicateRepository: deduplicateRepository,
		attributionRepository: attributionRepository,
		cacheRepository:       cacheRepository,
		logger:                logger,
	}
	ctxWithCancel, cancel := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if cfg.IsEvent {
				go ep.Run(ctxWithCancel)
			} else if cfg.IsTest {
				go ep.Run(ctxWithCancel)
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			cancel()
			return ep.Close()
		},
	})
	return ep
}

func (p *EventProccessor) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			m, err := p.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				p.logger.Errorf("kafka event processor fetch error: %v", err)
				metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "error").Inc()
				select {
				case <-time.After(3 * time.Second):
				case <-ctx.Done():
					return
				}
				continue
			}
			metrics.KafkaConsumerLag.WithLabelValues(consumerGroupEventProcessor, TopicRawEvents).Set(float64(m.HighWaterMark - m.Offset - 1))
			start := time.Now()
			if err := p.process(ctx, m); err != nil {
				p.logger.Errorf("kafka event processor process error: %v", err)
				metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "error").Inc()
				continue
			}
			elapsed := time.Since(start).Seconds()
			metrics.KafkaProcessingDuration.WithLabelValues(consumerGroupClickHouseWriter).Observe(elapsed)
			if err := p.reader.CommitMessages(ctx, m); err != nil {
				p.logger.Errorf("kafka event processor commit error: %v", err)
			}
		}
	}
}

func (p *EventProccessor) process(ctx context.Context, m kafka.Message) error {
	var msg EventMessage
	if err := json.Unmarshal(m.Value, &msg); err != nil {
		metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "skipping").Inc()
		p.logger.Errorf("kafka event processor unmarshal error: %v", err)
		return err
	}
	event := &msg.Event
	metrics.EventsReceivedTotal.WithLabelValues(string(event.EventType)).Inc()
	experimentID := event.ExperimentID.String()
	dups, err := p.deduplicateRepository.Deduplicate(ctx, []*entities.Event{event})
	if err != nil {
		p.logger.Errorf("kafka event processor deduplicate error: %v", err)
		metrics.DQRejectedTotal.WithLabelValues(experimentID, "failed_deduplicate").Inc()
		return err
	}
	if dups[event.DecideID] {
		metrics.EventsDuplicatedTotal.WithLabelValues(string(event.EventType)).Inc()
		metrics.DQDuplicatedTotal.WithLabelValues(experimentID).Inc()
		metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "skipped").Inc()
		return nil
	}

	if event.EventType == entities.EventTypeExposure {
		if err := p.attributionRepository.SetExposure(ctx, event.DecideID, 7*24*time.Hour); err != nil {
			p.logger.Errorf("kafka event processor attribution error: %v", err)
			metrics.DQRejectedTotal.WithLabelValues(experimentID, "failed_set_exposure").Inc()
			return err
		}
		event.Attributed = true
		metrics.AttributionExposuresSet.Inc()
		metrics.DQAttributedTotal.WithLabelValues(experimentID).Inc()
		if err := p.publishAttributed(ctx, event); err != nil {
			p.logger.Errorf("kafka event processor publish attributed error: %v", err)

			return err
		}
		metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "ok").Inc()
		metrics.EventsAcceptedTotal.WithLabelValues(string(event.EventType)).Inc()
		return p.flushPending(ctx, event.DecideID, experimentID)
	}
	eventType, err := p.cacheRepository.GetEventType(ctx, string(event.EventType))
	if err != nil {
		metrics.EventsRejectedTotal.WithLabelValues(string(event.EventType)).Inc()
		metrics.DQRejectedTotal.WithLabelValues(experimentID, string(event.EventType)).Inc()
		metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "skipped").Inc()
		p.logger.Errorf("kafka event processor cache error: %v", err)
		return err
	}
	if !eventType.RequiresExposure {
		event.Attributed = true
		metrics.AttributionAttributedTotal.Inc()
		metrics.DQAttributedTotal.WithLabelValues(experimentID).Inc()
		metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "ok").Inc()
		metrics.EventsAcceptedTotal.WithLabelValues(string(event.EventType)).Inc()
		return p.publishAttributed(ctx, event)
	}
	hasExposure, err := p.attributionRepository.HasExposure(ctx, event.DecideID)
	if err != nil {
		p.logger.Errorf("kafka event processor attribution error: %v", err)
		metrics.DQRejectedTotal.WithLabelValues(experimentID, "failed_get_exposure").Inc()
		return err
	}
	if hasExposure {
		event.Attributed = true
		metrics.AttributionAttributedTotal.Inc()
		metrics.DQAttributedTotal.WithLabelValues(experimentID).Inc()
		metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "ok").Inc()
		metrics.EventsAcceptedTotal.WithLabelValues(string(event.EventType)).Inc()
		return p.publishAttributed(ctx, event)
	}
	metrics.AttributionPendingStored.Inc()
	metrics.AttributionPendingQueueSize.Inc()
	metrics.DQPendingStoredTotal.WithLabelValues(experimentID).Inc()
	metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupEventProcessor, "ok").Inc()
	metrics.EventsAcceptedTotal.WithLabelValues(string(event.EventType)).Inc()
	return p.attributionRepository.StorePendingEvent(ctx, event)
}

func (p *EventProccessor) flushPending(ctx context.Context, decide, experimentID string) error {
	pending, err := p.attributionRepository.GetPendingEvents(ctx, decide)
	if err != nil {
		p.logger.Errorf("kafka event flush processor attribution error: %v", err)
		metrics.DQRejectedTotal.WithLabelValues(experimentID, "failed_pending").Inc()
		return err
	}
	if len(pending) == 0 {
		return nil
	}

	msgs := make([]kafka.Message, 0, len(pending))
	for _, event := range pending {
		if event == nil {
			p.logger.Errorf("kafka event processor nil event")
			continue
		}
		event.Attributed = true
		metrics.DQRejectedTotal.WithLabelValues(experimentID, "failed_write_message").Inc()

		payload, err := json.Marshal(EventMessage{Event: *event})
		if err != nil {
			p.logger.Errorf("kafka event processor marshal error: %v", err)
			continue
		}
		msgs = append(msgs, kafka.Message{
			Value: payload,
			Key:   []byte(event.DecideID),
		})
	}
	start := time.Now()
	if err := p.attributedWriter.WriteMessages(ctx, msgs...); err != nil {
		metrics.KafkaPublishErrorsTotal.WithLabelValues(TopicAttributedEvents).Add(float64(len(msgs)))
		metrics.DQRejectedTotal.WithLabelValues(experimentID, "failed_write_message").Inc()
		p.logger.Errorf("kafka event processor attributed write error: %v", err)
		return err
	}
	flushed := float64(len(msgs))
	metrics.KafkaPublishedTotal.WithLabelValues(TopicAttributedEvents).Add(flushed)
	metrics.KafkaPublishDuration.WithLabelValues(TopicAttributedEvents).Observe(time.Since(start).Seconds())
	metrics.AttributionPendingFlushed.Add(flushed)
	metrics.AttributionPendingQueueSize.Sub(flushed)
	metrics.DQAttributedTotal.WithLabelValues(experimentID).Add(flushed)

	return p.attributionRepository.DeletePendingEvents(ctx, decide)
}

func (p *EventProccessor) publishAttributed(ctx context.Context, event *entities.Event) error {
	if event == nil {
		return nil
	}
	payload, err := json.Marshal(EventMessage{Event: *event})
	if err != nil {
		p.logger.Errorf("kafka publish event processor marshal error: %v", err)
		metrics.DQRejectedTotal.WithLabelValues(event.ExperimentID.String(), "failed_marshal_event").Inc()
		return err
	}
	start := time.Now()
	if err := p.attributedWriter.WriteMessages(ctx, kafka.Message{
		Value: payload,
		Key:   []byte(event.DecideID),
	}); err != nil {
		metrics.KafkaPublishErrorsTotal.WithLabelValues(TopicAttributedEvents).Inc()
		metrics.DQRejectedTotal.WithLabelValues(event.ExperimentID.String(), "failed_write_message").Inc()
		p.logger.Errorf("kafka publish event processor attributed write error: %v", err)
		return err
	}
	metrics.KafkaPublishedTotal.WithLabelValues(TopicAttributedEvents).Inc()
	metrics.KafkaPublishDuration.WithLabelValues(TopicAttributedEvents).Observe(time.Since(start).Seconds())
	return nil
}

func (p *EventProccessor) Close() error {
	err := p.attributedWriter.Close()
	if err != nil {
		return err
	}
	return p.reader.Close()
}
