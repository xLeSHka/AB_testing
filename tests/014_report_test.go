package tests

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestReport(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg,
			"experiments", "feature_flags",
			"experimenter_allowed_approvers", "experimenter_approval_group",
			"users",
		)
	})

	token := loginAsAdmin(t, e, sharedCfg)

	expUserID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "exp_rpt@test.com",
		"full_name": "Experimenter RPT",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)

	expToken := login(t, e, "exp_rpt@test.com", "passworD!1")

	getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id": expUserID, "approval_threshold": 1,
	}, token, nil)

	getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key": "flag_rpt", "description": "rpt flag", "value_type": "string", "default_value": "a",
	}, token, nil)

	experimentID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
		"flag_key": "flag_rpt", "name": "report exp", "audience_percent": 0.5,
		"variants": []map[string]any{
			{"name": "ctrl", "weight": 0.25, "value": "a", "is_control": true},
			{"name": "v1", "weight": 0.25, "value": "b", "is_control": false},
		},
	}, expToken, nil)

	now := time.Now().UTC()
	start := now.Add(-24 * time.Hour).Format(time.RFC3339)
	end := now.Format(time.RFC3339)
	query := map[string]string{"start": start, "end": end}

	t.Run("авторизованный запрос", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/report", map[string]any{
			"start": start, "end": end,
		}, expToken, query)
		assert.True(t, rec.Code == http.StatusOK, rec.Body.String())
	})

	t.Run("невалидные даты", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/report", nil, expToken,
			map[string]string{"start": "not-a-date", "end": "also-not-a-date"})
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("невалидный interval", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/report", nil, expToken,
			map[string]string{"start": start, "end": end, "interval": "CENTURY", "interval_value": "1"})
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("несуществующий эксперимент", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/00000000-0000-0000-0000-000000000000/report", map[string]any{
			"start": start, "end": end,
		}, expToken, query)
		assert.True(t, rec.Code == http.StatusNotFound, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/report", nil, "", query)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешный запрос", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/report-segment", map[string]any{
			"start": start, "end": end, "segment": "country",
		}, expToken,
			map[string]string{"start": start, "end": end, "segment": "platform"})
		assert.True(t, rec.Code == http.StatusOK, rec.Body.String())
	})

	t.Run("без segment", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/report-segment", nil, expToken, query)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+experimentID+"/report-segment", nil, "",
			map[string]string{"start": start, "end": end, "segment": "platform"})
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
}
