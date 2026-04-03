package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLearning(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg,
			"experiment_learnings", "metrics", "experiments", "feature_flags",
			"experimenter_allowed_approvers", "experimenter_approval_group",
			"users",
		)
	})

	token := loginAsAdmin(t, e, sharedCfg)

	expUserID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "exp_lr@test.com",
		"full_name": "Experimenter LR",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)

	expToken := login(t, e, "exp_lr@test.com", "passworD!1")

	getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id": expUserID, "approval_threshold": 1,
	}, token, nil)

	getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key": "flag_lr", "description": "lr flag", "value_type": "string", "default_value": "a",
	}, token, nil)

	experimentID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
		"flag_key": "flag_lr", "name": "learning exp", "audience_percent": 0.5,
		"variants": []map[string]any{
			{"name": "ctrl", "weight": 0.25, "value": "a", "is_control": true},
			{"name": "v1", "weight": 0.25, "value": "b", "is_control": false},
		},
	}, expToken, nil)

	metricID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+experimentID+"/metrics", map[string]any{
		"name": "learning_metric", "metric_type": "count", "requires_attribution": false,
	}, expToken, nil)

	learningBody := map[string]any{
		"hypothesis": "Красная кнопка лучше конвертит",
		"metric_id":  metricID,
		"result":     "winner",
		"action":     "rollout",
		"outcome":    "Конверсия выросла на 5%",
		"insights":   "Пользователи лучше реагируют на красный цвет",
		"reason":     "потому что",
	}

	var learningID string

	t.Run("успешное создание", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/learnings", learningBody, expToken, nil)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			ExperimentID string `json:"experiment_id"`
			Result       string `json:"result"`
			Action       string `json:"action"`
			CreatedBy    string `json:"created_by"`
			Reason       string `json:"reason"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, experimentID, resp.ExperimentID)
		assert.Equal(t, "winner", resp.Result)
		assert.Equal(t, "rollout", resp.Action)
		assert.Equal(t, expUserID, resp.CreatedBy)
		learningID = experimentID
		_ = learningID
	})

	t.Run("невалидный result", func(t *testing.T) {
		body := map[string]any{
			"hypothesis": "test hypo",
			"metric_id":  metricID,
			"result":     "invalid_result",
			"action":     "rollout",
			"outcome":    "some outcome here",
			"insights":   "some insights here",
			"reason":     "потому что",
		}
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/learnings", body, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("невалидный action", func(t *testing.T) {
		body := map[string]any{
			"hypothesis": "test hypo",
			"metric_id":  metricID,
			"result":     "winner",
			"action":     "invalid_action",
			"outcome":    "some outcome here",
			"insights":   "some insights here",
			"reason":     "потому что",
		}
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/learnings", body, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("несуществующий эксперимент", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/00000000-0000-0000-0000-000000000000/learning", learningBody, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/learnings", learningBody, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/learnings", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			ExperimentID string `json:"experiment_id"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, experimentID, resp.ExperimentID)
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/learnings", nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешный поиск", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/learnings/similar", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	})

	t.Run("невалидный лимит", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/learnings/similar", nil, expToken, map[string]string{"limit": "100"})
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("успешное обновление", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/learnings", nil, expToken, nil)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var resp struct {
			ExperimentID string `json:"experiment_id"`
		}

		decodeBody(t, rec, &resp)
		require.Equal(t, experimentID, resp.ExperimentID)

		rec2 := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/learnings", map[string]any{
			"hypothesis": "Updated hypo text here",
			"metric_id":  metricID,
			"result":     "no_effect",
			"action":     "rollback",
			"reason":     "потому что",
			"outcome":    "No significant effect found",
			"insights":   "Need more data to conclude anything",
		}, expToken, nil)
		assert.True(t, rec2.Code == http.StatusOK, rec2.Body.String())
	})

	t.Run("несуществующий learning", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/00000000-0000-0000-0000-000000000000/learnings", map[string]any{
			"hypothesis": "Updated hypo text here",
			"metric_id":  metricID,
			"result":     "winner",
			"action":     "rollout",
			"reason":     "потому что",
			"outcome":    "Some outcome",
			"insights":   "Some insights",
		}, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("невалидный id", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/not-a-uuid/learnings", map[string]any{
			"hypothesis": "Updated hypo text here",
			"metric_id":  metricID,
			"result":     "winner",
			"action":     "rollout",
			"reason":     "потому что",
			"outcome":    "Some outcome",
			"insights":   "Some insights",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/experiments/"+experimentID+"/learnings", map[string]any{
			"hypothesis": "Updated hypo text here",
			"metric_id":  metricID,
			"result":     "winner",
			"action":     "rollout",
			"reason":     "потому что",
			"outcome":    "Some outcome",
			"insights":   "Some insights",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
}
