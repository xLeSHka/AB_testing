package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRampPlan(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg,
			"ramp_decisions", "ramp_plans",
			"experiment_decisions",
			"metrics", "guardrails",
			"experiment_versions", "experiment_variants",
			"experiments", "feature_flags",
			"experimenter_allowed_approvers", "experimenter_approval_group",
			"users",
		)
	})

	token := loginAsAdmin(t, e, sharedCfg)

	expUserID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "exp_rp@test.com",
		"full_name": "Experimenter RP",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)

	expToken := login(t, e, "exp_rp@test.com", "passworD!1")

	getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id": expUserID, "approval_threshold": 1,
	}, token, nil)

	getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key": "flag_rp", "description": "rp flag", "value_type": "string", "default_value": "a",
	}, token, nil)

	experimentID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
		"flag_key": "flag_rp", "name": "ramp plan exp", "audience_percent": 0.5,
		"variants": []map[string]any{
			{"name": "ctrl", "weight": 0.25, "value": "a", "is_control": true},
			{"name": "v1", "weight": 0.25, "value": "b", "is_control": false},
		},
	}, expToken, nil)

	metricID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
		"name": "ramp_metric", "metric_type": "count", "requires_attribution": false,
	}, expToken, nil)

	doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/status", map[string]any{"status": "in_review"}, expToken, nil)
	doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/review", map[string]any{"decision": "approved", "comment": "looks good"}, token, nil)
	doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/status", map[string]any{"status": "running"}, expToken, nil)

	rampBody := map[string]any{
		"enabled":   true,
		"metric_id": metricID,
		"stages": []map[string]any{
			{"traffic_percent": 0.5, "min_exposures": 100, "min_seconds": 3600, "gates": []float64{0.05}},
			{"traffic_percent": 0.8, "min_exposures": 500, "min_seconds": 7200, "gates": []float64{0.05}},
		},
		"safety_actions": map[string]any{
			"on_guardrail_fail": "pause",
			"on_gate_fail":      "step-back",
			"on_dq_fail":        "pause",
		},
		"data_reqs": map[string]any{
			"min_exposures_total":       int64(1000),
			"min_exposures_per_variant": int64(500),
			"min_seconds_on_stage":      3600,
		},
	}

	t.Run("успешное создание", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/ramp-plan", rampBody, expToken, nil)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			ExperimentID string `json:"experiment_id"`
			Enabled      bool   `json:"enabled"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, experimentID, resp.ExperimentID)
		assert.True(t, resp.Enabled)
	})

	t.Run("невалидный safety action", func(t *testing.T) {
		badBody := map[string]any{
			"enabled":   true,
			"metric_id": metricID,
			"stages": []map[string]any{
				{"traffic_percent": 0.1, "min_exposures": 100, "min_seconds": 3600, "gates": []float64{0.05}},
			},
			"safety_actions": map[string]any{
				"on_guardrail_fail": "explode",
				"on_gate_fail":      "pause",
				"on_dq_fail":        "pause",
			},
			"data_reqs": map[string]any{
				"min_exposures_total":       int64(1000),
				"min_exposures_per_variant": int64(500),
				"min_seconds_on_stage":      3600,
			},
		}
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/ramp-plan", badBody, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		viewerToken := func() string {
			getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
				"email":     "viewer_rp@test.com",
				"full_name": "Viewer RP",
				"role":      "viewer",
				"password":  "passworD!1",
			}, token, nil)
			return login(t, e, "viewer_rp@test.com", "passworD!1")
		}()
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/ramp-plan", rampBody, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/ramp-plan", rampBody, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/ramp-plan", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			ExperimentID string `json:"experiment_id"`
			Enabled      bool   `json:"enabled"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, experimentID, resp.ExperimentID)
	})

	t.Run("несуществующий эксперимент", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/00000000-0000-0000-0000-000000000000/ramp-plan", nil, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("невалидный id", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/not-a-uuid/ramp-plan", nil, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/ramp-plan", nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/ramp-plan/decisions", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	})

	t.Run("успешное обновление", func(t *testing.T) {
		updBody := map[string]any{
			"enabled":   true,
			"metric_id": metricID,
			"stages": []map[string]any{
				{"traffic_percent": 0.5, "min_exposures": 200, "min_seconds": 5400, "gates": []float64{0.05}},
				{"traffic_percent": 0.9, "min_exposures": 800, "min_seconds": 10800, "gates": []float64{0.05}},
			},
			"safety_actions": map[string]any{
				"on_guardrail_fail": "rollback",
				"on_gate_fail":      "pause",
				"on_dq_fail":        "rollback",
			},
			"data_reqs": map[string]any{
				"min_exposures_total":       int64(2000),
				"min_exposures_per_variant": int64(1000),
				"min_seconds_on_stage":      5400,
			},
		}
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/ramp-plan", updBody, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	})

	t.Run("пустые stages", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/ramp-plan", map[string]any{
			"enabled":   true,
			"metric_id": metricID,
			"stages":    []map[string]any{},
			"safety_actions": map[string]any{
				"on_guardrail_fail": "pause",
				"on_gate_fail":      "pause",
				"on_dq_fail":        "pause",
			},
			"data_reqs": map[string]any{
				"min_exposures_total":       int64(1000),
				"min_exposures_per_variant": int64(500),
				"min_seconds_on_stage":      3600,
			},
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/ramp-plan", rampBody, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешная пауза", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/ramp-plan/pause", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	})

	t.Run("успешное возобновление", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/ramp-plan/resume", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	})
}
