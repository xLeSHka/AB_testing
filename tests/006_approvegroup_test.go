package tests

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCreateApproverGroup(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "experimenter_allowed_approvers", "experimenter_approval_group", "experiments", "feature_flags", "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)
	user3 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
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
	user1 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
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
	type approver struct {
		ExperimenterID    string   `json:"experimenter_id" mod:"trim" validate:"required"`
		ApprovalThreshold int      `json:"approval_threshold" mod:"trim" validate:"required,gte=1"`
		Approvers         []string `json:"approvers" validate:"omitempty,gte=1"`
	}
	tests := []struct {
		name         string
		approver     *approver
		token        string
		expectedCode int
	}{
		{
			name: "успешное создание",
			approver: &approver{
				ExperimenterID:    user1,
				ApprovalThreshold: 2,
				Approvers:         []string{user3},
			},
			token:        token,
			expectedCode: http.StatusCreated,
		},
		{
			name: "апрув группа уже существует",
			approver: &approver{
				ExperimenterID:    user1,
				ApprovalThreshold: 2,
			},
			token:        token,
			expectedCode: http.StatusConflict,
		},
		{
			name: "пустой experimenter id",
			approver: &approver{
				ExperimenterID:    "",
				ApprovalThreshold: 2,
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "ноль апруверов",
			approver: &approver{
				ExperimenterID:    user1,
				ApprovalThreshold: 0,
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "неавторизованно",
			approver: &approver{
				ExperimenterID:    user1,
				ApprovalThreshold: 1,
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			approver: &approver{
				ExperimenterID:    user1,
				ApprovalThreshold: 1,
			},
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPost, "/api/v1/approval-group", tc.approver, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusCreated {
				var resp struct {
					ExperimenterID    string    `json:"experimenter_id"`
					ApprovalThreshold int       `json:"approval_threshold"`
					Approvers         []string  `json:"approvers"`
					CreatedAt         time.Time `json:"created_at"`
					UpdatedAt         time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.approver.ExperimenterID, resp.ExperimenterID)
				assert.Equal(t, tc.approver.ApprovalThreshold, resp.ApprovalThreshold)
				assert.Equal(t, tc.approver.Approvers, resp.Approvers)
			}
		})
	}
}

func TestGetApprovalGroup(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "experiment_decisions", "experimenter_allowed_approvers", "experimenter_approval_group", "experiments", "feature_flags", "users")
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
	admin := getID(t, e, http.StatusOK, http.MethodGet, "/api/v1/users/me", nil, token, nil)
	type user struct {
		Email    string
		FullName string
		Role     string
	}
	userToken := login(t, e, "user1@gmail.com", "passworD!1")
	_ = getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id":    user1,
		"approval_threshold": 2,
		"approvers":          []string{user3, user4},
	}, token, nil)
	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "key_1",
		"description":   "Key for click button color",
		"value_type":    "string",
		"default_value": "red",
	}, token, nil)
	experiment1 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
		"flag_key":         "key_1",
		"name":             "experiment 1",
		"audience_percent": 0.5,
		"variants": []map[string]interface{}{
			{
				"name":       "A",
				"value":      "green",
				"weight":     0.5,
				"is_control": true,
			},
		},
	}, userToken, nil)
	experiment1 = getID(t, e, http.StatusOK, http.MethodPatch, "/api/v1/experiments/"+experiment1+"/status", map[string]any{
		"status": "in_review",
	}, userToken, nil)

	_ = getExperimentID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+experiment1+"/review", map[string]any{
		"decision": "approved",
		"comment":  "test decision",
	}, token, nil)

	type approveDecision struct {
		ExperimentID   string `json:"-"`
		ApproverID     string `json:"-"`
		Version        int    `json:"-"`
		Decision       string `json:"-"`
		ExperimenterId string `json:"-"`
		Page           *int   `json:"-"`
		Size           *int   `json:"-"`
	}
	tests := []struct {
		name             string
		approveDecisions []approveDecision
		expectedDecision []approveDecision
		token            string
		expectedCode     int
	}{
		{
			name: "получить решение по эксперименту",
			approveDecisions: []approveDecision{
				{
					ExperimentID:   experiment1,
					ExperimenterId: user1,
					ApproverID:     admin,
					Version:        1,
					Decision:       "approved",
				},
			},
			expectedDecision: []approveDecision{
				{
					ExperimentID: experiment1,
					ApproverID:   admin,
					Version:      1,
					Decision:     "approved",
				},
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "получение решение неавторизованно",
			approveDecisions: []approveDecision{
				{
					ExperimentID: user3,
				},
			},
			expectedDecision: []approveDecision{},
			token:            "",
			expectedCode:     http.StatusUnauthorized,
		},
		{
			name: "несуществующий эксперимент",
			approveDecisions: []approveDecision{
				{
					ExperimentID: user3,
				},
			},
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name: "невалидный айди",
			approveDecisions: []approveDecision{
				{
					ExperimentID: "00000000-0000-0000-0000",
				},
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			query := map[string]string{}
			if tc.approveDecisions[0].Decision != "" {
				query["decision"] = tc.approveDecisions[0].Decision
			}
			if tc.approveDecisions[0].Version != 0 {
				query["version"] = strconv.Itoa(tc.approveDecisions[0].Version)
			}
			if tc.approveDecisions[0].ApproverID != "" {
				query["approverId"] = tc.approveDecisions[0].ApproverID
			}
			if tc.approveDecisions[0].ExperimentID != "" {
				query["experimentId"] = tc.approveDecisions[0].ExperimentID
			}
			if tc.approveDecisions[0].ExperimenterId != "" {
				query["experimenterId"] = tc.approveDecisions[0].ExperimenterId
			}
			rec := doRequest(t, e, http.MethodGet, "/api/v1/approval-group/decisions", nil, tc.token, query)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusOK {
				var resp struct {
					Decisions []struct {
						ExperimentID string    `json:"experiment_id"`
						ApproverID   string    `json:"approver_id"`
						Version      int       `json:"version"`
						Decision     string    `json:"decision"`
						Comment      string    `json:"comment"`
						CreatedAt    time.Time `json:"created_at"`
					} `json:"decisions"`
				}
				decodeBody(t, rec, &resp)
				assert.NotNil(t, resp.Decisions)
				assert.Equal(t, len(tc.expectedDecision), len(resp.Decisions))
				for i, result := range resp.Decisions {
					assert.NotEmpty(t, result.CreatedAt)
					assert.NotEmpty(t, result.Comment)
					assert.Equal(t, tc.expectedDecision[i].ExperimentID, result.ExperimentID)
					assert.Equal(t, tc.expectedDecision[i].ApproverID, result.ApproverID)
					assert.Equal(t, tc.expectedDecision[i].Version, result.Version)
					assert.Equal(t, tc.expectedDecision[i].Decision, result.Decision)
				}
			}
		})
	}

	type approveGroup struct {
		ExperimenterID    string   `json:"experimenter_id"`
		ApprovalThreshold int      `json:"approval_threshold"`
		Approvers         []string `json:"approvers"`
	}
	tests2 := []struct {
		name         string
		approveGroup *approveGroup
		id           string
		token        string
		expectedCode int
	}{
		{
			name: "получить группу по айдпи",
			approveGroup: &approveGroup{
				ExperimenterID:    user1,
				ApprovalThreshold: 2,
				Approvers:         []string{user3, user4},
			},
			id:           user1,
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name:         "получить группу по айдпи",
			approveGroup: nil,
			id:           user1,
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "несуществующая группа",
			approveGroup: nil,
			id:           user4,
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name:         "невалидный айди",
			approveGroup: nil,
			id:           "00000000-0000-0000-0000",
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range tests2 {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodGet, "/api/v1/approval-group/"+tc.id, nil, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ExperimenterID    string    `json:"experimenter_id"`
					ApprovalThreshold int       `json:"approval_threshold"`
					Approvers         []string  `json:"approvers"`
					CreatedAt         time.Time `json:"created_at"`
					UpdatedAt         time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.approveGroup.Approvers, resp.Approvers)
				assert.Equal(t, tc.approveGroup.ExperimenterID, resp.ExperimenterID)
				assert.Equal(t, tc.approveGroup.ApprovalThreshold, resp.ApprovalThreshold)
			}
		})
	}
}

