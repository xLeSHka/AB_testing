package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotification(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "notification_rules", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)

	expUserID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "exp_nt@test.com",
		"full_name": "Experimenter NT",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)
	_ = expUserID

	expToken := login(t, e, "exp_nt@test.com", "passworD!1")

	viewerToken := func() string {
		getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
			"email":     "viewer_nt@test.com",
			"full_name": "Viewer NT",
			"role":      "viewer",
			"password":  "passworD!1",
		}, token, nil)
		return login(t, e, "viewer_nt@test.com", "passworD!1")
	}()

	notifBody := map[string]any{
		"name":        "Alert on guardrail",
		"description": "Send alert when guardrail triggers",
		"enabled":     true,
		"events":      []string{"guardrail.resolved"},
		"channels":    []string{"telegram"},
		"filters":     map[string]any{},
		"recipients":  []map[string]any{{"type": "user", "identifier": "123456"}},
		"rate_limit":  map[string]any{"max_notifications": 5, "window_seconds": 3600},
		"priority":    3,
	}

	var notifID string

	t.Run("успешное создание", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/notifications", notifBody, expToken, nil)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Enabled bool   `json:"enabled"`
		}
		decodeBody(t, rec, &resp)
		assert.NotEmpty(t, resp.ID)
		assert.Equal(t, "Alert on guardrail", resp.Name)
		notifID = resp.ID
	})

	t.Run("невалидный event", func(t *testing.T) {
		body := map[string]any{
			"name":       "bad_event",
			"enabled":    true,
			"events":     []string{"bad.event"},
			"channels":   []string{"telegram"},
			"filters":    map[string]any{},
			"recipients": []map[string]any{{"type": "user", "identifier": "123"}},
			"rate_limit": map[string]any{"max_notifications": 5, "window_seconds": 3600},
			"priority":   1,
		}
		rec := doRequest(t, e, http.MethodPost, "/api/v1/notifications", body, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("невалидный channel", func(t *testing.T) {
		body := map[string]any{
			"name":       "bad_channel",
			"enabled":    true,
			"events":     []string{"guardrail.resolved"},
			"channels":   []string{"smoke_signal"},
			"filters":    map[string]any{},
			"recipients": []map[string]any{{"type": "user", "identifier": "123"}},
			"rate_limit": map[string]any{"max_notifications": 5, "window_seconds": 3600},
			"priority":   1,
		}
		rec := doRequest(t, e, http.MethodPost, "/api/v1/notifications", body, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/notifications", notifBody, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/notifications", notifBody, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	require.NotEmpty(t, notifID)

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/notifications/"+notifID, nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			ID string `json:"id"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, notifID, resp.ID)
	})

	t.Run("несуществующий", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/notifications/00000000-0000-0000-0000-000000000000", nil, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("невалидный id", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/notifications/not-a-uuid", nil, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/notifications/"+notifID, nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/notifications", nil, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Notifications []struct {
				ID string `json:"id"`
			} `json:"notifications"`
		}
		decodeBody(t, rec, &resp)
		assert.GreaterOrEqual(t, len(resp.Notifications), 1)
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/notifications", nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	enabled := false
	t.Run("успешное обновление", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/notifications/"+notifID, map[string]any{
			"name":    "Alert Updated",
			"enabled": &enabled,
		}, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Name    string `json:"name"`
			Enabled bool   `json:"enabled"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "Alert Updated", resp.Name)
		assert.False(t, resp.Enabled)
	})

	t.Run("невалидный event при обновлении", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/notifications/"+notifID, map[string]any{
			"events": []string{"bad.event"},
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("несуществующий", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/notifications/00000000-0000-0000-0000-000000000000", map[string]any{
			"name": "ghost",
		}, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/notifications/"+notifID, map[string]any{
			"name": "hacked",
		}, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/notifications/"+notifID, map[string]any{
			"name": "ghost",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешное удаление", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodDelete, "/api/v1/notifications/"+notifID, nil, expToken, nil)
		assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	})

	t.Run("уже удалён", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodDelete, "/api/v1/notifications/"+notifID, nil, expToken, nil)
		assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec2 := doRequest(t, e, http.MethodPost, "/api/v1/notifications", notifBody, expToken, nil)
		require.Equal(t, http.StatusCreated, rec2.Code, rec2.Body.String())
		var resp struct {
			ID string `json:"id"`
		}
		decodeBody(t, rec2, &resp)

		rec := doRequest(t, e, http.MethodDelete, "/api/v1/notifications/"+resp.ID, nil, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodDelete, "/api/v1/notifications/00000000-0000-0000-0000-000000000000", nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
}
