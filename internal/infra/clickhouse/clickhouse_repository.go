package clickhouse

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/google/uuid"

	"backend/internal/domain/entities"
	"backend/internal/infra/logger"
)

type ClickHouseRepository struct {
	conn   driver.Conn
	logger *logger.Logger
}

func NewClickHouseRepository(conn driver.Conn, logger *logger.Logger) *ClickHouseRepository {
	repository := &ClickHouseRepository{
		conn:   conn,
		logger: logger,
	}

	return repository
}

func (r *ClickHouseRepository) InsertBatch(ctx context.Context, events []entities.Event) error {
	batch, err := r.conn.PrepareBatch(ctx, "INSERT INTO events (timestamp, event_uuid, event_type, event_name, decide_id, experiment_id, variant_name, user_id, properties, attributed, created_at)")
	if err != nil {
		r.logger.Errorf("failed to prepare batch: %v", err)
		return &entities.DomainError{
			Message: "failed to prepare batch",
			Err:     err,
		}
	}

	for _, event := range events {

		r.logger.Infof("Inserting event: %s, Props: %+v", event.Name, event.Properties)
		stringProps := make(map[string]string)
		for k, v := range event.Properties {
			stringProps[k] = fmt.Sprintf("%v", v)
		}
		err = batch.Append(
			event.Timestamp, event.EventUUID, string(event.EventType),
			event.Name,
			event.DecideID, event.ExperimentID, event.VariantName,
			event.UserID, stringProps,
			event.Attributed, event.CreatedAt,
		)
		if err != nil {
			r.logger.Errorf("Insert event error: %v", err)
			return &entities.DomainError{
				Message: "Insert event error",
				Err:     err,
			}
		}

	}
	err = batch.Send()
	if err != nil {
		r.logger.Errorf("Insert batch error: %v", err)
		return &entities.DomainError{
			Message: "Insert batch error",
			Err:     err,
		}
	}
	return nil
}

