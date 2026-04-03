package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGuardrail(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg,
			"guardrails", "metrics", "experiments", "feature_flags",
			"experimenter_allowed_approvers", "experimenter_approval_group",
			"targeting_fields", "users",
		)
	})

	token := loginAsAdmin(t, e, sharedCfg)
	approverID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "approver1@test.com",
		"full_name": "Approver One",
		"role":      "approver",
		"direction": "below",
		"password":  "passworD!1",
	}, token, nil)
	approverToken := login(t, e, "approver1@test.com", "passworD!1")
	_ = approverID
	expUserID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "exp_gr@test.com",
		"full_name": "Experimenter GR",
		"role":      "experimenter",
		"direction": "below",
		"password":  "passworD!1",
	}, token, nil)

	viewerToken := func() string {
		getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
			"email":     "viewer_gr@test.com",
			"full_name": "Viewer GR",
			"role":      "viewer",
			"direction": "below",
			"password":  "passworD!1",
		}, token, nil)
		return login(t, e, "viewer_gr@test.com", "passworD!1")
	}()

	expToken := login(t, e, "exp_gr@test.com", "passworD!1")

	getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id":    expUserID,
		"approval_threshold": 1,
	}, token, nil)

	getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key": "flag_gr", "description": "gr flag", "value_type": "string", "default_value": "a",
	}, token, nil)

	experimentID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
		"flag_key": "flag_gr", "name": "guardrail exp", "audience_percent": 0.5,
		"variants": []map[string]any{
			{"name": "ctrl", "weight": 0.25, "value": "a", "is_control": true},
			{"name": "v1", "weight": 0.25, "value": "b", "is_control": false},
		},
	}, expToken, nil)

	metricID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
		"name":                 "metric_gr_count",
		"metric_type":          "count",
		"requires_attribution": false,
	}, expToken, nil)

	var guardrailID string

	t.Run("успешное создание", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/guardrails", map[string]any{
			"metric_id":      metricID,
			"threshold":      0.05,
			"window_seconds": 3600,
			"direction":      "below",
			"action":         "pause",
		}, expToken, nil)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			ID     string  `json:"id"`
			Action string  `json:"action"`
			Thr    float64 `json:"threshold"`
		}
		decodeBody(t, rec, &resp)
		assert.NotEmpty(t, resp.ID)
		assert.Equal(t, "pause", resp.Action)
		guardrailID = resp.ID
	})

	t.Run("невалидный action", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/guardrails", map[string]any{
			"metric_id":      metricID,
			"threshold":      0.05,
			"window_seconds": 3600,
			"action":         "explode",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("несуществующий эксперимент", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/00000000-0000-0000-0000-000000000000/guardrails", map[string]any{
			"metric_id":      metricID,
			"threshold":      0.1,
			"direction":      "above",
			"window_seconds": 600,
			"action":         "rollback",
		}, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/guardrails", map[string]any{
			"metric_id":      metricID,
			"threshold":      0.1,
			"window_seconds": 600,
			"action":         "pause",
		}, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/guardrails", map[string]any{
			"metric_id":      metricID,
			"threshold":      0.1,
			"window_seconds": 600,
			"action":         "pause",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	require.NotEmpty(t, guardrailID, "guardrailID must be set for further tests")

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/guardrails/"+guardrailID, nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			ID     string `json:"id"`
			Action string `json:"action"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, guardrailID, resp.ID)
	})

	t.Run("несуществующий", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/guardrails/00000000-0000-0000-0000-000000000000", nil, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("невалидный id", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/guardrails/not-valid", nil, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/guardrails/"+guardrailID, nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/guardrails/"+guardrailID, nil, approverToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/guardrails", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Guardrails []struct {
				ID string `json:"id"`
			} `json:"guardrails"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, 1, len(resp.Guardrails))
	})
	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/guardrails", nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/guardrails", nil, approverToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})
	t.Run("успешное обновление", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/guardrails/"+guardrailID, map[string]any{
			"metric_id":      metricID,
			"threshold":      0.1,
			"window_seconds": 7200,
			"direction":      "above",
			"action":         "rollback",
		}, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Action string  `json:"action"`
			Thr    float64 `json:"threshold"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "rollback", resp.Action)
	})

	t.Run("невалидный action", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/guardrails/"+guardrailID, map[string]any{
			"metric_id":      metricID,
			"threshold":      0.1,
			"window_seconds": 7200,
			"action":         "bad_action",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("несуществующий", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/guardrails/00000000-0000-0000-0000-000000000000", map[string]any{
			"metric_id":      metricID,
			"threshold":      0.1,
			"window_seconds": 3600,
			"direction":      "above",
			"action":         "pause",
		}, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/guardrails/"+guardrailID, map[string]any{
			"metric_id":      metricID,
			"threshold":      0.1,
			"window_seconds": 3600,
			"action":         "pause",
		}, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/guardrails/"+guardrailID, map[string]any{
			"metric_id":      metricID,
			"threshold":      0.1,
			"window_seconds": 3600,
			"action":         "pause",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
}
