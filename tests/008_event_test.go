package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEvent(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "event_types", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)

	getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "viewer_ev@test.com",
		"full_name": "Viewer Ev",
		"role":      "viewer",
		"password":  "passworD!1",
	}, token, nil)
	viewerToken := login(t, e, "viewer_ev@test.com", "passworD!1")

	baseBody := map[string]any{
		"key":                 "event_click",
		"name":                "Click Event",
		"description":         "Fired on click",
		"requires_exposure":   true,
		"required_properties": []string{"user_id"},
		"validation_rules":    map[string]string{"user_id": "string"},
	}

	t.Run("успешное создание", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/events", baseBody, token, nil)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			Key  string `json:"key"`
			Name string `json:"name"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "event_click", resp.Key)
		assert.Equal(t, "Click Event", resp.Name)
	})

	t.Run("дубликат ключа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/events", baseBody, token, nil)
		assert.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	})

	t.Run("слишком короткий ключ", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/events", map[string]any{
			"key":                 "ev",
			"name":                "Short",
			"description":         "too short key",
			"requires_exposure":   false,
			"required_properties": []string{"x"},
			"validation_rules":    map[string]string{"x": "string"},
		}, token, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/events", baseBody, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/events", baseBody, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/events/event_click", nil, token, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Key  string `json:"key"`
			Name string `json:"name"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "event_click", resp.Key)
	})

	t.Run("несуществующий ключ", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/events/no_such_key", nil, token, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("слишком короткий ключ", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/events/ab", nil, token, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/events/event_click", nil, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешное получение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/events", nil, token, map[string]string{"isArchived": "false"})
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp []struct {
			Key string `json:"key"`
		}
		decodeBody(t, rec, &resp)
		assert.GreaterOrEqual(t, len(resp), 1)
	})

	t.Run("только архивированные", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/events", nil, token, map[string]string{"isArchived": "true"})
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	})

	t.Run("успешное обновление", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/events/event_click", map[string]any{
			"name":                "Click Event Updated",
			"description":         "Updated description",
			"requires_exposure":   false,
			"required_properties": []string{"user_id", "session_id"},
			"validation_rules":    map[string]string{"user_id": "string", "session_id": "string"},
		}, token, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Name string `json:"name"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "Click Event Updated", resp.Name)
	})
	t.Run("невалидное бади", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/events/event_click", map[string]any{
			"name":                "",
			"description":         "Ghost description",
			"requires_exposure":   false,
			"required_properties": []string{"x"},
			"validation_rules":    map[string]string{"x": "string"},
		}, token, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})
	t.Run("несуществующий ключ", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/events/no_such_key", map[string]any{
			"name":                "Ghost Update",
			"description":         "Ghost description",
			"requires_exposure":   false,
			"required_properties": []string{"x"},
			"validation_rules":    map[string]string{"x": "string"},
		}, token, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/events/event_click", map[string]any{
			"name":                "Hacked",
			"description":         "Hacked",
			"requires_exposure":   false,
			"required_properties": []string{"x"},
			"validation_rules":    map[string]string{"x": "string"},
		}, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPut, "/api/v1/events/event_click", map[string]any{
			"name":                "Ghost",
			"description":         "Ghost",
			"requires_exposure":   false,
			"required_properties": []string{"x"},
			"validation_rules":    map[string]string{"x": "string"},
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("успешная архивация", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodDelete, "/api/v1/events/event_click", nil, token, nil)
		assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	})

	t.Run("уже архивирован — повторный вызов", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodDelete, "/api/v1/events/event_click", nil, token, nil)
		// Идемпотентно или 404
		assert.True(t, rec.Code == http.StatusNoContent, rec.Body.String())
	})

	t.Run("несуществующий ключ", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodDelete, "/api/v1/events/no_such_key", nil, token, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodDelete, "/api/v1/events/event_click", nil, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})
}