func (r *ClickHouseRepository) GetMetricRatio(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (
	overall map[string]float64,
	timeseries []entities.TimeSeriesPoint,
	segmented map[string]map[string]float64,
	err error,
) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	overall = make(map[string]float64)
	timeseries = make([]entities.TimeSeriesPoint, 0)
	segmented = make(map[string]map[string]float64)

	attrClause := ""
	if metric.RequiresAttribution {
		attrClause = " AND attributed = true"
	}
	if segment == "" {
		queryOverall := fmt.Sprintf(`
			SELECT
				variant_name,
				countIf(has(events, '%s') AND has(events, '%s')) as numerator,
				countIf(has(events, '%s')) as denominator
			FROM (
				SELECT
					decide_id,
					variant_name,
					groupArray(event_type) AS events
				FROM abtesting.events
				WHERE experiment_id = ? 
				  AND timestamp BETWEEN ? AND ? %s
				GROUP BY decide_id, variant_name
			)
			GROUP BY variant_name
		`, metric.NumeratorEvent, metric.DenominatorEvent, metric.DenominatorEvent, attrClause)
		cleanMsg := strings.Join(strings.Fields(queryOverall), " ")
		rows1, err := r.conn.Query(ctx, cleanMsg, experimentID, start, end)
		if err != nil {
			log.Errorf("Overall ratio error: %v", err)
			return nil, nil, nil, &entities.DomainError{
				Message: "Overall ratio error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows1.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows1.Next() {
			var variant string
			var num, den uint64
			if err := rows1.Scan(&variant, &num, &den); err != nil {
				log.Errorf("Get variant error: %v", err)
				return nil, nil, nil, &entities.DomainError{
					Message: "Get variant error",
					Err:     err,
				}
			}
			if variant == "" {
				variant = "unknown"
			}
			if den > 0 {
				overall[variant] = float64(num) / float64(den)
			} else {
				overall[variant] = 0
			}
		}

		queryTS := fmt.Sprintf(`
			SELECT
				time_bucket,
				variant_name,
				countIf(has(events, '%s') AND has(events, '%s')) as numerator,
				countIf(has(events, '%s')) as denominator
			FROM (
				SELECT
					toStartOfInterval(minIf(timestamp, event_type = '%s'), INTERVAL %d %s) as time_bucket,
					decide_id,
					variant_name,
					groupArray(event_type) AS events
				FROM abtesting.events
				WHERE experiment_id = ? 
				  AND timestamp BETWEEN ? AND ? %s
				GROUP BY decide_id, variant_name
			)
			GROUP BY time_bucket, variant_name
			ORDER BY time_bucket, variant_name
		`, metric.NumeratorEvent, metric.DenominatorEvent, metric.DenominatorEvent, metric.DenominatorEvent, intervalValue, interval, attrClause)
		cleanMsg = strings.Join(strings.Fields(queryTS), " ")
		rows3, err := r.conn.Query(ctx, cleanMsg, experimentID, start, end)
		if err != nil {
			log.Errorf("TimeSeries ratio error: %v", err)
			return nil, nil, nil, &entities.DomainError{
				Message: "TimeSeries ratio error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows3.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows3.Next() {
			var pt entities.TimeSeriesPoint
			var num, den uint64

			if err := rows3.Scan(&pt.Timestamp, &pt.Variant, &num, &den); err != nil {
				log.Errorf("TimeSeries ratio error: %v", err)
				return nil, nil, nil, &entities.DomainError{
					Message: "TimeSeries ratio error",
					Err:     err,
				}
			}

			if pt.Variant == "" {
				pt.Variant = "unknown"
			}

			if den > 0 {
				pt.Value = float64(num) / float64(den)
			} else {
				pt.Value = 0
			}
			timeseries = append(timeseries, pt)
		}

	} else if segment != "" {
		querySegmented := fmt.Sprintf(`
				SELECT
					variant_name,
					segment_value,
					countIf(has(events, '%s') AND has(events, '%s')) as numerator,
					countIf(has(events, '%s')) as denominator
				FROM (
					SELECT
						decide_id,
						variant_name,
						anyIf(properties['%s'], properties['%s'] != '') as segment_value,
						groupArray(event_type) AS events
					FROM abtesting.events
					WHERE experiment_id = ? 
					  AND timestamp BETWEEN ? AND ? %s
					GROUP BY decide_id, variant_name
				)
				WHERE segment_value != ''
				GROUP BY variant_name, segment_value
			`, metric.NumeratorEvent, metric.DenominatorEvent, metric.DenominatorEvent, segment, segment, attrClause)
		cleanMsg := strings.Join(strings.Fields(querySegmented), " ")
		rows2, err := r.conn.Query(ctx, cleanMsg, experimentID, start, end)
		if err != nil {
			log.Errorf("Segmented ratio error: %v", err)
			return nil, nil, nil, &entities.DomainError{
				Message: "Segmented ratio error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows2.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows2.Next() {
			var variant, segVal string
			var num, den uint64
			if err := rows2.Scan(&variant, &segVal, &num, &den); err != nil {
				log.Errorf("Segmented ratio error: %v", err)
				return nil, nil, nil, &entities.DomainError{
					Message: "Segmented ratio error",
					Err:     err,
				}
			}
			if variant == "" {
				variant = "unknown"
			}
			if segmented[segVal] == nil {
				segmented[segVal] = make(map[string]float64)
			}
			if den > 0 {
				segmented[segVal][variant] = float64(num) / float64(den)
			} else {
				segmented[segVal][variant] = 0
			}
		}
	}

	return overall, timeseries, segmented, nil
}

func (r *ClickHouseRepository) GetMetricCount(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (
	overall map[string]int64,
	timeseries []entities.TimeSeriesPoint,
	segmented map[string]map[string]int64,
	err error,
) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}

	overall = make(map[string]int64)
	timeseries = make([]entities.TimeSeriesPoint, 0)
	segmented = make(map[string]map[string]int64)

	attrClause := ""
	if metric.RequiresAttribution {
		attrClause = " AND attributed = true"
	}
	if segment == "" {
		query := fmt.Sprintf(`
		SELECT
			variant_name,
			count() as event_count
		FROM abtesting.events
		WHERE experiment_id = ?
		  AND event_type = ?
		  AND timestamp BETWEEN ? AND ? %s
		GROUP BY variant_name
		  `, attrClause)
		rows, err := r.conn.Query(ctx, query, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("failed to get metric count for experiment %s: %v", experimentID, err)
			return nil, nil, nil, &entities.DomainError{
				Message: "Get metric count error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows.Next() {
			var variant string
			var count uint64
			if err := rows.Scan(&variant, &count); err != nil {
				log.Errorf("failed to get metric count for experiment %s: %v", experimentID, err)
				return nil, nil, nil, &entities.DomainError{
					Message: "Get metric count error",
					Err:     err,
				}
			}
			if variant == "" {
				variant = "unknown"
			}
			//nolint:gosec
			overall[variant] = int64(count)
		}
		queryTS := fmt.Sprintf(`
		SELECT
		    toStartOfInterval(timestamp, INTERVAL %d %s) as time_bucket,
			variant_name,
			count() as event_count
		FROM abtesting.events
		WHERE experiment_id = ?
		  AND event_type = ?
		  AND timestamp BETWEEN ? AND ? %s
		GROUP BY time_bucket,variant_name
		ORDER BY time_bucket, variant_name
		`, intervalValue, interval, attrClause)
		cleanMsg := strings.Join(strings.Fields(queryTS), " ")
		rows3, err := r.conn.Query(ctx, cleanMsg, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("TimeSeries ratio error: %v", err)
			return nil, nil, nil, &entities.DomainError{
				Message: "Get metric count error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows3.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows3.Next() {
			var pt entities.TimeSeriesPoint
			var count uint64

			if err := rows3.Scan(&pt.Timestamp, &pt.Variant, &count); err != nil {
				log.Errorf("TimeSeries ratio error: %v", err)
				return nil, nil, nil, &entities.DomainError{
					Message: "Get metric count error",
					Err:     err,
				}
			}
			if pt.Variant == "" {
				pt.Variant = "unknown"
			}
			//nolint:gosec
			pt.Value = float64(int64(count))
			timeseries = append(timeseries, pt)
		}
	} else if segment != "" {
		query := fmt.Sprintf(`
				SELECT
				   properties['%s'] as segment_value,
					variant_name,
					count() as event_count
				FROM abtesting.events
				WHERE experiment_id = ?
				  AND event_type = ?
				  AND timestamp BETWEEN ? AND ? %s
				AND properties['%s']  != ''
				GROUP BY variant_name, segment_value
				  `, segment, attrClause, segment)
		cleanMsg := strings.Join(strings.Fields(query), " ")
		rows, err := r.conn.Query(ctx, cleanMsg, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("failed to get metric count for experiment %s: %v", experimentID, err)
			return nil, nil, nil, &entities.DomainError{
				Message: "Get metric count error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows.Next() {
			var variant, segVal string
			var count uint64
			if err := rows.Scan(&segVal, &variant, &count); err != nil {
				log.Errorf("failed to get metric count for experiment %s: %v", experimentID, err)
				return nil, nil, nil, &entities.DomainError{
					Message: "Get metric count error",
					Err:     err,
				}
			}
			if variant == "" {
				variant = "unknown"
			}
			if segmented[segVal] == nil {
				segmented[segVal] = make(map[string]int64)
			}
			//nolint:gosec
			segmented[segVal][variant] = int64(count)
		}
	}
	return overall, timeseries, segmented, nil
}

func (r *ClickHouseRepository) GetMetricAverage(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (
	overall map[string]float64,
	timeseries []entities.TimeSeriesPoint,
	segmented map[string]map[string]float64,
	err error,
) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	overall = make(map[string]float64)
	timeseries = make([]entities.TimeSeriesPoint, 0)
	segmented = make(map[string]map[string]float64)

	attrClause := ""
	if metric.RequiresAttribution {
		attrClause = " AND attributed = true"
	}
	if segment == "" {
		query := fmt.Sprintf(`
			SELECT
				variant_name,
				ifNull(avg(toFloat64OrNull(properties['%s'])), 0) as avg_value
			FROM abtesting.events
			WHERE experiment_id = ?
		  AND event_type = ?
		  AND timestamp BETWEEN ? AND ? %s
			GROUP BY variant_name
		`, metric.ValueProperty, attrClause)
		cleanMsg := strings.Join(strings.Fields(query), " ")
		rows, err := r.conn.Query(ctx, cleanMsg, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("failed to get metric average for experiment %s: %v", experimentID, err)
			return nil, nil, nil, &entities.DomainError{
				Message: "Get metric average error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows.Next() {
			var variant string
			var avgValue float64
			if err := rows.Scan(&variant, &avgValue); err != nil {
				log.Errorf("failed to get metric average for experiment %s: %v", experimentID, err)
				return nil, nil, nil, &entities.DomainError{
					Message: "Get metric average error",
					Err:     err,
				}
			}
			overall[variant] = avgValue

		}
		query = fmt.Sprintf(`
			SELECT
				toStartOfInterval(timestamp, INTERVAL %d %s) as time_bucket,
				variant_name,
				ifNull(avg(toFloat64OrNull(properties['%s'])), 0) as avg_value
			FROM abtesting.events
			WHERE experiment_id = ?
		  AND event_type = ?
		  AND timestamp BETWEEN ? AND ? %s
			GROUP BY time_bucket,variant_name
			ORDER BY time_bucket, variant_name
		`, intervalValue, interval, metric.ValueProperty, attrClause)
		cleanMsg = strings.Join(strings.Fields(query), " ")
		rows2, err := r.conn.Query(ctx, cleanMsg, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("failed to get metric average for experiment %s: %v", experimentID, err)
			return nil, nil, nil, &entities.DomainError{
				Message: "Get metric average error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows2.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows2.Next() {
			var pt entities.TimeSeriesPoint
			if err := rows2.Scan(&pt.Timestamp, &pt.Variant, &pt.Value); err != nil {
				log.Errorf("failed to get metric average for experiment %s: %v", experimentID, err)
				return nil, nil, nil, &entities.DomainError{
					Message: "Get metric average error",
					Err:     err,
				}
			}
			if pt.Variant == "" {
				pt.Variant = "unknown"
			}
			timeseries = append(timeseries, pt)
		}
	} else if segment != "" {
		query := fmt.Sprintf(`
				SELECT
				properties['%s'] as segment_value,
				variant_name,
				ifNull(avg(toFloat64OrNull(properties['%s'])), 0) as avg_value
				FROM abtesting.events
				WHERE experiment_id = ?
				  AND event_type = ?
				  AND timestamp BETWEEN ? AND ? %s
					AND properties['%s']  != ''
				GROUP BY variant_name, segment_value
				`, segment, metric.ValueProperty, attrClause, segment)
		cleanMsg := strings.Join(strings.Fields(query), " ")
		rows, err := r.conn.Query(ctx, cleanMsg, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("failed to get metric average for experiment %s: %v", experimentID, err)
			return nil, nil, nil, &entities.DomainError{
				Message: "Get metric average error",
				Err:     err,
			}
		}
		defer func() {
			defErr := rows.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows.Next() {
			var variant, segVal string
			var avgValue float64
			if err := rows.Scan(&segVal, &variant, &avgValue); err != nil {
				log.Errorf("failed to get metric average for experiment %s: %v", experimentID, err)
				return nil, nil, nil, &entities.DomainError{
					Message: "Get metric average error",
					Err:     err,
				}
			}
			if variant == "" {
				variant = "unknown"
			}
			if segmented[segVal] == nil {
				segmented[segVal] = make(map[string]float64)
			}
			//nolint:gosec
			segmented[segVal][variant] = avgValue

		}
	}
	return overall, timeseries, segmented, nil
}

func (r *ClickHouseRepository) GetMetricValue(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (map[string]float64, []entities.TimeSeriesPoint, map[string]map[string]float64, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	switch metric.Type {
	case entities.MetricTypeCount:
		overall, timeseries, segmented, err := r.GetMetricCount(ctx, experimentID, metric, start, end, segment, interval, intervalValue)
		if err != nil {
			log.Errorf("failed to get metric counts: %v", err)
			return nil, nil, nil, err
		}
		results := make(map[string]float64)
		for k, v := range overall {
			results[k] = float64(v)
		}
		segmentedRes := make(map[string]map[string]float64)
		for k, v := range segmented {
			for k2, v2 := range v {
				segmentedRes[k][k2] = float64(v2)
			}
		}
		if segment != "" {
			return nil, nil, segmentedRes, nil
		}
		return results, timeseries, nil, nil

	case entities.MetricTypeRation:
		overall, timeseries, segmented, err := r.GetMetricRatio(ctx, experimentID, metric, start, end, segment, interval, intervalValue)
		if err != nil {
			log.Errorf("failed to get metric ratio: %v", err)
			return nil, nil, nil, err
		}
		if segment != "" {
			return nil, nil, segmented, nil
		}
		return overall, timeseries, nil, nil
	case entities.MetricAverage:
		overall, timeseries, segmented, err := r.GetMetricAverage(ctx, experimentID, metric, start, end, segment, interval, intervalValue)
		if err != nil {
			log.Errorf("failed to get metric ratio: %v", err)
			return nil, nil, nil, err
		}
		if segment != "" {
			return nil, nil, segmented, nil
		}
		return overall, timeseries, nil, nil
	case entities.MetricTypePercentile:
		overall, timeseries, segmented, err := r.GetMetricPercentile(ctx, experimentID, metric, start, end, segment, interval, intervalValue)
		if err != nil {
			log.Errorf("failed to get metric ratio: %v", err)
			return nil, nil, nil, err
		}
		if segment != "" {
			return nil, nil, segmented, nil
		}
		return overall, timeseries, nil, nil
	default:
		return nil, nil, nil, &entities.DomainError{
			Message: fmt.Sprintf("unknown metric type: %v", metric.Type),
			Err:     entities.ErrInvalidValue,
		}
	}
}

func (r *ClickHouseRepository) GetMetricPercentile(ctx context.Context, experimentID uuid.UUID, metric entities.Metric, start, end time.Time, segment, interval string, intervalValue int) (overall map[string]float64, timeseries []entities.TimeSeriesPoint, segmented map[string]map[string]float64, err error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	overall = make(map[string]float64)
	timeseries = make([]entities.TimeSeriesPoint, 0)
	segmented = make(map[string]map[string]float64)
	if metric.Percentile == 0 {
		log.Error("metric percentile must be specified")
		return nil, nil, nil, &entities.DomainError{
			Message: "metric percentile must be specified",
			Err:     entities.ErrInvalidValue,
		}
	}
	attrClause := ""
	if metric.RequiresAttribution {
		attrClause = " AND attributed = true"
	}
	if segment == "" {
		query := fmt.Sprintf(`
				SELECT
					variant_name,
					ifNull(quantile(%.2f)(toFloat64OrNull(properties['%s'])), 0) as p_value
			FROM abtesting.events
			WHERE experiment_id = ?
			  AND event_type = ?
			  AND timestamp BETWEEN ? AND ? %s
				GROUP BY variant_name
			`, metric.Percentile, metric.ValueProperty, attrClause)
		cleanMsg := strings.Join(strings.Fields(query), " ")
		rows, err := r.conn.Query(ctx, cleanMsg, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("failed to get metric percentile for experiment %s: %v", experimentID, err)
			return nil, nil, nil, &entities.DomainError{
				Message: fmt.Sprintf("failed to get metric percentile for experiment %s: %v", experimentID, err),
				Err:     err,
			}
		}
		defer func() {
			defErr := rows.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows.Next() {
			var variant string
			var avgValue float64
			if err := rows.Scan(&variant, &avgValue); err != nil {
				log.Errorf("failed to get metric percentile for experiment %s: %v", experimentID, err)
				return nil, nil, nil, &entities.DomainError{
					Message: fmt.Sprintf("failed to get metric percentile for experiment %s: %v", experimentID, err),
					Err:     err,
				}
			}
			overall[variant] = avgValue

		}
		query = fmt.Sprintf(`
				SELECT
					toStartOfInterval(timestamp, INTERVAL %d %s) as time_bucket,
					variant_name,
					ifNull(quantile(%.2f)(toFloat64OrNull(properties['%s'])), 0) as p_value
			FROM abtesting.events
			WHERE experiment_id = ?
			  AND event_type = ?
			  AND timestamp BETWEEN ? AND ? %s
				GROUP BY time_bucket,variant_name
				ORDER BY time_bucket, variant_name
			`, intervalValue, interval, metric.Percentile, metric.ValueProperty, attrClause)
		cleanMsg = strings.Join(strings.Fields(query), " ")
		rows2, err := r.conn.Query(ctx, cleanMsg, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("failed to get metric percentile for experiment %s: %v", experimentID, err)
			return nil, nil, nil, &entities.DomainError{
				Message: fmt.Sprintf("failed to get metric percentile for experiment %s: %v", experimentID, err),
				Err:     err,
			}
		}
		defer func() {
			defErr := rows2.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows2.Next() {
			var pt entities.TimeSeriesPoint
			if err := rows2.Scan(&pt.Timestamp, &pt.Variant, &pt.Value); err != nil {
				log.Errorf("failed to get metric percentile for experiment %s: %v", experimentID, err)
				return nil, nil, nil, &entities.DomainError{
					Message: fmt.Sprintf("failed to get metric percentile for experiment %s: %v", experimentID, err),
					Err:     err,
				}
			}
			if pt.Variant == "" {
				pt.Variant = "unknown"
			}
			timeseries = append(timeseries, pt)
		}
	} else if segment != "" {
		query := fmt.Sprintf(`
				SELECT
					properties['%s'] as segment_value,
					variant_name,
					ifNull(quantile(%.2f)(toFloat64OrNull(properties['%s'])), 0) as p_value
			FROM abtesting.events
			WHERE experiment_id = ?
			  AND event_type = ?
			  AND timestamp BETWEEN ? AND ? %s
					AND properties['%s']  != ''
				GROUP BY variant_name, segment_value
				`, segment, metric.Percentile, metric.ValueProperty, attrClause, segment)
		cleanMsg := strings.Join(strings.Fields(query), " ")
		rows, err := r.conn.Query(ctx, cleanMsg, experimentID, metric.NumeratorEvent, start, end)
		if err != nil {
			log.Errorf("failed to get metric percentile for experiment %s: %v", experimentID, err)
			return nil, nil, nil, &entities.DomainError{
				Message: fmt.Sprintf("failed to get metric percentile for experiment %s: %v", experimentID, err),
				Err:     err,
			}
		}
		defer func() {
			defErr := rows.Close()
			if defErr != nil {
				log.Errorf("failed to close rows: %v", defErr)
			}
		}()
		for rows.Next() {
			var variant, segVal string
			var avgValue float64
			if err := rows.Scan(&segVal, &variant, &avgValue); err != nil {
				log.Errorf("failed to get metric average for experiment %s: %v", experimentID, err)
				return nil, nil, nil, &entities.DomainError{
					Message: fmt.Sprintf("failed to get metric average for experiment %s: %v", experimentID, err),
					Err:     err,
				}
			}
			if variant == "" {
				variant = "unknown"
			}
			if segmented[segVal] == nil {
				segmented[segVal] = make(map[string]float64)
			}
			//nolint:gosec
			segmented[segVal][variant] = avgValue

		}
	}
	return overall, timeseries, segmented, nil
}

func (r *ClickHouseRepository) GetTrafficDistribution(ctx context.Context, experimentID uuid.UUID, start, end time.Time, eventType string) (map[string]int64, error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	if eventType == "" {
		eventType = "exposure"
	}
	query := `
		SELECT 
			variant_name,
			uniqExact(decide_id) as event_count
		FROM abtesting.events
		WHERE experiment_id = ?
		  AND event_type = ?
		  AND timestamp BETWEEN ? AND ?
		GROUP BY variant_name
	`
	cleanMsg := strings.Join(strings.Fields(query), " ")
	rows, err := r.conn.Query(ctx, cleanMsg, experimentID, eventType, start, end)
	if err != nil {
		log.Errorf("failed to get traffic distribution for experiment %s: %v", experimentID, err)
		return nil, &entities.DomainError{
			Message: fmt.Sprintf("failed to get traffic distribution for experiment %s: %v", experimentID, err),
			Err:     err,
		}
	}
	defer func() {
		defErr := rows.Close()
		if defErr != nil {
			log.Errorf("failed to close rows: %v", defErr)
		}
	}()

	distribution := make(map[string]int64)
	for rows.Next() {
		var variant string
		var count uint64
		if err := rows.Scan(&variant, &count); err != nil {
			log.Errorf("failed to get traffic distribution for experiment %s: %v", experimentID, err)
			return nil, &entities.DomainError{
				Message: fmt.Sprintf("failed to get traffic distribution for experiment %s: %v", experimentID, err),
				Err:     err,
			}
		}
		//nolint:gosec
		distribution[variant] = int64(count)
	}

	return distribution, rows.Err()
}

func (r *ClickHouseRepository) GetVariantStats(ctx context.Context, expID uuid.UUID, variantName string, start, end time.Time) (users, events int64, err error) {
	lg := ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = r.logger
	}
	query := `
		SELECT
			uniqExact(user_id) as unique_users,
			count() as total_events
		FROM abtesting.events
		WHERE experiment_id = ?
		  AND variant_name = ?
		  AND timestamp BETWEEN ? AND ?
		  AND attributed = true
	`
	cleanMsg := strings.Join(strings.Fields(query), " ")
	var uniqUsers, count uint64
	err = r.conn.QueryRow(ctx, cleanMsg, expID, variantName, start, end).Scan(&uniqUsers, &count)
	if err != nil {
		log.Errorf("failed to get variant stats for experiment %s: %v", expID, err)
		return 0, 0, &entities.DomainError{
			Message: fmt.Sprintf("failed to get variant stats for experiment %s: %v", expID, err),
			Err:     err,
		}
	}
	//nolint:gosec
	return int64(uniqUsers), int64(count), nil
}
