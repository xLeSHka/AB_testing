package tests

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateFeatureFlag(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "feature_flags", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)
	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user1@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)
	_ = getID(t, e, http.StatusOK, http.MethodGet, "/api/v1/users/me", nil, token, nil)
	type user struct {
		Email    string
		FullName string
		Role     string
	}

	userToken := login(t, e, "user1@gmail.com", "passworD!1")
	type feature struct {
		Key          string      `json:"key"`
		Description  string      `json:"description"`
		ValueType    string      `json:"value_type"`
		DefaultValue interface{} `json:"default_value"`
	}
	tests := []struct {
		name         string
		feature      *feature
		token        string
		expectedCode int
	}{
		{
			name: "успешное создание",
			feature: &feature{
				Key:          "key_1",
				Description:  "Key for click button color",
				ValueType:    "string",
				DefaultValue: "red",
			},
			token:        token,
			expectedCode: http.StatusCreated,
		},
		{
			name: "ключ уже существует",
			feature: &feature{
				Key:          "key_1",
				Description:  "Key for click button color",
				ValueType:    "string",
				DefaultValue: "red",
			},
			token:        token,
			expectedCode: http.StatusConflict,
		},
		{
			name: "пустой Key",
			feature: &feature{
				Key:          "",
				ValueType:    "string",
				DefaultValue: "red",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "пустой тип значения",
			feature: &feature{
				Key:          "key_1",
				DefaultValue: "red",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "пустое дефолтное значение",
			feature: &feature{
				Key:       "key_1",
				ValueType: "string",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "невалидный тип значения",
			feature: &feature{
				Key:          "key_2",
				ValueType:    "other",
				DefaultValue: "green",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "неавторизованно",
			feature: &feature{
				Key:          "key_1",
				Description:  "Key for click button color",
				ValueType:    "string",
				DefaultValue: "red",
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет прав",
			feature: &feature{
				Key:          "key_1",
				Description:  "Key for click button color",
				ValueType:    "string",
				DefaultValue: "red",
			},
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPost, "/api/v1/flags", tc.feature, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusCreated {
				var resp struct {
					ID           string      `json:"id"`
					Key          string      `json:"key"`
					Description  string      `json:"description,omitempty"`
					ValueType    string      `json:"value_type"`
					DefaultValue interface{} `json:"default_value"`
					CreatedAt    time.Time   `json:"created_at"`
					UpdatedAt    time.Time   `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.feature.ValueType, resp.ValueType)
				assert.Equal(t, tc.feature.Key, resp.Key)
				assert.Equal(t, tc.feature.Description, resp.Description)
				assert.Equal(t, tc.feature.DefaultValue, resp.DefaultValue)
			}
		})
	}
}

func TestFeatureFlagGet(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "feature_flags", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)

	createRec := doRequest(t, e, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user1@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "approver",
		"password":  "passworD!1",
	}, token, nil)
	require.Equal(t, http.StatusCreated, createRec.Code, "создание не удалось: %s", createRec.Body.String())
	var created struct {
		ID string `json:"id"`
	}
	decodeBody(t, createRec, &created)
	require.NotEmpty(t, created.ID)
	type feature struct {
		Key          string      `json:"key"`
		Description  string      `json:"description"`
		ValueType    string      `json:"value_type"`
		DefaultValue interface{} `json:"default_value"`
	}
	createRec = doRequest(t, e, http.MethodGet, "/api/v1/users/me", nil, token, nil)
	require.Equal(t, http.StatusOK, createRec.Code, "создание не удалось: %s", createRec.Body.String())

	var created2 struct {
		ID string `json:"id"`
	}
	decodeBody(t, createRec, &created2)
	require.NotEmpty(t, created2.ID)
	userToken := login(t, e, "user1@gmail.com", "passworD!1")
	createFeatureRec := doRequest(t, e, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "key_1",
		"description":   "Key for click button color",
		"value_type":    "string",
		"default_value": "red",
	}, token, nil)
	require.Equal(t, http.StatusCreated, createFeatureRec.Code, "создание не удалось: %s", createFeatureRec.Body.String())
	var createdFeature struct {
		ID string `json:"id"`
	}
	decodeBody(t, createFeatureRec, &createdFeature)
	require.NotEmpty(t, createdFeature.ID)
	createFeatureRec = doRequest(t, e, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "key_2",
		"description":   "Key for realease ai",
		"value_type":    "bool",
		"default_value": false,
	}, token, nil)
	require.Equal(t, http.StatusCreated, createFeatureRec.Code, "создание не удалось: %s", createFeatureRec.Body.String())
	var createdFeature2 struct {
		ID string `json:"id"`
	}
	decodeBody(t, createFeatureRec, &createdFeature2)
	require.NotEmpty(t, createdFeature2.ID)
	tests := []struct {
		name         string
		id           string
		feature      *feature
		token        string
		expectedCode int
	}{
		{
			name: "существующий флаг",
			id:   createdFeature.ID,
			feature: &feature{
				Key:          "key_1",
				Description:  "Key for click button color",
				ValueType:    "string",
				DefaultValue: "red",
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name:         "получение флага неавторизованно",
			id:           createdFeature.ID,
			feature:      nil,
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "несуществующий флаг",
			id:           "00000000-0000-0000-0000-000000000000",
			feature:      nil,
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name:         "неправильный id",
			id:           "00000000-0000-0000-0000",
			feature:      nil,
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name:         "нет прав",
			id:           createdFeature.ID,
			feature:      nil,
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodGet, "/api/v1/flags/"+tc.id, nil, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ID           string      `json:"id"`
					Key          string      `json:"key"`
					Description  string      `json:"description,omitempty"`
					ValueType    string      `json:"value_type"`
					DefaultValue interface{} `json:"default_value"`
					CreatedAt    time.Time   `json:"created_at"`
					UpdatedAt    time.Time   `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.feature.Key, resp.Key)
				assert.Equal(t, tc.feature.Description, resp.Description)
				assert.Equal(t, tc.feature.ValueType, resp.ValueType)
				assert.Equal(t, tc.feature.DefaultValue, resp.DefaultValue)
			}
		})
	}
	p := -1
	s := 0
	s2 := 1
	tests2 := []struct {
		name         string
		page         *int
		size         *int
		features     []feature
		token        string
		total        int64
		expectedCode int
	}{
		{
			name:  "получение списка",
			token: token,
			features: []feature{
				{
					Key:          "key_2",
					Description:  "Key for realease ai",
					ValueType:    "bool",
					DefaultValue: false,
				},
				{
					Key:          "key_1",
					Description:  "Key for click button color",
					ValueType:    "string",
					DefaultValue: "red",
				},
			},
			total:        2,
			expectedCode: http.StatusOK,
		},
		{
			name:  "получение списка с пагинацией",
			token: token,
			features: []feature{
				{
					Key:          "key_2",
					Description:  "Key for realease ai",
					ValueType:    "bool",
					DefaultValue: false,
				},
			},
			total:        2,
			size:         &s2,
			expectedCode: http.StatusOK,
		},
		{
			name:         "отрицательная страница",
			token:        token,
			features:     nil,
			page:         &p,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name:         "нулевой размер страницы",
			token:        token,
			features:     nil,
			size:         &s,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name:         "неавтаризованно",
			token:        "",
			features:     nil,
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "нет доступа",
			token:        userToken,
			features:     nil,
			expectedCode: http.StatusForbidden,
		},
	}
	for _, tc := range tests2 {
		t.Run(tc.name, func(t *testing.T) {
			query := map[string]string{}
			if tc.page != nil {
				query["page"] = strconv.Itoa(*tc.page)
			}
			if tc.size != nil {
				query["size"] = strconv.Itoa(*tc.size)
			}
			rec := doRequest(t, e, http.MethodGet, "/api/v1/flags", nil, tc.token, query)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusOK {
				var resp struct {
					Features []struct {
						ID           string      `json:"id"`
						Key          string      `json:"key"`
						Description  string      `json:"description,omitempty"`
						ValueType    string      `json:"value_type"`
						DefaultValue interface{} `json:"default_value"`
						CreatedAt    time.Time   `json:"created_at"`
						UpdatedAt    time.Time   `json:"updated_at"`
					}
					Total int64 `json:"total"`
				}
				decodeBody(t, rec, &resp)
				assert.NotNil(t, resp)
				assert.Equal(t, len(tc.features), len(resp.Features))
				assert.Equal(t, tc.total, resp.Total)
				for i, u := range resp.Features {
					assert.NotEmpty(t, u.ID)
					assert.NotEmpty(t, u.CreatedAt)
					assert.NotEmpty(t, u.UpdatedAt)
					assert.Equal(t, tc.features[i].Key, u.Key)
					assert.Equal(t, tc.features[i].Description, u.Description)
					assert.Equal(t, tc.features[i].ValueType, u.ValueType)
					assert.Equal(t, tc.features[i].DefaultValue, u.DefaultValue)
				}
			}
		})
	}
}

func TestUpdateFeatureFlag(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "feature_flags", "users")
	})
	token := loginAsAdmin(t, e, sharedCfg)

	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user1@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)

	_ = getID(t, e, http.StatusOK, http.MethodGet, "/api/v1/users/me", nil, token, nil)
	feature1 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "key_1",
		"description":   "Key for click button color",
		"value_type":    "string",
		"default_value": "red",
	}, token, nil)
	feature2 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "key_2",
		"description":   "Key for realease ai",
		"value_type":    "bool",
		"default_value": false,
	}, token, nil)
	type feature struct {
		Key          string      `json:"key"`
		Description  string      `json:"description"`
		ValueType    string      `json:"value_type"`
		DefaultValue interface{} `json:"default_value"`
	}

	userToken := login(t, e, "user1@gmail.com", "passworD!1")

	tests := []struct {
		name            string
		id              string
		feature         *feature
		expectedFeature *feature
		token           string
		expectedCode    int
	}{
		{
			name: "успешное обновление",
			id:   feature2,
			feature: &feature{
				DefaultValue: true,
			},
			expectedFeature: &feature{
				Key:          "key_2",
				Description:  "Key for realease ai",
				ValueType:    "bool",
				DefaultValue: true,
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "невалидное значение",
			id:   feature2,
			feature: &feature{
				DefaultValue: "string",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "успешное обновление 2",
			id:   feature1,
			feature: &feature{
				DefaultValue: "green",
			},
			expectedFeature: &feature{
				Key:          "key_1",
				Description:  "Key for click button color",
				ValueType:    "string",
				DefaultValue: "green",
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "неавторизованно",
			id:   feature2,
			feature: &feature{
				DefaultValue: true,
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			id:   feature2,
			feature: &feature{
				DefaultValue: true,
			},
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
		{
			name: "несуществующий флаг",
			id:   "00000000-0000-0000-0000-000000000000",
			feature: &feature{
				DefaultValue: true,
			},
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name: "невалидный id",
			id:   "00000000-0000-0000-0000",
			feature: &feature{
				DefaultValue: true,
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPatch, "/api/v1/flags/"+tc.id, tc.feature, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ID           string      `json:"id"`
					Key          string      `json:"key"`
					Description  string      `json:"description,omitempty"`
					ValueType    string      `json:"value_type"`
					DefaultValue interface{} `json:"default_value"`
					CreatedAt    time.Time   `json:"created_at"`
					UpdatedAt    time.Time   `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.expectedFeature.Key, resp.Key)
				assert.Equal(t, tc.expectedFeature.Description, resp.Description)
				assert.Equal(t, tc.expectedFeature.ValueType, resp.ValueType)
				assert.Equal(t, tc.expectedFeature.DefaultValue, resp.DefaultValue)
			}
		})
	}
}
