package tests

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestUserCreate(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)
	type user struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
		Role     string `json:"role"`
	}
	tests := []struct {
		name         string
		user         *user
		token        string
		expectedCode int
	}{
		{
			name: "успешное создание",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusCreated,
		},
		{
			name: "емеил уже зарегистрирован",
			user: &user{
				Email:    "u.s.e.r.1+12321+33223@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusConflict,
		},
		{
			name: "пустой Key",
			user: &user{
				Email:    "",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "пустой пароль",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "простой пароль",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passwor!",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "пустое имя",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "невалидная роль",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "SHAHOV",
				Role:     "SHAHOV",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "пустая роль",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "SHAHOV",
				Role:     "",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name:         "невалидное бади",
			user:         nil,
			expectedCode: http.StatusUnprocessableEntity,
			token:        token,
		},
		{
			name: "неавторизованно",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "неавторизованно",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет прав",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        "",
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPost, "/api/v1/users", tc.user, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusCreated {
				var resp struct {
					ID        string    `json:"id"`
					FullName  string    `json:"full_name"`
					Email     string    `json:"email"`
					Role      string    `json:"role"`
					CreatedAt time.Time `json:"created_at"`
					UpdatedAt time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.user.FullName, resp.FullName)
				assert.Equal(t, tc.user.Email, resp.Email)
				assert.Equal(t, tc.user.Role, resp.Role)
				tests[11].token = login(t, e, "user1@gmail.com", "passworD!1")
			}
		})
	}
}

func TestUserGet(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "users")
	})

	token := loginAsAdmin(t, e, sharedCfg)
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
	tests := []struct {
		name         string
		id           string
		user         *user
		token        string
		expectedCode int
	}{
		{
			name: "существующий пользователь",
			id:   user1,
			user: &user{
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
				Email:    "user1@gmail.com",
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "получение себя",
			id:   "me",
			user: &user{
				FullName: sharedCfg.AdminFullname,
				Role:     "admin",
				Email:    sharedCfg.AdminEmail,
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name:         "получение себя неавторизованно",
			id:           "me",
			user:         nil,
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "получение пользователя неавторизованно",
			id:           user1,
			user:         nil,
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "несуществующий пользователь",
			id:           "00000000-0000-0000-0000-000000000000",
			user:         nil,
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name:         "неправильный id",
			id:           "00000000-0000-0000-0000",
			user:         nil,
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name:         "нет прав",
			id:           admin,
			user:         nil,
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodGet, "/api/v1/users/"+tc.id, nil, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ID        string    `json:"id"`
					FullName  string    `json:"full_name"`
					Email     string    `json:"email"`
					Role      string    `json:"role"`
					CreatedAt time.Time `json:"created_at"`
					UpdatedAt time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.user.FullName, resp.FullName)
				assert.Equal(t, tc.user.Email, resp.Email)
				assert.Equal(t, tc.user.Role, resp.Role)
			}
		})
	}
	p := -1
	s := 0
	tests2 := []struct {
		name         string
		role         string
		page         *int
		size         *int
		users        []user
		token        string
		total        int64
		expectedCode int
	}{
		{
			name:  "получение списка",
			token: token,
			users: []user{
				{
					FullName: "Alexandr Shahov",
					Role:     "experimenter",
					Email:    "user1@gmail.com",
				},
				{
					FullName: sharedCfg.AdminFullname,
					Role:     "admin",
					Email:    sharedCfg.AdminEmail,
				},
			},
			total:        2,
			expectedCode: http.StatusOK,
		},
		{
			name:  "получение списка с ролью админа",
			token: token,
			users: []user{
				{
					FullName: sharedCfg.AdminFullname,
					Role:     "admin",
					Email:    sharedCfg.AdminEmail,
				},
			},
			role:         "admin",
			total:        1,
			expectedCode: http.StatusOK,
		},
		{
			name:         "отрицательная страница",
			token:        token,
			users:        nil,
			page:         &p,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name:         "невалидная роль",
			token:        token,
			users:        nil,
			page:         &p,
			role:         "other",
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name:         "нулевой размер страницы",
			token:        token,
			users:        nil,
			size:         &s,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name:         "неавтаризованно",
			token:        "",
			users:        nil,
			expectedCode: http.StatusUnauthorized,
		},
		{
			name:         "нет доступа",
			token:        userToken,
			users:        nil,
			expectedCode: http.StatusForbidden,
		},
	}
	for _, tc := range tests2 {
		t.Run(tc.name, func(t *testing.T) {
			query := map[string]string{}
			if tc.role != "" {
				query["role"] = tc.role
			}
			if tc.page != nil {
				query["page"] = strconv.Itoa(*tc.page)
			}
			if tc.size != nil {
				query["size"] = strconv.Itoa(*tc.size)
			}
			rec := doRequest(t, e, http.MethodGet, "/api/v1/users", nil, tc.token, query)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())
			if tc.expectedCode == http.StatusOK {
				var resp struct {
					Users []struct {
						ID        string    `json:"id"`
						FullName  string    `json:"full_name"`
						Email     string    `json:"email"`
						Role      string    `json:"role"`
						CreatedAt time.Time `json:"created_at"`
						UpdatedAt time.Time `json:"updated_at"`
					}
					Total int64 `json:"total"`
				}
				decodeBody(t, rec, &resp)
				assert.NotNil(t, resp)
				assert.Equal(t, len(tc.users), len(resp.Users))
				assert.Equal(t, tc.total, resp.Total)
				for i, u := range resp.Users {
					assert.NotEmpty(t, u.ID)
					assert.NotEmpty(t, u.CreatedAt)
					assert.NotEmpty(t, u.UpdatedAt)
					assert.Equal(t, tc.users[i].FullName, u.FullName)
					assert.Equal(t, tc.users[i].Email, u.Email)
					assert.Equal(t, tc.users[i].Role, u.Role)
				}
			}
		})
	}
}