func TestUpdateApprovalGroup(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "experimenter_allowed_approvers", "experimenter_approval_group", "experiments", "feature_flags", "users")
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
	type user struct {
		Email    string
		FullName string
		Role     string
	}

	_ = getExperimenterID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/approval-group", map[string]any{
		"experimenter_id":    user1,
		"approval_threshold": 2,
	}, token, nil)
	_ = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
		"key":           "key_1",
		"description":   "Key for click button color",
		"value_type":    "string",
		"default_value": "red",
	}, token, nil)

	userToken := login(t, e, "user1@gmail.com", "passworD!1")
	type approver struct {
		ExperimenterID    string   `json:"experimenter_id" mod:"trim" validate:"required"`
		ApprovalThreshold int      `json:"approval_threshold" mod:"trim" validate:"required,gte=1"`
		Approvers         []string `json:"approvers,omitempty" validate:"omitempty,gte=1"`
	}
	tests := []struct {
		name             string
		id               string
		approver         *approver
		expectedApprover *approver
		token            string
		expectedCode     int
	}{
		{
			name: "успешное обновление",
			id:   user1,
			approver: &approver{
				ApprovalThreshold: 1,
			},
			expectedApprover: &approver{
				ApprovalThreshold: 1,
				ExperimenterID:    user1,
				Approvers:         []string{},
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "невалидное значение порога",
			id:   user1,
			approver: &approver{
				ApprovalThreshold: 0,
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},

		{
			name: "неавтаризованно",
			id:   user1,
			approver: &approver{
				ApprovalThreshold: 1,
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			id:   user1,
			approver: &approver{
				ApprovalThreshold: 1,
			},
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
		{
			name: "несуществующая группа",
			id:   "00000000-0000-0000-0000-000000000000",
			approver: &approver{
				ApprovalThreshold: 1,
			},
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name: "невалидный id",
			id:   "00000000-0000-0000-0000",
			approver: &approver{
				ApprovalThreshold: 1,
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPatch, "/api/v1/approval-group/"+tc.id, tc.approver, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ExperimenterID    string    `json:"experimenter_id"`
					ApprovalThreshold int       `json:"approval_threshold"`
					Approvers         []string  `json:"approvers,omitempty"`
					CreatedAt         time.Time `json:"created_at"`
					UpdatedAt         time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.expectedApprover.Approvers, resp.Approvers)
				assert.Equal(t, tc.expectedApprover.ApprovalThreshold, resp.ApprovalThreshold)
				assert.Equal(t, tc.expectedApprover.ExperimenterID, resp.ExperimenterID)
			}
		})
	}

	tests2 := []struct {
		name                string
		id                  string
		approver            *approver
		expectedApprovGorup *approver
		token               string
		expectedCode        int
	}{
		{
			name: "успешное добавление 3 и 4 пользователя",
			id:   user1,
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: &approver{
				ExperimenterID:    user1,
				ApprovalThreshold: 1,
				Approvers:         []string{user3, user4},
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "невалидное значение",
			id:   user1,
			approver: &approver{
				Approvers: []string{},
			},
			expectedApprovGorup: nil,
			token:               token,
			expectedCode:        http.StatusUnprocessableEntity,
		},

		{
			name: "неавтаризованно",
			id:   user1,
			approver: &approver{
				Approvers: []string{},
			},
			token:               "",
			expectedApprovGorup: nil,
			expectedCode:        http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			id:   user1,
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: nil,
			token:               userToken,
			expectedCode:        http.StatusForbidden,
		},
		{
			name: "несуществующая группа",
			id:   "00000000-0000-0000-0000-000000000000",
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: nil,
			token:               token,
			expectedCode:        http.StatusNotFound,
		},
		{
			name: "несуществующая группа",
			id:   user4,
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: nil,
			token:               token,
			expectedCode:        http.StatusNotFound,
		},
		{
			name: "невалидный id",
			id:   "00000000-0000-0000-0000",
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: nil,
			token:               token,
			expectedCode:        http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range tests2 {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPost, "/api/v1/approval-group/"+tc.id+"/members", tc.approver, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ExperimenterID    string    `json:"experimenter_id"`
					ApprovalThreshold int       `json:"approval_threshold"`
					Approvers         []string  `json:"approvers"`
					CreatedAt         time.Time `json:"created_at"`
					UpdatedAt         time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.expectedApprovGorup.Approvers, resp.Approvers)
				assert.Equal(t, tc.expectedApprovGorup.ApprovalThreshold, resp.ApprovalThreshold)
				assert.Equal(t, tc.expectedApprovGorup.ExperimenterID, resp.ExperimenterID)
			}
		})
	}
	tests2 = []struct {
		name                string
		id                  string
		approver            *approver
		expectedApprovGorup *approver
		token               string
		expectedCode        int
	}{
		{
			name: "успешное убирание 3 и 4 пользователя",
			id:   user1,
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: &approver{
				ExperimenterID:    user1,
				ApprovalThreshold: 1,
				Approvers:         []string{},
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "невалидное значение",
			id:   user1,
			approver: &approver{
				Approvers: []string{},
			},
			expectedApprovGorup: nil,
			token:               token,
			expectedCode:        http.StatusUnprocessableEntity,
		},

		{
			name: "неавтаризованно",
			id:   user1,
			approver: &approver{
				Approvers: []string{},
			},
			token:               "",
			expectedApprovGorup: nil,
			expectedCode:        http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			id:   user1,
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: nil,
			token:               userToken,
			expectedCode:        http.StatusForbidden,
		},
		{
			name: "несуществующая группа",
			id:   "00000000-0000-0000-0000-000000000000",
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: nil,
			token:               token,
			expectedCode:        http.StatusNotFound,
		},
		{
			name: "невалидный id",
			id:   "00000000-0000-0000-0000",
			approver: &approver{
				Approvers: []string{user3, user4},
			},
			expectedApprovGorup: nil,
			token:               token,
			expectedCode:        http.StatusUnprocessableEntity,
		},
	}

	for _, tc := range tests2 {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodDelete, "/api/v1/approval-group/"+tc.id+"/members", tc.approver, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ExperimenterID    string    `json:"experimenter_id"`
					ApprovalThreshold int       `json:"approval_threshold"`
					Approvers         []string  `json:"approvers"`
					CreatedAt         time.Time `json:"created_at"`
					UpdatedAt         time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.expectedApprovGorup.Approvers, resp.Approvers)
				assert.Equal(t, tc.expectedApprovGorup.ApprovalThreshold, resp.ApprovalThreshold)
				assert.Equal(t, tc.expectedApprovGorup.ExperimenterID, resp.ExperimenterID)
			}
		})
	}
}
