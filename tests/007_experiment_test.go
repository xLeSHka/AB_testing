package tests

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTargeting(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "experimenter_allowed_approvers", "experimenter_approval_group", "targeting_fields", "experiments", "feature_flags", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)
	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user2@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "approver",
		"password":  "passworD!1",
	}, token, nil)
	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user3@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "approver",
		"password":  "passworD!1",
	}, token, nil)
	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user1@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)
	_ = getID(t, e, http.StatusOK, http.MethodGet, "/api/v1/users/me", nil, token, nil)
	userToken := login(t, e, "user1@gmail.com", "passworD!1")
	user2Token := login(t, e, "user2@gmail.com", "passworD!1")
	type targeting struct {
		Field     string `json:"field"`
		ValueType string `json:"value_type"`
	}
	tests := []struct {
		name         string
		Fields       []targeting `json:"fields"`
		token        string
		expectedCode int
	}{
		{
			name: "успешное создание",
			Fields: []targeting{
				{
					Field:     "age",
					ValueType: "number",
				},
				{
					Field:     "platform",
					ValueType: "string",
				},
				{
					Field:     "device",
					ValueType: "string",
				},
				{
					Field:     "is_control",
					ValueType: "bool",
				},
			},
			token:        userToken,
			expectedCode: http.StatusCreated,
		},
		{
			name: "поле уже существует",
			Fields: []targeting{
				{
					Field:     "age",
					ValueType: "number",
				},
			},
			token:        userToken,
			expectedCode: http.StatusConflict,
		},
		{
			name:         "пустые поля",
			Fields:       []targeting{},
			token:        userToken,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "неавторизованно",
			Fields: []targeting{
				{
					Field:     "age",
					ValueType: "number",
				},
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			Fields: []targeting{
				{
					Field:     "age",
					ValueType: "number",
				},
			},
			token:        user2Token,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/targeting", map[string]any{"fields": tc.Fields}, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusCreated {
				var resp []struct {
					Field     string `json:"field"`
					ValueType string `json:"value_type"`
				}
				decodeBody(t, rec, &resp)
				assert.Equal(t, len(tc.Fields), len(resp))
			}
		})
	}
	tests3 := []struct {
		name         string
		Fields       []targeting
		token        string
		expectedCode int
	}{
		{
			name: "успешное получение",
			Fields: []targeting{
				{
					Field:     "age",
					ValueType: "number",
				},
				{
					Field:     "platform",
					ValueType: "string",
				},
				{
					Field:     "device",
					ValueType: "string",
				},
				{
					Field:     "is_control",
					ValueType: "bool",
				},
			},
			token:        userToken,
			expectedCode: http.StatusOK,
		},
		{
			name: "неавторизованно",
			Fields: []targeting{
				{
					Field:     "age",
					ValueType: "number",
				},
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			Fields: []targeting{
				{
					Field:     "age",
					ValueType: "number",
				},
			},
			token:        user2Token,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests3 {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/targeting", nil, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusNoContent {
				var resp []struct {
					Field     string `json:"field"`
					ValueType string `json:"value_type"`
				}
				decodeBody(t, rec, &resp)
				assert.Equal(t, len(tc.Fields), len(resp))
			}
		})
	}
	tests2 := []struct {
		name         string
		Fields       []string
		token        string
		expectedCode int
	}{
		{
			name: "успешное удаление",
			Fields: []string{
				"age",
				"platform",
				"device",
				"is_control",
			},
			token:        userToken,
			expectedCode: http.StatusNoContent,
		},
		{
			name: "удаление успешно уже удалено",
			Fields: []string{
				"age",
			},
			token:        userToken,
			expectedCode: http.StatusNoContent,
		},
		{
			name:         "пустые поля",
			Fields:       []string{},
			token:        userToken,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "нет доступа",
			Fields: []string{
				"age",
			},
			token:        user2Token,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests2 {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodDelete, "/api/v1/experiments/targeting", map[string]any{"fields": tc.Fields}, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusNoContent {
				var resp interface{}
				decodeBody(t, rec, &resp)
				assert.Nil(t, resp)
			}
		})
	}
}

