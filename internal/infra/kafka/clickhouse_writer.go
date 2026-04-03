package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/fx"

	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
	"backend/internal/infra/metrics"
)

const consumerGroupClickHouseWriter = "clickhouse-writer-group"

type ClickHouseWriter struct {
	reader               *kafka.Reader
	clickhouseRepository repositories.ClickhouseRepository
	logger               *logger.Logger

	batchSize    int
	batchTimeout time.Duration
}

func NewClickhouseWriter(
	cfg *config.Config,
	logger *logger.Logger,
	clickhouseRepository repositories.ClickhouseRepository,
	lc fx.Lifecycle,
) *ClickHouseWriter {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        consumerGroupClickHouseWriter,
		Topic:          TopicAttributedEvents,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})
	chWriter := &ClickHouseWriter{
		clickhouseRepository: clickhouseRepository,
		reader:               reader,
		logger:               logger,
		batchSize:            cfg.BatchSize,
		batchTimeout:         5 * time.Second,
	}
	ctxWithCancel, cancel := context.WithCancel(context.Background())
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if cfg.IsEvent {
				go chWriter.Run(ctxWithCancel)
			} else if cfg.IsTest {
				go chWriter.Run(ctxWithCancel)
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			cancel()
			return chWriter.Close()
		},
	})
	return chWriter
}

func (w *ClickHouseWriter) Run(ctx context.Context) {
	batch := make([]entities.Event, 0, w.batchSize)
	messages := make([]kafka.Message, 0, w.batchSize)
	timer := time.NewTimer(w.batchTimeout)
	defer timer.Stop()
	flush := func() {
		if len(batch) == 0 {
			return
		}
		batchLen := len(batch)
		start := time.Now()
		if len(messages) > 0 {
			last := messages[len(messages)-1]
			metrics.KafkaConsumerLag.WithLabelValues(
				consumerGroupClickHouseWriter, TopicAttributedEvents,
			).Set(float64(last.HighWaterMark - last.Offset - 1))
		}
		if err := w.clickhouseRepository.InsertBatch(ctx, batch); err != nil {
			w.logger.Errorf("clickhouseRepository.InsertBatch error: %v", err)
			batch = batch[:0]
			messages = messages[:0]
			metrics.ClickHouseInsertErrorsTotal.Inc()
			metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupClickHouseWriter, "error").Inc()
			return
		}
		elapsed := time.Since(start).Seconds()
		metrics.ClickHouseBatchSize.Observe(float64(batchLen))
		metrics.ClickHouseInsertDuration.Observe(elapsed)
		metrics.ClickHouseInsertedTotal.Add(float64(batchLen))
		metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupClickHouseWriter, "ok").Add(float64(batchLen))

		if err := w.reader.CommitMessages(ctx, messages...); err != nil {
			w.logger.Errorf("clickhouseRepository.CommitMessage error: %v", err)
		}
		batch = batch[:0]
		messages = messages[:0]
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(w.batchTimeout)
	}
	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case <-timer.C:
			flush()
			timer.Reset(w.batchTimeout)
		default:
			fetchCtx, cancel := context.WithTimeout(ctx, time.Second)
			m, err := w.reader.FetchMessage(fetchCtx)
			cancel()
			if err != nil {
				if errors.Is(err, context.DeadlineExceeded) {
					select {
					case <-timer.C:
						flush()
						timer.Reset(w.batchTimeout)
					default:
					}
					continue
				}
				w.logger.Warnf("FetchMessage error (retrying in 5s): %v", err)
				if ctx.Err() != nil {
					flush()
					return
				}
				select {
				case <-time.After(5 * time.Second):
				case <-ctx.Done():
					flush()
					return
				}
				continue
			}
			var msg EventMessage
			if err := json.Unmarshal(m.Value, &msg); err != nil {
				w.logger.Errorf("json.Unmarshal error: %v", err)
				metrics.KafkaProcessedTotal.WithLabelValues(consumerGroupClickHouseWriter, "skipped").Inc()
				err = w.reader.CommitMessages(fetchCtx, m)
				if err != nil {
					w.logger.Errorf("clickhouseRepository.CommitMessage 2 error: %v", err)
				}
				continue
			}

			batch = append(batch, msg.Event)
			messages = append(messages, m)
			if len(batch) >= w.batchSize {
				flush()
			}
		}
	}
}

func (w *ClickHouseWriter) Close() error {
	return w.reader.Close()
}
