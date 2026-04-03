package services

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"

	"backend/internal/application/query"
	"backend/internal/domain/entities"
	"backend/internal/domain/repositories"
	"backend/internal/infra/config"
	"backend/internal/infra/logger"
)

type DQService struct {
	experimentRepo repositories.ExperimentRepository
	prometheusURL  string
	logger         *logger.Logger
	httpClient     *http.Client
}

func NewDQService(
	experimentRepo repositories.ExperimentRepository,
	config *config.Config,
	log *logger.Logger,
) *DQService {
	return &DQService{
		experimentRepo: experimentRepo,
		prometheusURL:  config.PrometheusURL,
		logger:         log,
		httpClient:     &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *DQService) GetDataQuality(getDataQualityQuery *query.GetDataQualityQuery) (*query.GetDataQualityQueryResult, error) {
	lg := getDataQualityQuery.Ctx.Value("logger")
	var log *logger.Logger
	if lg != nil {
		log = lg.(*logger.Logger)
	} else {
		log = s.logger
	}
	exp, err := s.experimentRepo.GetByID(getDataQualityQuery.Ctx, getDataQualityQuery.ExperimentID)
	if err != nil {
		log.Errorf("Error getting experiment metrics: %v", err)
		return nil, fmt.Errorf("dq: get experiment: %w", err)
	}

	windowSec := int(getDataQualityQuery.End.Sub(getDataQualityQuery.Start).Seconds())
	if windowSec < 60 {
		windowSec = 60
	}
	rangeStr := fmt.Sprintf("%ds", windowSec)

	dq := &entities.DataQualityMetrics{
		ExperimentID:     getDataQualityQuery.ExperimentID,
		TimeWindow:       entities.TimeWindow{Start: getDataQualityQuery.Start, End: getDataQualityQuery.End},
		RejectionReasons: make(map[string]int64),
	}

	rejected, reasons, err := s.queryRejected(getDataQualityQuery.ExperimentID, rangeStr, getDataQualityQuery.End)
	if err != nil {
		s.logger.Warnf("DQ: query rejected: %v", err)
	}
	dq.RejectedEvents = rejected
	dq.RejectionReasons = reasons

	dups, err := s.queryScalar(
		fmt.Sprintf(`increase(exp_dq_duplicated_total{experiment_id=%q}[%s])`, getDataQualityQuery.ExperimentID, rangeStr),
		getDataQualityQuery.End,
	)
	if err != nil {
		s.logger.Warnf("DQ: query duplicates: %v", err)
	}
	dq.DuplicateEvents = int64(dups)

	attributed, err := s.queryScalar(
		fmt.Sprintf(`increase(exp_dq_attributed_total{experiment_id=%q}[%s])`, getDataQualityQuery.ExperimentID, rangeStr),
		getDataQualityQuery.End,
	)
	if err != nil {
		s.logger.Warnf("DQ: query attributed: %v", err)
	}
	pendingStored, err := s.queryScalar(
		fmt.Sprintf(`increase(exp_dq_pending_stored_total{experiment_id=%q}[%s])`, getDataQualityQuery.ExperimentID, rangeStr),
		getDataQualityQuery.End,
	)
	if err != nil {
		s.logger.Warnf("DQ: query pending: %v", err)
	}

	dq.AcceptedEvents = int64(attributed)
	dq.PendingAttribution = int64(pendingStored)

	totalProcessed := attributed + pendingStored
	if totalProcessed > 0 {
		dq.AttributionRate = attributed / totalProcessed
	}

	dq.TotalEvents = dq.AcceptedEvents + dq.RejectedEvents + dq.DuplicateEvents

	distribution, err := s.queryTrafficDistribution(getDataQualityQuery.ExperimentID.String(), getDataQualityQuery.End)
	if err != nil {
		s.logger.Warnf("DQ: query traffic distribution: %v", err)
	}
	dq.TrafficDistribution = distribution

	dq.ExpectedDistribution = buildExpectedDistribution(exp)

	chiSq := computeSRMChiSquare(distribution, dq.ExpectedDistribution, dq.AcceptedEvents)
	dq.SRMChiSquare = chiSq
	if chiSq > 0 {
		pval := approximatePValue(chiSq, float64(len(exp.Variants)-1))
		dq.SRMPValue = &pval
	}

	return &query.GetDataQualityQueryResult{
		Result: dq,
	}, nil
}

type promQueryResult struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric map[string]string `json:"metric"`
			Value  [2]interface{}    `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

func (s *DQService) queryPrometheus(query string, ts time.Time) (*promQueryResult, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("time", strconv.FormatInt(ts.Unix(), 10))
	s.logger.Infof("Query Prometheus %s on URL %s/api/v1/query", params.Encode(), s.prometheusURL)
	resp, err := s.httpClient.Get(s.prometheusURL + "/api/v1/query?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("prometheus query: %w", err)
	}
	defer func() {
		err = resp.Body.Close()
		if err != nil {
			s.logger.Warnf("DQ: close prometheus query: %v", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result promQueryResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("prometheus unmarshal: %w", err)
	}
	if result.Status != "success" {
		return nil, fmt.Errorf("prometheus returned status: %s", result.Status)
	}
	return &result, nil
}

func (s *DQService) queryScalar(query string, ts time.Time) (float64, error) {
	result, err := s.queryPrometheus(query, ts)
	if err != nil {
		s.logger.Errorf("DQ: query scalar: %v", err)
		return 0, err
	}
	if len(result.Data.Result) == 0 {
		s.logger.Warnf("DQ: no results for query %s", query)
		return 0, nil
	}
	valStr, ok := result.Data.Result[0].Value[1].(string)
	if !ok {
		s.logger.Warnf("DQ: no results for query %s", query)
		return 0, nil
	}
	return strconv.ParseFloat(valStr, 64)
}

func (s *DQService) queryRejected(expID uuid.UUID, rangeStr string, ts time.Time) (int64, map[string]int64, error) {
	query := fmt.Sprintf(
		`increase(exp_dq_rejected_total{experiment_id=%q}[%s])`,
		expID, rangeStr,
	)
	result, err := s.queryPrometheus(query, ts)
	if err != nil {
		s.logger.Warnf("DQ: query rejected: %v", err)
		return 0, nil, err
	}

	reasons := make(map[string]int64)
	var total int64
	for _, r := range result.Data.Result {
		reason := r.Metric["reason"]
		valStr, _ := r.Value[1].(string)
		val, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			return 0, nil, err
		}
		cnt := int64(val)
		reasons[reason] = cnt
		total += cnt
	}
	return total, reasons, nil
}

func (s *DQService) queryTrafficDistribution(expUUID string, ts time.Time) (map[string]float64, error) {
	totalQuery := fmt.Sprintf(
		`sum(exp_metric_users_total{experiment_id=%q})`,
		expUUID,
	)
	totalVal, err := s.queryScalar(totalQuery, ts)
	if err != nil || totalVal == 0 {
		return nil, err
	}

	perVariantQuery := fmt.Sprintf(
		`exp_metric_users_total{experiment_id=%q}`,
		expUUID,
	)
	result, err := s.queryPrometheus(perVariantQuery, ts)
	if err != nil {
		s.logger.Errorf("DQ: query rejected: %v", err)
		return nil, err
	}

	distribution := make(map[string]float64)
	for _, r := range result.Data.Result {
		variant := r.Metric["variant"]
		valStr, _ := r.Value[1].(string)
		val, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			return nil, err
		}
		distribution[variant] = val / totalVal
	}
	return distribution, nil
}

func buildExpectedDistribution(exp *entities.Experiment) map[string]float64 {
	if len(exp.Variants) == 0 {
		return nil
	}
	var totalWeight int
	for _, v := range exp.Variants {
		totalWeight += v.Weight
	}
	if totalWeight == 0 {
		return nil
	}
	dist := make(map[string]float64, len(exp.Variants))
	for _, v := range exp.Variants {
		dist[v.Name] = float64(v.Weight) / float64(totalWeight)
	}
	return dist
}

func computeSRMChiSquare(
	actual map[string]float64,
	expected map[string]float64,
	totalExposures int64,
) float64 {
	if len(expected) == 0 || totalExposures == 0 {
		return 0
	}
	chiSq := 0.0
	for variant, expectedProp := range expected {
		actualProp := actual[variant]
		observedN := actualProp * float64(totalExposures)
		expectedN := expectedProp * float64(totalExposures)
		if expectedN > 0 {
			//nolint:staticcheck
			chiSq += math.Pow(observedN-expectedN, 2) / expectedN
		}
	}
	return chiSq
}

func approximatePValue(chiSq, df float64) float64 {
	if df <= 0 {
		df = 1
	}
	x := chiSq / df
	z := math.Pow(x, 1.0/3.0) - (1.0 - 2.0/(9.0*df))
	sigma := math.Sqrt(2.0 / (9.0 * df))
	if sigma == 0 {
		return 1
	}
	zn := z / sigma
	return 1.0 - normalCDF(zn)
}

func normalCDF(z float64) float64 {
	return 0.5 * math.Erfc(-z/math.Sqrt2)
}
