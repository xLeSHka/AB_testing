package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetric(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg,
			"metrics", "experiments", "feature_flags",
			"experimenter_allowed_approvers", "experimenter_approval_group",
			"users",
		)
	})

	token := loginAsAdmin(t, e, sharedCfg)

	expUserID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "exp_mt@test.com",
		"full_name": "Experimenter MT",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)

	viewerToken := func() string {
		getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
			"email":     "viewer_mt@test.com",
			"full_name": "Viewer MT",
			"role":      "viewer",
			"password":  "passworD!1",
		}, token, nil)
		return login(t, e, "viewer_mt@test.com", "passworD!1")
	}()

	expToken := login(t, e, "exp_mt@test.com", "passworD!1")

	getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id": expUserID, "approval_threshold": 1,
	}, token, nil)

	getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key": "flag_mt", "description": "mt flag", "value_type": "string", "default_value": "a",
	}, token, nil)

	experimentID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
		"flag_key": "flag_mt", "name": "metric exp", "audience_percent": 0.5,
		"variants": []map[string]any{
			{"name": "ctrl", "weight": 0.25, "value": "a", "is_control": true},
			{"name": "v1", "weight": 0.25, "value": "b", "is_control": false},
		},
	}, expToken, nil)

	var metricID string

	t.Run("count успешно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
			"name":                 "click_count",
			"metric_type":          "count",
			"requires_attribution": false,
		}, expToken, nil)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			ID         string `json:"id"`
			MetricType string `json:"metric_type"`
		}
		decodeBody(t, rec, &resp)
		assert.NotEmpty(t, resp.ID)
		assert.Equal(t, "count", resp.MetricType)
		metricID = resp.ID
	})

	t.Run("ratio без numerator/denominator", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
			"name":        "ratio_broken",
			"metric_type": "ratio",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("average без value_property", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
			"name":        "avg_broken",
			"metric_type": "average",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("невалидный metric_type", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
			"name":        "broken_metric",
			"metric_type": "invalid_type",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("несуществующий эксперимент", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/00000000-0000-0000-0000-000000000000/metrics", map[string]any{
			"name":                 "ghost_metric",
			"metric_type":          "count",
			"requires_attribution": false,
		}, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
			"name": "hacked", "metric_type": "count",
		}, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
			"name": "ghost", "metric_type": "count",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	require.NotEmpty(t, metricID)

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/metrics/"+metricID, nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			ID string `json:"id"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, metricID, resp.ID)
	})

	t.Run("несуществующий", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/metrics/00000000-0000-0000-0000-000000000000", nil, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("невалидный id", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/metrics/not-uuid", nil, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/metrics/"+metricID, nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/metrics", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Metrics []struct {
				ID string `json:"id"`
			} `json:"metrics"`
		}
		decodeBody(t, rec, &resp)
		assert.GreaterOrEqual(t, len(resp.Metrics), 1)
	})

	t.Run("успешное обновление count", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/metrics/"+metricID, map[string]any{
			"name":                 "click_count_v2",
			"metric_type":          "count",
			"requires_attribution": false,
		}, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Name string `json:"name"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "click_count_v2", resp.Name)
	})

	t.Run("ratio без событий", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/metrics/"+metricID, map[string]any{
			"name":        "ratio_broken",
			"metric_type": "ratio",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("несуществующий", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/metrics/00000000-0000-0000-0000-000000000000", map[string]any{
			"name": "ghost", "metric_type": "count", "requires_attribution": false,
		}, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/metrics/"+metricID, map[string]any{
			"name": "hacked", "metric_type": "count",
		}, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/metrics/"+metricID, map[string]any{
			"name": "ghost", "metric_type": "count",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
}