func TestUpdateUser(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg, "users")
	})
	token := loginAsAdmin(t, e, sharedCfg)

	user1 := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
		"email":     "user1@gmail.com",
		"full_name": "Alexandr Shahov",
		"role":      "experimenter",
		"password":  "passworD!1",
	}, token, nil)

	admin := getID(t, e, http.StatusOK, http.MethodGet, "/api/v1/users/me", nil, token, nil)
	userToken := login(t, e, "user1@gmail.com", "passworD!1")
	type user struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		FullName string `json:"full_name"`
		Role     string `json:"role,omitempty"`
	}
	tests := []struct {
		name         string
		id           string
		user         *user
		expectedUser *user
		token        string
		expectedCode int
	}{
		{
			name: "успешное обновление",
			id:   admin,
			user: &user{
				Email:    "admin2" + sharedCfg.AdminEmail,
				Password: "passworD2" + sharedCfg.AdminPassword,
				FullName: "admin2" + sharedCfg.AdminFullname,
				Role:     "admin",
			},
			expectedUser: &user{
				Email:    "admin2" + sharedCfg.AdminEmail,
				Password: "passworD2" + sharedCfg.AdminPassword,
				FullName: "admin2" + sharedCfg.AdminFullname,
				Role:     "admin",
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "успешное обновление минимум",
			id:   admin,
			user: &user{
				FullName: sharedCfg.AdminFullname,
			},
			expectedUser: &user{
				Email:    "admin2" + sharedCfg.AdminEmail,
				Password: "passworD2" + sharedCfg.AdminPassword,
				FullName: sharedCfg.AdminFullname,
				Role:     "admin",
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "невалидная роль",
			id:   admin,
			user: &user{
				Role: "other",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "успешное обновление 2",
			id:   "me",
			user: &user{
				Email:    "user2@gmail.com",
				Password: "passworD!2",
				FullName: "Alexandr SHAHOV",
			},
			expectedUser: &user{
				Email:    "user2@gmail.com",
				Password: "passworD!2",
				FullName: "Alexandr SHAHOV",
				Role:     "experimenter",
			},
			token:        userToken,
			expectedCode: http.StatusOK,
		},
		{
			name: "емеил уже зарегистрирован",
			id:   "me",
			user: &user{
				Email:    "user2@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusConflict,
		},
		{
			name: "емеил уже зарегистрирован",
			id:   admin,
			user: &user{
				Email:    "u.s.e.r.2+12321+33223@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusConflict,
		},
		{
			name: "успешное обновление 3",
			id:   admin + "/role",
			user: &user{
				Role: "admin",
			},
			expectedUser: &user{
				Email:    "admin2" + sharedCfg.AdminEmail,
				Password: "passworD2" + sharedCfg.AdminPassword,
				FullName: sharedCfg.AdminFullname,
				Role:     "admin",
			},
			token:        token,
			expectedCode: http.StatusOK,
		},
		{
			name: "невалидная роль",
			id:   admin + "/role",
			user: &user{
				Role: "other",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "неавторизованно",
			id:   admin + "/role",
			user: &user{
				Email:    "u.s.e.r.2+12321+33223@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "нет доступа",
			id:   user1,
			user: &user{
				Email:    "u.s.e.r.2+12321+33223@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
		{
			name: "нет доступа",
			id:   user1 + "/role",
			user: &user{
				Role: "experimenter",
			},
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
		{
			name: "простой пароль",
			id:   "me",
			user: &user{
				Password: "passwor!",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "простой пароль",
			id:   user1,
			user: &user{
				Password: "passwor!",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "невалидная роль",
			id:   user1,
			user: &user{
				Role: "SHAHOV",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "неавторизованно",
			id:   "me",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "неавторизованно",
			id:   user1,
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        "",
			expectedCode: http.StatusUnauthorized,
		},
		{
			name: "несуществующий пользователь",
			id:   "00000000-0000-0000-0000-000000000000",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusNotFound,
		},
		{
			name: "невалидный id",
			id:   "00000000-0000-0000-0000",
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        token,
			expectedCode: http.StatusUnprocessableEntity,
		},
		{
			name: "нет прав",
			id:   admin,
			user: &user{
				Email:    "user1@gmail.com",
				Password: "passworD!1",
				FullName: "Alexandr Shahov",
				Role:     "experimenter",
			},
			token:        userToken,
			expectedCode: http.StatusForbidden,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, e, http.MethodPatch, "/api/v1/users/"+tc.id, tc.user, tc.token, nil)
			assert.Equal(t, tc.expectedCode, rec.Code, "тело ответа: %s", rec.Body.String())

			if tc.expectedCode == http.StatusOK {
				var resp struct {
					ID        string    `json:"id"`
					FullName  string    `json:"full_name"`
					Email     string    `json:"email"`
					Role      string    `json:"role"`
					CreatedAt time.Time `json:"created_at"`
					UpdatedAt time.Time `json:"updated_at"`
				}
				decodeBody(t, rec, &resp)
				assert.NotEmpty(t, resp.ID)
				assert.NotEmpty(t, resp.CreatedAt)
				assert.NotEmpty(t, resp.UpdatedAt)
				assert.Equal(t, tc.expectedUser.FullName, resp.FullName)
				assert.Equal(t, tc.expectedUser.Email, resp.Email)
				assert.Equal(t, tc.expectedUser.Role, resp.Role)
			}
		})
	}
}