func TestCreateExperiment(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "experimenter_allowed_approvers", "experimenter_approval_group", "targeting_fields", "experiments", "feature_flags", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)
	user3 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user2@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "approver",
		"password":  "passworD!1",
	}, token, nil)
	user4 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user3@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "approver",
		"password":  "passworD!1",
	}, token, nil)
	user1 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user1@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)
	_ = getID(t, e, http.StatusOK, http.MethodGet, "/api/v1/users/me", nil, token, nil)
	user2Token := login(t, e, "user2@gmail.com", "passworD!1")
	type targeting struct {
		Field     string `json:"field"`
		ValueType string `json:"value_type"`
	}
	rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/targeting", map[string]any{
		"fields": []map[string]any{
			{
				"field":      "age",
				"value_type": "number",
			},
			{
				"field":      "platform",
				"value_type": "string",
			},
			{
				"field":      "device",
				"value_type": "string",
			},
		},
	}, token, nil)
	require.Equal(t, http.StatusCreated, rec.Code, "создание не удалось: %s", rec.Body.String())
	var resp []struct {
		Field     string `json:"field"`
		ValueType string `json:"value_type"`
	}
	decodeBody(t, rec, &resp)
	assert.NotEmpty(t, resp)
	userToken := login(t, e, "user1@gmail.com", "passworD!1")
	_ = getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id":    user1,
		"approval_threshold": 1,
		"approvers":          []string{user3, user4},
	}, token, nil)
	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "key_1",
		"description":   "Key for click button color",
		"value_type":    "string",
		"default_value": "red",
	}, token, nil)
	type Variant struct {
		Name      string      `json:"name"`
		Value     interface{} `json:"value"`
		Weight    float64     `json:"weight"`
		IsControl bool        `json:"is_control"`
	}
	type experiment struct {
		OwnerID           string    `json:"-"`
		FlagKey           string    `json:"flag_key"`
		Description       string    `json:"description,omitempty"`
		Name              string    `json:"name"`
		Status            string    `json:"-"`
		Layer             string    `json:"layer,omitempty"`
		LayerAllocPercent float64   `json:"layer_alloc_percent,omitempty"`
		Version           int       `json:"-"`
		Salt              string    `json:"salt,omitempty"`
		Targeting         string    `json:"targeting,omitempty"`
		AudiencePercent   float64   `json:"audience_percent"`
		Variants          []Variant `json:"variants"`
	}

	tests := []struct {
		name         string
		experiment   *experiment
		token        string
		expectedCode int
	}{
		{
			name: "успешное создание",
			experiment: &experiment{
				OwnerID:           user1,
				FlagKey:           "key_1",
				Description:       "Key for click button color",
				Name:              "experiment 1 full",
				Status:            "draft",
				Layer:             "buy_shop_ui",
				LayerAllocPercent: 0.75,
				Version:           1,
				Salt:              "experiment_salt",
				Targeting:         "age > 18 AND platform IN ['linux','android','ios','windows'] OR platform == 'macos'",
				AudiencePercent:   0.75,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.45,
						IsControl: true,
					},
					{
						Name:      "Green button color",
						Value:     "green",
						Weight:    0.2,
						IsControl: false,
					},
					{
						Name:      "Yellow button color",
						Value:     "yellow",
						Weight:    0.1,
						IsControl: false,
					},
				},
			},
			token:        userToken,
			expectedCode: http.StatusCreated,
		},
		{
			name: "успешное создание минимум",
			experiment: &experiment{
				OwnerID:           user1,
				FlagKey:           "key_1",
				Name:              "experiment 1 full",
				Status:            "draft",
				Layer:             "buy_shop_ui",
				LayerAllocPercent: 0.75,
				Version:           1,
				Salt:              "experiment_salt",
				AudiencePercent:   0.45,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.45,
						IsControl: true,
					},
				},
			},
			token:        userToken,
			expectedCode: http.StatusCreated,
		},
		{
			name: "имя варианта уже существует",
			experiment: &experiment{
				FlagKey:         "key_1",
				Name:            "experiment 1 full",
				AudiencePercent: 0.65,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.45,
						IsControl: true,
					},
					{
						Name:      "Red button color",
						Value:     "green",
						Weight:    0.2,
						IsControl: false,
					},
				},
			},
			token:        userToken,
			expectedCode: http.StatusConflict,
		},
		{
			name: "0 вариантов",
			experiment: &experiment{
				FlagKey:         "key_1",
				Name:            "experiment 1 full",
				AudiencePercent: 0.1,
				Variants:        []Variant{},
			},
			token:        userToken,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "layer без layer alloc percent",
			experiment: &experiment{
				FlagKey:         "key_1",
				Name:            "experiment 1 full",
				Layer:           "buy_shop_ui",
				AudiencePercent: 0.1,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.1,
						IsControl: true,
					},
				},
			},
			token:        userToken,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "2 контрольных варианта",
			experiment: &experiment{
				FlagKey:         "key_1",
				Name:            "experiment 1 full",
				AudiencePercent: 0.1,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.05,
						IsControl: true,
					},
					{
						Name:      "Red 2 button color",
						Value:     "red",
						Weight:    0.05,
						IsControl: true,
					},
				},
			},
			token:        userToken,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "cумма вариантов не подходит под долю аудитории",
			experiment: &experiment{
				FlagKey:         "key_1",
				Name:            "experiment 1 full",
				AudiencePercent: 0.2,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.1,
						IsControl: true,
					},
				},
			},
			token:        userToken,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "несуществующий flag key",
			experiment: &experiment{
				FlagKey:         "key_3",
				Name:            "experiment 1 full",
				AudiencePercent: 0.1,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.1,
						IsControl: true,
					},
				},
			},
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name: "неизвестное поле таргетинга",
			experiment: &experiment{
				FlagKey:         "key_3",
				Name:            "experiment 1 full",
				AudiencePercent: 0.1,
				Targeting:       "other IN ['iphone','samsung']",
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.1,
						IsControl: true,
					},
				},
			},
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name: "невалидный таргетинг",
			experiment: &experiment{
				FlagKey:         "key_3",
				Name:            "experiment 1 full",
				AudiencePercent: 0.1,
				Targeting:       "device IN ['iphone','samsung'",
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.1,
						IsControl: true,
					},
				},
			},
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name: "неавторизованно",
			experiment: &experiment{
				FlagKey:         "key_3",
				Name:            "experiment 1 full",
				AudiencePercent: 0.1,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.1,
						IsControl: true,
					},
				},
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			experiment: &experiment{
				FlagKey:         "key_3",
				Name:            "experiment 1 full",
				AudiencePercent: 0.1,
				Variants: []Variant{
					{
						Name:      "Red button color",
						Value:     "red",
						Weight:    0.1,
						IsControl: true,
					},
				},
			},
			token:        user2Token,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments", tc.experiment, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusCreated {
				var resp struct {
					ID              string    `json:"id"`
					OwnerID         string    `json:"owner_id"`
					FlagKey         string    `json:"flag_key"`
					Description     string    `json:"description,omitempty"`
					Name            string    `json:"name"`
					Status          string    `json:"status"`
					Layer           string    `json:"layer,omitempty"`
					Version         int       `json:"version"`
					Salt            string    `json:"salt,omitempty"`
					Targeting       string    `json:"targeting,omitempty"`
					AudiencePercent float64   `json:"audience_percent"`
					Variants        []Variant `json:"variants"`
					CreatedAt       time.Time `json:"created_at"`
					UpdatedAt       time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.experiment.OwnerID, resp.OwnerID)
				assert.Equal(t, tc.experiment.FlagKey, resp.FlagKey)
				assert.Equal(t, tc.experiment.Description, resp.Description)
				assert.Equal(t, tc.experiment.Name, resp.Name)
				assert.Equal(t, tc.experiment.Status, resp.Status)
				assert.Equal(t, tc.experiment.Layer, resp.Layer)
				assert.Equal(t, tc.experiment.Status, resp.Status)
				assert.Equal(t, tc.experiment.Salt, resp.Salt)
				assert.Equal(t, tc.experiment.Targeting, resp.Targeting)
				assert.Equal(t, int(tc.experiment.AudiencePercent*10000), int(resp.AudiencePercent*10000))
				for i, variant := range resp.Variants {
					assert.Equal(t, tc.experiment.Variants[i].Name, variant.Name)
					assert.Equal(t, tc.experiment.Variants[i].Value, variant.Value)
					assert.Equal(t, tc.experiment.Variants[i].IsControl, variant.IsControl)
					assert.Equal(t, int(tc.experiment.Variants[i].Weight*10000), int(variant.Weight*10000))
				}
			}
		})
	}
}

