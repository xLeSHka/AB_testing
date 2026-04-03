package metrics

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func RegisterRoutes(e *echo.Echo, gatherer prometheus.Gatherer) {
	handler := promhttp.HandlerFor(gatherer, promhttp.HandlerOpts{
		EnableOpenMetrics: false,
		Timeout:           5 * time.Second,
	})

	e.GET("/metrics", echo.WrapHandler(handler))
}

func NewRegistry() (prometheus.Gatherer, prometheus.Registerer) {
	registry := prometheus.NewRegistry()
	factory := promauto.With(registry)
	initMetrics(factory)
	return registry, registry
}

var (
	HTTPRequestsTotal              *prometheus.CounterVec
	HTTPRequestDuration            *prometheus.HistogramVec
	HTTPRequestsInFlight           prometheus.Gauge
	KafkaPublishedTotal            *prometheus.CounterVec
	KafkaPublishDuration           *prometheus.HistogramVec
	KafkaPublishErrorsTotal        *prometheus.CounterVec
	KafkaProcessedTotal            *prometheus.CounterVec
	KafkaProcessingDuration        *prometheus.HistogramVec
	KafkaConsumerLag               *prometheus.GaugeVec
	NotificationsErrorsTotal       *prometheus.CounterVec
	EventsReceivedTotal            *prometheus.CounterVec
	EventsAcceptedTotal            *prometheus.CounterVec
	EventsDuplicatedTotal          *prometheus.CounterVec
	EventsRejectedTotal            *prometheus.CounterVec
	AttributionExposuresSet        prometheus.Counter
	AttributionPendingStored       prometheus.Counter
	AttributionPendingFlushed      prometheus.Counter
	AttributionAttributedTotal     prometheus.Counter
	AttributionPendingQueueSize    prometheus.Gauge
	ClickHouseBatchSize            prometheus.Histogram
	ClickHouseInsertDuration       prometheus.Histogram
	ClickHouseInsertErrorsTotal    prometheus.Counter
	ClickHouseInsertedTotal        prometheus.Counter
	GuardrailChecksTotal           *prometheus.CounterVec
	GuardrailTriggeredTotal        *prometheus.CounterVec
	GuardrailAutopilotActionsTotal *prometheus.CounterVec
	RampAdvancesTotal              *prometheus.CounterVec
	RampStepBacksTotal             *prometheus.CounterVec
	RampCurrentStage               *prometheus.GaugeVec
	RampCurrentTraffic             *prometheus.GaugeVec
	ExperimentMetricValue          *prometheus.GaugeVec
	ExperimentMetricLastUpdated    *prometheus.GaugeVec
	ExperimentUsersTotal           *prometheus.GaugeVec
	DQRejectedTotal                *prometheus.CounterVec
	DQDuplicatedTotal              *prometheus.CounterVec
	DQAttributedTotal              *prometheus.CounterVec
	DQPendingStoredTotal           *prometheus.CounterVec
	NotificationsSentTotal         *prometheus.CounterVec
)

