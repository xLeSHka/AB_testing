package tests

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"

	config2 "backend/internal/infra/config"
)

//nolint:unparam
func getID(t *testing.T, e *echo.Echo, status int, method, path string, body any, token string, query map[string]string) string {
	rec := doRequest(t, e, method, path, body, token, query)
	require.Equal(t, status, rec.Code, "создание не удалось: %s", rec.Body.String())

	var experiment struct {
		ID string `json:"id"`
	}
	decodeBody(t, rec, &experiment)
	require.NotEmpty(t, experiment.ID)
	return experiment.ID
}

//nolint:unparam
func getExperimenterID(t *testing.T, e *echo.Echo, status int, method, path string, body any, token string, query map[string]string) string {
	rec := doRequest(t, e, method, path, body, token, query)
	require.Equal(t, status, rec.Code, "создание не удалось: %s", rec.Body.String())

	var experiment struct {
		ExperimenterID string `json:"experimenter_id"`
	}
	decodeBody(t, rec, &experiment)
	require.NotEmpty(t, experiment.ExperimenterID)
	return experiment.ExperimenterID
}

func getExperimentID(t *testing.T, e *echo.Echo, status int, method, path string, body any, token string, query map[string]string) string {
	rec := doRequest(t, e, method, path, body, token, query)
	require.Equal(t, status, rec.Code, "создание не удалось: %s", rec.Body.String())

	var experiment struct {
		ExperimentID string `json:"experiment_id"`
	}
	decodeBody(t, rec, &experiment)
	require.NotEmpty(t, experiment.ExperimentID)
	return experiment.ExperimentID
}

func doRequest(
	t *testing.T,
	e *echo.Echo,
	method, path string,
	body any,
	token string,
	query map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}

	req := httptest.NewRequest(method, path, &buf)

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if len(query) > 0 {
		q := req.URL.Query()
		for k, v := range query {
			q.Add(k, v)
		}
		req.URL.RawQuery = q.Encode()
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	require.NoError(t, json.NewDecoder(rec.Body).Decode(dst),
		"не удалось декодировать тело: %s", rec.Body.String())
}

//nolint:unparam
func login(t *testing.T, e *echo.Echo, email, password string) string {
	t.Helper()

	rec := doRequest(t, e, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	}, "", nil)
	require.Equal(t, http.StatusOK, rec.Code, "логин не удался: %s", rec.Body.String())

	var resp struct {
		Token string `json:"token"`
	}
	decodeBody(t, rec, &resp)
	require.NotEmpty(t, resp.Token, "логин вернул пустой токен")

	return resp.Token
}

func loginAsAdmin(t *testing.T, e *echo.Echo, cfg *config2.Config) string {
	t.Helper()

	rec := doRequest(t, e, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    cfg.AdminEmail,
		"password": cfg.AdminPassword,
	}, "", nil)

	require.Equal(t, http.StatusOK, rec.Code, "логин не удался: %s", rec.Body.String())

	var resp struct {
		Token string `json:"token"`
	}
	decodeBody(t, rec, &resp)
	require.NotEmpty(t, resp.Token, "логин вернул пустой токен")

	return resp.Token
}

func truncateTables(t *testing.T, cfg *config2.Config, tables ...string) {
	t.Helper()

	db, err := sql.Open("postgres", cfg.DbUrl)
	require.NoError(t, err)
	defer db.Close()

	for _, table := range tables {
		_, err := db.Exec("TRUNCATE TABLE " + table + " CASCADE")
		require.NoError(t, err, "truncate %s", table)
	}
}