func TestGetExperiment(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "experimenter_allowed_approvers", "experimenter_approval_group", "targeting_fields", "experiments", "feature_flags", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)
	user3 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user2@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "approver",
		"password":  "passworD!1",
	}, token, nil)
	user4 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user3@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "approver",
		"password":  "passworD!1",
	}, token, nil)
	user1 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user1@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)
	_ = getID(t, e, http.StatusOK, http.MethodGet, "/api/v1/users/me", nil, token, nil)
	type targeting struct {
		Field     string `json:"field"`
		ValueType string `json:"value_type"`
	}
	rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/targeting", map[string]any{
		"fields": []map[string]any{
			{
				"field":      "age",
				"value_type": "number",
			},
			{
				"field":      "platform",
				"value_type": "string",
			},
			{
				"field":      "device",
				"value_type": "string",
			},
		},
	}, token, nil)
	require.Equal(t, http.StatusCreated, rec.Code, "создание не удалось: %s", rec.Body.String())
	var resp []struct {
		Field     string `json:"field"`
		ValueType string `json:"value_type"`
	}
	decodeBody(t, rec, &resp)
	assert.NotEmpty(t, resp)
	userToken := login(t, e, "user1@gmail.com", "passworD!1")
	_ = getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id":    user1,
		"approval_threshold": 1,
		"approvers":          []string{user3, user4},
	}, token, nil)
	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "key_1",
		"description":   "Key for click button color",
		"value_type":    "string",
		"default_value": "red",
	}, token, nil)
	experiment1 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
		"flag_key":            "key_1",
		"description":         "Key for click button color",
		"name":                "experiment 1",
		"layer":               "buy_shop_ui",
		"salt":                "experiment_1_salt",
		"layer_alloc_percent": 0.7,
		"targeting":           "age > 18 AND platform IN ['linux','android','ios','windows'] OR platform == 'macos'",
		"audience_percent":    0.75,
		"variants": []map[string]any{
			{
				"name":       "red_button_color",
				"weight":     0.35,
				"value":      "green",
				"is_control": true,
			},
			{
				"name":       "yellow_button_color",
				"weight":     0.25,
				"value":      "yellow",
				"is_control": false,
			},
			{
				"name":       "blue_button_color",
				"weight":     0.15,
				"value":      "blue",
				"is_control": false,
			},
		},
	}, userToken, nil)
	type Variant struct {
		Name      string      `json:"name"`
		Value     interface{} `json:"value"`
		Weight    float64     `json:"weight"`
		IsControl bool        `json:"is_control"`
	}
	type experiment struct {
		OwnerID           string    `json:"-"`
		FlagKey           string    `json:"flag_key"`
		Description       string    `json:"description,omitempty"`
		Name              string    `json:"name"`
		Status            string    `json:"-"`
		Layer             string    `json:"layer,omitempty"`
		LayerAllocPercent float64   `json:"layer_alloc_percent,omitempty"`
		Version           int       `json:"-"`
		Salt              string    `json:"salt,omitempty"`
		Targeting         string    `json:"targeting,omitempty"`
		AudiencePercent   float64   `json:"audience_percent"`
		Variants          []Variant `json:"variants"`
	}

	tests := []struct {
		name               string
		id                 string
		expectedExperiment *experiment
		token              string
		expectedCode       int
	}{
		{
			name: "успешное получение",
			id:   experiment1,
			expectedExperiment: &experiment{
				OwnerID:         user1,
				FlagKey:         "key_1",
				Description:     "Key for click button color",
				Name:            "experiment 1",
				Status:          "draft",
				Layer:           "buy_shop_ui",
				Version:         1,
				Salt:            "experiment_1_salt",
				Targeting:       "age > 18 AND platform IN ['linux','android','ios','windows'] OR platform == 'macos'",
				AudiencePercent: 0.75,
				Variants: []Variant{
					{
						Name:      "red_button_color",
						Value:     "green",
						Weight:    0.35,
						IsControl: true,
					},
					{
						Name:      "yellow_button_color",
						Value:     "yellow",
						Weight:    0.25,
						IsControl: false,
					},
					{
						Name:      "blue_button_color",
						Value:     "blue",
						Weight:    0.15,
						IsControl: false,
					},
				},
			},
			token:        userToken,
			expectedCode: http.StatusOK,
		},
		{
			name:               "несуществующий эксперимент",
			id:                 user3,
			expectedExperiment: nil,
			token:              userToken,
			expectedCode:       http.StatusNotFound,
		},
		{
			name:               "несуществующий эксперимент",
			id:                 "00000000-0000-0000-0000-000000000000",
			expectedExperiment: nil,
			token:              userToken,
			expectedCode:       http.StatusNotFound,
		},
		{
			name:               "невалидный айди",
			id:                 "00000000-0000-0000-0000",
			expectedExperiment: nil,
			token:              userToken,
			expectedCode:       http.StatusUnprocessableEntity,
		},
		{
			name:               "неавторизованно",
			id:                 "00000000-0000-0000-0000-000000000000",
			expectedExperiment: nil,
			token:              "",
			expectedCode:       http.StatusUnauthorized,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+tc.id, nil, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ID              string    `json:"id"`
					OwnerID         string    `json:"owner_id"`
					FlagKey         string    `json:"flag_key"`
					Description     string    `json:"description,omitempty"`
					Name            string    `json:"name"`
					Status          string    `json:"status"`
					Layer           string    `json:"layer,omitempty"`
					Version         int       `json:"version"`
					Salt            string    `json:"salt,omitempty"`
					Targeting       string    `json:"targeting,omitempty"`
					AudiencePercent float64   `json:"audience_percent"`
					Variants        []Variant `json:"variants"`
					CreatedAt       time.Time `json:"created_at"`
					UpdatedAt       time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.expectedExperiment.OwnerID, resp.OwnerID)
				assert.Equal(t, tc.expectedExperiment.FlagKey, resp.FlagKey)
				assert.Equal(t, tc.expectedExperiment.Description, resp.Description)
				assert.Equal(t, tc.expectedExperiment.Name, resp.Name)
				assert.Equal(t, tc.expectedExperiment.Status, resp.Status)
				assert.Equal(t, tc.expectedExperiment.Layer, resp.Layer)
				assert.Equal(t, tc.expectedExperiment.Status, resp.Status)
				assert.Equal(t, tc.expectedExperiment.Salt, resp.Salt)
				assert.Equal(t, tc.expectedExperiment.Targeting, resp.Targeting)
				assert.Equal(t, int(tc.expectedExperiment.AudiencePercent*10000), int(resp.AudiencePercent*10000))
				for i, variant := range resp.Variants {
					assert.Equal(t, tc.expectedExperiment.Variants[i].Name, variant.Name)
					assert.Equal(t, tc.expectedExperiment.Variants[i].Value, variant.Value)
					assert.Equal(t, tc.expectedExperiment.Variants[i].IsControl, variant.IsControl)
					assert.Equal(t, int(tc.expectedExperiment.Variants[i].Weight*10000), int(variant.Weight*10000))
				}
			}
		})
	}
	p := -1
	s := 0
	tests3 := []struct {
		name             string
		expectedVariants []experiment
		token            string
		status           string
		page             *int
		size             *int
		total            int64
		expectedCode     int
	}{
		{
			name: "успешное получение",
			expectedVariants: []experiment{
				{
					OwnerID:           user1,
					Version:           1,
					Status:            "draft",
					FlagKey:           "key_1",
					Description:       "Key for click button color",
					Name:              "experiment 1",
					Layer:             "buy_shop_ui",
					Salt:              "experiment_1_salt",
					LayerAllocPercent: 0.7,
					Targeting:         "age > 18 AND platform IN ['linux','android','ios','windows'] OR platform == 'macos'",
					AudiencePercent:   0.75,
					Variants: []Variant{
						{
							Name:      "red_button_color",
							Weight:    0.35,
							Value:     "green",
							IsControl: true,
						},
						{
							Name:      "yellow_button_color",
							Weight:    0.25,
							Value:     "yellow",
							IsControl: false,
						},
						{
							Name:      "blue_button_color",
							Weight:    0.15,
							Value:     "blue",
							IsControl: false,
						},
					},
				},
			},
			token:        userToken,
			expectedCode: http.StatusOK,
			total:        1,
		},
		{
			name:             "успешное получение",
			expectedVariants: []experiment{},
			token:            userToken,
			status:           "running",
			expectedCode:     http.StatusOK,
			total:            0,
		},
		{
			name:             "невалидный size",
			expectedVariants: nil,
			size:             &s,
			token:            userToken,
			expectedCode:     http.StatusUnprocessableEntity,
		},
		{
			name:             "невалидный page",
			expectedVariants: nil,
			page:             &p,
			token:            userToken,
			expectedCode:     http.StatusUnprocessableEntity,
		},
		{
			name:             "невалидный status",
			expectedVariants: nil,
			status:           "other",
			token:            userToken,
			expectedCode:     http.StatusUnprocessableEntity,
		},
		{
			name:             "неавторизованно",
			expectedVariants: nil,
			token:            "",
			expectedCode:     http.StatusUnauthorized,
		},
	}

	for _, tc := range tests3 {
		t.Run(tc.name, func(t *testing.T) {
			query := map[string]string{}
			if tc.size != nil {
				query["size"] = strconv.Itoa(*tc.size)
			}
			if tc.page != nil {
				query["page"] = strconv.Itoa(*tc.page)
			}
			if tc.status != "" {
				query["status"] = tc.status
			}
			rec = doRequest(t, e, http.MethodGet, "/api/v1/experiments", nil, tc.token, query)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusOK {
				var resp struct {
					Experiments []struct {
						ID              string    `json:"id"`
						OwnerID         string    `json:"owner_id"`
						FlagKey         string    `json:"flag_key"`
						Description     string    `json:"description,omitempty"`
						Name            string    `json:"name"`
						Status          string    `json:"status"`
						Layer           string    `json:"layer,omitempty"`
						Version         int       `json:"version"`
						Salt            string    `json:"salt,omitempty"`
						Targeting       string    `json:"targeting,omitempty"`
						AudiencePercent float64   `json:"audience_percent"`
						Variants        []Variant `json:"variants"`
						CreatedAt       time.Time `json:"created_at"`
						UpdatedAt       time.Time `json:"updated_at"`
					} `json:"experiments"`
					Total int64 `json:"total"`
				}
				decodeBody(t, rec, &resp)
				assert.Equal(t, len(tc.expectedVariants), len(resp.Experiments))
				for i, version := range resp.Experiments {
					assert.NotEmpty(t, version.ID)
					assert.NotEmpty(t, version.CreatedAt)
					assert.NotEmpty(t, version.UpdatedAt)
					assert.Equal(t, tc.expectedVariants[i].OwnerID, version.OwnerID)
					assert.Equal(t, tc.expectedVariants[i].FlagKey, version.FlagKey)
					assert.Equal(t, tc.expectedVariants[i].Description, version.Description)
					assert.Equal(t, tc.expectedVariants[i].Name, version.Name)
					assert.Equal(t, tc.expectedVariants[i].Status, version.Status)
					assert.Equal(t, tc.expectedVariants[i].Layer, version.Layer)
					assert.Equal(t, tc.expectedVariants[i].Status, version.Status)
					assert.Equal(t, tc.expectedVariants[i].Salt, version.Salt)
					assert.Equal(t, tc.expectedVariants[i].Targeting, version.Targeting)
					assert.Equal(t, int(tc.expectedVariants[i].AudiencePercent*10000), int(version.AudiencePercent*10000))
					for j, variant := range version.Variants {
						assert.Equal(t, tc.expectedVariants[i].Variants[j].Name, variant.Name)
						assert.Equal(t, tc.expectedVariants[i].Variants[j].Value, variant.Value)
						assert.Equal(t, tc.expectedVariants[i].Variants[j].IsControl, variant.IsControl)
						assert.Equal(t, int(tc.expectedVariants[i].Variants[j].Weight*10000), int(variant.Weight*10000))
					}
				}
			}
		})
	}
	t.Run("update for get experiment version", func(t *testing.T) {
		rec = doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experiment1, map[string]any{
			"description":         "Key for click button color updated",
			"name":                "experiment 12",
			"layer":               "buy_shop_ui",
			"layer_alloc_percent": 0.8,
			"targeting":           "age > 18 OR platform IN ['linux','android','ios','windows'] OR platform == 'macos'",
			"audience_percent":    0.7,
			"variants": []map[string]any{
				{
					"name":       "red_button_color",
					"weight":     0.30,
					"value":      "green",
					"is_control": false,
				},
				{
					"name":       "yellow_button_color",
					"weight":     0.25,
					"value":      "yellow",
					"is_control": true,
				},
				{
					"name":       "blue_button_color",
					"weight":     0.15,
					"value":      "blue",
					"is_control": false,
				},
			},
		}, userToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, "тело ответа: %s", rec.Body.String())
	})

	type experimentVersion struct {
		ExperimentID   string      `json:"experiment_id"`
		Version        int         `json:"version"`
		Status         string      `json:"status"`
		ChangedBy      string      `json:"changed_by"`
		ConfigSnapshot interface{} `json:"config_snapshot"`
		ChangeReason   string      `json:"change_reason"`
	}
	tests2 := []struct {
		name                       string
		id                         string
		expectedExperimentVersions []experimentVersion
		token                      string
		expectedCode               int
	}{
		{
			name: "успешное получение",
			id:   experiment1,
			expectedExperimentVersions: []experimentVersion{
				{
					ExperimentID: experiment1,
					Version:      2,
					Status:       "draft",
					ChangedBy:    user1,
				},
				{
					ExperimentID: experiment1,
					Version:      1,
					Status:       "draft",
					ChangedBy:    user1,
				},
			},
			token:        userToken,
			expectedCode: http.StatusOK,
		},
		{
			name:                       "несуществующий эксперимент",
			id:                         user3,
			expectedExperimentVersions: []experimentVersion{},
			token:                      userToken,
			expectedCode:               http.StatusNotFound,
		},
		{
			name:                       "несуществующий эксперимент",
			id:                         "00000000-0000-0000-0000-000000000000",
			expectedExperimentVersions: []experimentVersion{},
			token:                      userToken,
			expectedCode:               http.StatusNotFound,
		},
		{
			name:                       "невалидный айди",
			id:                         "00000000-0000-0000-0000",
			expectedExperimentVersions: []experimentVersion{},
			token:                      userToken,
			expectedCode:               http.StatusUnprocessableEntity,
		},
		{
			name:                       "неавторизованно",
			id:                         "00000000-0000-0000-0000-000000000000",
			expectedExperimentVersions: []experimentVersion{},
			token:                      "",
			expectedCode:               http.StatusUnauthorized,
		},
	}
	vs := ""
	for _, tc := range tests2 {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+tc.id+"/versions", nil, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusOK {
				var resp struct {
					Versions []struct {
						ID             string      `json:"id"`
						ExperimentID   string      `json:"experiment_id"`
						Version        int         `json:"version"`
						Status         string      `json:"status"`
						ChangedBy      string      `json:"changed_by"`
						ChangedAt      time.Time   `json:"changed_at"`
						ConfigSnapshot interface{} `json:"config_snapshot"`
						ChangeReason   string      `json:"change_reason"`
					} `json:"versions"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.Versions)
				assert.Equal(t, len(tc.expectedExperimentVersions), len(resp.Versions))
				for i, version := range resp.Versions {
					assert.NotEmpty(t, version.ChangedAt)
					assert.NotEmpty(t, version.ID)
					assert.NotNil(t, version.ChangeReason)
					assert.Equal(t, tc.expectedExperimentVersions[i].ExperimentID, version.ExperimentID)
					assert.Equal(t, tc.expectedExperimentVersions[i].Version, version.Version)
					assert.Equal(t, tc.expectedExperimentVersions[i].Status, version.Status)
					assert.Equal(t, tc.expectedExperimentVersions[i].ChangedBy, version.ChangedBy)
					assert.NotEmpty(t, version.ConfigSnapshot)
					if vs == "" {
						vs = version.ID
					}
				}
			}
		})
	}
	tests4 := []struct {
		name            string
		id              string
		verID           string
		expectedVersion *experimentVersion
		token           string
		expectedCode    int
	}{
		{
			name:  "успешное получение",
			id:    experiment1,
			verID: vs,
			expectedVersion: &experimentVersion{
				ExperimentID: experiment1,
				Version:      2,
				Status:       "draft",
				ChangedBy:    user1,
			},
			token:        userToken,
			expectedCode: http.StatusOK,
		},
		{
			name:            "несуществующий эксперимент",
			id:              user3,
			verID:           vs,
			expectedVersion: nil,
			token:           userToken,
			expectedCode:    http.StatusNotFound,
		},
		{
			name:            "несуществующий эксперимент",
			id:              "00000000-0000-0000-0000-000000000000",
			expectedVersion: nil,
			verID:           vs,
			token:           userToken,
			expectedCode:    http.StatusNotFound,
		},
		{
			name:            "несуществующая версия",
			id:              experiment1,
			verID:           user4,
			expectedVersion: nil,
			token:           userToken,
			expectedCode:    http.StatusNotFound,
		},
		{
			name:            "несуществующая версия",
			id:              experiment1,
			expectedVersion: nil,
			verID:           "00000000-0000-0000-0000-000000000000",
			token:           userToken,
			expectedCode:    http.StatusNotFound,
		},
		{
			name:            "невалидный айди",
			id:              "00000000-0000-0000-0000",
			verID:           vs,
			expectedVersion: nil,
			token:           userToken,
			expectedCode:    http.StatusUnprocessableEntity,
		},
		{
			name:            "невалидный айди версии",
			id:              experiment1,
			verID:           "00000000-0000-0000-0000",
			expectedVersion: nil,
			token:           userToken,
			expectedCode:    http.StatusUnprocessableEntity,
		},
		{
			name:            "неавторизованно",
			id:              "00000000-0000-0000-0000-000000000000",
			verID:           vs,
			expectedVersion: nil,
			token:           "",
			expectedCode:    http.StatusUnauthorized,
		},
	}

	for _, tc := range tests4 {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+tc.id+"/versions/"+tc.verID, nil, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ID             string      `json:"id"`
					ExperimentID   string      `json:"experiment_id"`
					Version        int         `json:"version"`
					Status         string      `json:"status"`
					ChangedBy      string      `json:"changed_by"`
					ChangedAt      time.Time   `json:"changed_at"`
					ConfigSnapshot interface{} `json:"config_snapshot"`
					ChangeReason   string      `json:"change_reason"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ChangedAt)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.ChangeReason)
				assert.Equal(t, tc.expectedVersion.ExperimentID, resp.ExperimentID)
				assert.Equal(t, tc.expectedVersion.Version, resp.Version)
				assert.Equal(t, tc.expectedVersion.Status, resp.Status)
				assert.Equal(t, tc.expectedVersion.ChangedBy, resp.ChangedBy)
				assert.NotNil(t, resp.ConfigSnapshot)
			}
		})
	}
}