func initMetrics(factory promauto.Factory) {
	HTTPRequestsTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "http",
		Name:      "requests_total",
		Help:      "Total HTTP requests by method, path and status code.",
	}, []string{"method", "path", "status"})

	HTTPRequestDuration = factory.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "exp",
		Subsystem: "http",
		Name:      "request_duration_seconds",
		Help:      "HTTP request latency by method and path.",
		Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5},
	}, []string{"method", "path"})

	HTTPRequestsInFlight = factory.NewGauge(prometheus.GaugeOpts{
		Namespace: "exp",
		Subsystem: "http",
		Name:      "requests_in_flight",
		Help:      "Current number of HTTP requests being processed.",
	})

	KafkaPublishedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "kafka",
		Name:      "published_total",
		Help:      "Total messages published to Kafka by topic.",
	}, []string{"topic"})

	KafkaPublishErrorsTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "kafka",
		Name:      "publish_errors_total",
		Help:      "Total Kafka publish errors by topic.",
	}, []string{"topic"})

	KafkaPublishDuration = factory.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "exp",
		Subsystem: "kafka",
		Name:      "publish_duration_seconds",
		Help:      "Time to publish a batch to Kafka.",
		Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25},
	}, []string{"topic"})

	KafkaProcessedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "kafka",
		Name:      "processed_total",
		Help:      "Total messages processed by consumer group.",
	}, []string{"consumer_group", "status"})
	KafkaProcessingDuration = factory.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "exp",
		Subsystem: "kafka",
		Name:      "processing_duration_seconds",
		Help:      "Time to process one Kafka message.",
		Buckets:   []float64{.0005, .001, .005, .01, .025, .05, .1, .25},
	}, []string{"consumer_group"})
	KafkaConsumerLag = factory.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "exp",
		Subsystem: "kafka",
		Name:      "consumer_lag_messages",
		Help:      "Approximate consumer lag in messages.",
	}, []string{"consumer_group", "topic"})

	EventsReceivedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "events",
		Name:      "received_total",
		Help:      "Total events received via HTTP.",
	}, []string{"event_type"})

	EventsAcceptedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "events",
		Name:      "accepted_total",
		Help:      "Events published to Kafka (passed validation).",
	}, []string{"event_type"})
	EventsDuplicatedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "events",
		Name:      "duplicated_total",
		Help:      "Events dropped as duplicates by the EventProcessor (global).",
	}, []string{"event_type"})

	EventsRejectedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "events",
		Name:      "rejected_total",
		Help:      "Events rejected at validation (global, by reason).",
	}, []string{"reason"})

	AttributionExposuresSet = factory.NewCounter(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "attribution",
		Name:      "exposures_set_total",
		Help:      "Total exposure flags written to Redis.",
	})

	AttributionPendingStored = factory.NewCounter(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "attribution",
		Name:      "pending_stored_total",
		Help:      "Events parked in Redis pending an exposure (global).",
	})

	AttributionPendingFlushed = factory.NewCounter(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "attribution",
		Name:      "pending_flushed_total",
		Help:      "Previously-pending events attributed and published after exposure arrived.",
	})

	AttributionAttributedTotal = factory.NewCounter(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "attribution",
		Name:      "attributed_total",
		Help:      "Events published to events.attributed (exposure already existed, global).",
	})

	AttributionPendingQueueSize = factory.NewGauge(prometheus.GaugeOpts{
		Namespace: "exp",
		Subsystem: "attribution",
		Name:      "pending_queue_size",
		Help:      "Approximate number of events currently waiting for exposure in Redis (global).",
	})

	ClickHouseBatchSize = factory.NewHistogram(prometheus.HistogramOpts{
		Namespace: "exp",
		Subsystem: "clickhouse",
		Name:      "batch_size_events",
		Help:      "Number of events per ClickHouse insert batch.",
		Buckets:   []float64{1, 10, 50, 100, 200, 500},
	})

	ClickHouseInsertDuration = factory.NewHistogram(prometheus.HistogramOpts{
		Namespace: "exp",
		Subsystem: "clickhouse",
		Name:      "insert_duration_seconds",
		Help:      "Time to insert one batch into ClickHouse.",
		Buckets:   []float64{.01, .025, .05, .1, .25, .5, 1, 2},
	})

	ClickHouseInsertErrorsTotal = factory.NewCounter(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "clickhouse",
		Name:      "insert_errors_total",
		Help:      "Total ClickHouse batch insert errors.",
	})

	ClickHouseInsertedTotal = factory.NewCounter(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "clickhouse",
		Name:      "inserted_events_total",
		Help:      "Total events successfully written to ClickHouse.",
	})

	GuardrailChecksTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "guardrail",
		Name:      "checks_total",
		Help:      "Total guardrail evaluations (one per guardrail per tick).",
	}, []string{"experiment_id"})

	GuardrailTriggeredTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "guardrail",
		Name:      "triggered_total",
		Help:      "Total guardrail triggers (metric exceeded threshold).",
	}, []string{"experiment_id", "action"})

	GuardrailAutopilotActionsTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "guardrail",
		Name:      "autopilot_actions_total",
		Help:      "Autopilot safety actions taken.",
	}, []string{"action"})

	RampAdvancesTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "ramp",
		Name:      "advances_total",
		Help:      "Total ramp stage advances.",
	}, []string{"experiment_id"})
	RampStepBacksTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "ramp",
		Name:      "step_backs_total",
		Help:      "Total ramp step-backs (traffic reduction triggered by guardrail).",
	}, []string{"experiment_id"})
	RampCurrentStage = factory.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "exp",
		Subsystem: "ramp",
		Name:      "current_stage",
		Help:      "Current ramp stage index per experiment.",
	}, []string{"experiment_id"})

	RampCurrentTraffic = factory.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "exp",
		Subsystem: "ramp",
		Name:      "current_traffic_percent",
		Help:      "Current traffic percentage per experiment (0.0–1.0).",
	}, []string{"experiment_id"})

	ExperimentMetricValue = factory.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "exp",
		Subsystem: "metric",
		Name:      "value",
		Help:      "Current value of a user-defined experiment metric per variant.",
	}, []string{"experiment_id", "experiment_name", "metric_id", "metric_name", "metric_type", "variant"})

	ExperimentMetricLastUpdated = factory.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "exp",
		Subsystem: "metric",
		Name:      "last_updated_timestamp_seconds",
		Help:      "Unix timestamp of the last time this metric was computed.",
	}, []string{"experiment_id", "metric_id"})

	ExperimentUsersTotal = factory.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "exp",
		Subsystem: "metric",
		Name:      "users_total",
		Help:      "Unique users exposed per variant in the current reporting window.",
	}, []string{"experiment_id", "variant"})

	DQRejectedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "dq",
		Name:      "rejected_total",
		Help:      "Rejected events per experiment and reason. experiment_id is UUID .",
	}, []string{"experiment_id", "reason"})

	DQDuplicatedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "dq",
		Name:      "duplicated_total",
		Help:      "Duplicate events per experiment. experiment_id is UUID .",
	}, []string{"experiment_id"})

	DQAttributedTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "dq",
		Name:      "attributed_total",
		Help:      "Successfully attributed events per experiment.",
	}, []string{"experiment_id"})

	DQPendingStoredTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "dq",
		Name:      "pending_stored_total",
		Help:      "Events stored in pending attribution queue per experiment.",
	}, []string{"experiment_id"})

	NotificationsSentTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "notifications",
		Name:      "sent_total",
		Help:      "Notifications dispatched by channel.",
	}, []string{"channel", "event"})

	NotificationsErrorsTotal = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: "exp",
		Subsystem: "notifications",
		Name:      "errors_total",
		Help:      "Notification delivery errors by channel.",
	}, []string{"channel"})
}