func TestUpdateExperiment(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "experiment_decisions", "experimenter_allowed_approvers", "experimenter_approval_group", "experiment_versions", "experiment_variants", "targeting_fields", "experiments", "feature_flags", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)
	approverID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "approver1@test.com",
		"full_name": "Approver One",
		"role":      "approver",
		"password":  "passworD!1",
	}, token, nil)

	expUserID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "exp1@test.com",
		"full_name": "Experimenter One",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)

	viewerToken := func() string {
		getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
			"email":     "viewer1@test.com",
			"full_name": "Viewer One",
			"role":      "viewer",
			"password":  "passworD!1",
		}, token, nil)
		return login(t, e, "viewer1@test.com", "passworD!1")
	}()
	expToken := login(t, e, "exp1@test.com", "passworD!1")

	approverToken := login(t, e, "approver1@test.com", "passworD!1")
	_ = approverID

	rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/targeting", map[string]any{
		"fields": []map[string]any{
			{"field": "age", "value_type": "number"},
			{"field": "platform", "value_type": "string"},
		},
	}, token, nil)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "flag_upd",
		"description":   "update test flag",
		"value_type":    "string",
		"default_value": "blue",
	}, token, nil)
	getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id":    expUserID,
		"approval_threshold": 1,
	}, token, nil)
	experimentID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
		"flag_key":         "flag_upd",
		"description":      "initial description",
		"name":             "exp update test",
		"salt":             "salt_initial",
		"audience_percent": 0.5,
		"variants": []map[string]any{
			{"name": "ctrl", "weight": 0.25, "value": "blue", "is_control": true},
			{"name": "var1", "weight": 0.25, "value": "red", "is_control": false},
		},
	}, expToken, nil)
	t.Run("успешное обновление", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID, map[string]any{
			"description":      "updated description",
			"name":             "exp update test v2",
			"audience_percent": 0.6,
			"variants": []map[string]any{
				{"name": "ctrl", "weight": 0.30, "value": "blue", "is_control": true},
				{"name": "var1", "weight": 0.30, "value": "green", "is_control": false},
			},
		}, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Status      string `json:"status"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "exp update test v2", resp.Name)
		assert.Equal(t, "updated description", resp.Description)
		assert.Equal(t, "draft", resp.Status)
	})
	t.Run("layer без layer_alloc_percent", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID, map[string]any{
			"layer": "some_layer",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})
	t.Run("несуществующий эксперимент", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/00000000-0000-0000-0000-000000000000", map[string]any{
			"name": "ghost",
		}, expToken, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	})

	t.Run("невалидный id", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/not-valid-uuid", map[string]any{
			"name": "ghost",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("нет доступа (viewer)", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID, map[string]any{
			"name": "hacked",
		}, viewerToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID, map[string]any{
			"name": "ghost",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
	t.Run("успешное обновление", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/salt", map[string]any{
			"salt": "new_salt_value",
		}, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Salt string `json:"salt"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "new_salt_value", resp.Salt)
	})

	t.Run("пустой salt", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/salt", map[string]any{
			"salt": "",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/salt", map[string]any{
			"salt": "x",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("draft → in_review (experimenter)", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/status", map[string]any{
			"status": "in_review",
		}, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Status string `json:"status"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "in_review", resp.Status)
	})

	t.Run("нельзя обновить поля пока in_review", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID, map[string]any{
			"name": "should fail",
		}, expToken, nil)

		assert.NotEqual(t, http.StatusOK, rec.Code, rec.Body.String())
	})

	t.Run("admin создаёт решение approved", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/review", map[string]any{
			"decision": "approved",
			"comment":  "looks good to me",
		}, token, nil)
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var resp struct {
			Decision string `json:"decision"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "approved", resp.Decision)
	})

	t.Run("approved → running", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/status", map[string]any{
			"status": "running",
		}, expToken, nil)
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var resp struct {
			Status string `json:"status"`
		}
		decodeBody(t, rec, &resp)
		assert.Equal(t, "running", resp.Status)
	})

	t.Run("невалидный статус", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/status", map[string]any{
			"status": "invalid_status",
		}, expToken, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+experimentID+"/status", map[string]any{
			"status": "paused",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	t.Run("пустой comment", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/review", map[string]any{
			"decision": "approved",
			"comment":  "x",
		}, token, nil)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
	})
	t.Run("нет доступа", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/review", map[string]any{
			"decision": "approved",
			"comment":  "sneaky approve",
		}, expToken, nil)
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("неавторизованно", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+experimentID+"/review", map[string]any{
			"decision": "approved",
			"comment":  "looks good",
		}, "", nil)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})

	_ = approverToken
}
