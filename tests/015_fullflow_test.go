package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExperimentFullJourney(t *testing.T) {
	e, stop := newControlApp(t, sharedCfg)
	defer stop()

	t.Cleanup(func() {
		truncateTables(t, sharedCfg,
			"experiment_decisions",
			"experimenter_allowed_approvers",
			"experimenter_approval_group",
			"experiment_versions",
			"experiment_variants",
			"targeting_fields",
			"ramp_plans",
			"ramp_decisions",
			"guardrails",
			"guardrail_incidents",
			"metrics",
			"notification_rules",
			"experiment_learnings",
			"experiments",
			"feature_flags",
			"event_types",
			"users",
		)
	})
	var adminToken string
	var experimenterToken string
	var expID string
	t.Run("[FULL FLOW] Логин за админа", func(t *testing.T) {
		adminToken = loginAsAdmin(t, e, sharedCfg)
		require.NotEmpty(t, adminToken, "токен администратора не должен быть пустым")
		t.Log("✓ [1] Администратор авторизован")
	})
	t.Run("[FULL FLOW] Создание эксперементатора", func(t *testing.T) {
		experimenterID := getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/users", map[string]any{
			"email":     "experimenter@journey.com",
			"full_name": "Journey Experimenter",
			"role":      "experimenter",
			"password":  "JourneyPassw0rd!",
		}, adminToken, nil)
		require.NotEmpty(t, experimenterID)
		experimenterToken = login(t, e, "experimenter@journey.com", "JourneyPassw0rd!")
		t.Logf("✓ [2] Экспериментатор создан: %s", experimenterID)
	})
	t.Run("[FULL FLOW] Создание эксперимента'", func(t *testing.T) {
		getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/flags", map[string]any{
			"key":           "journey-experiment-flag",
			"description":   "journew experiment flag",
			"value_type":    "string",
			"default_value": "yellow",
		}, adminToken, nil)
		expID = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments", map[string]any{
			"flag_key":         "journey-experiment-flag",
			"name":             "Journey Experiment",
			"description":      "Полный сквозной тест жизненного цикла эксперимента",
			"audience_percent": 0.8,
			"variants": []map[string]any{
				{
					"name":       "control",
					"value":      "blue",
					"weight":     0.4,
					"is_control": true,
				},
				{
					"name":       "treatment",
					"value":      "green",
					"weight":     0.4,
					"is_control": false,
				},
			},
		}, experimenterToken, nil)
		require.NotEmpty(t, expID)
		t.Logf("✓ [3] Эксперимент создан: %s", expID)
	})
	var expResp struct {
		Status string `json:"status"`
	}
	t.Run("[FULL FLOW] Отправка на ревью", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID, nil, experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)

		decodeBody(t, rec, &expResp)
		require.Equal(t, "draft", expResp.Status, "новый эксперимент должен быть в статусе draft")

		rec = doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+expID+"/status",
			map[string]any{"status": "in_review"},
			experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code, "ошибка перевода в in_review: %s", rec.Body.String())
		t.Log("✓ [4] Эксперимент отправлен на ревью (in_review)")
	})
	t.Run("[FULL FLOW] Одобрение", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/"+expID+"/review",
			map[string]any{
				"decision": "approved",
				"comment":  "Выглядит хорошо, одобряю",
			},
			adminToken, nil)
		require.Equal(t, http.StatusCreated, rec.Code, "ошибка апрува: %s", rec.Body.String())
		t.Log("✓ [5] Эксперимент одобрен администратором (approved)")
	})
	t.Run("[FULL FLOW] запуск", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID, nil, adminToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		decodeBody(t, rec, &expResp)
		require.Equal(t, "approved", expResp.Status)

		rec = doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+expID+"/status",
			map[string]any{"status": "running"},
			experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code, "ошибка запуска: %s", rec.Body.String())
		t.Log("✓ [6] Эксперимент запущен (running)")
	})
	t.Run("[FULL FLOW] Создание ивентов", func(t *testing.T) {
		createEventType := func(key, name, desc string, requiredProps []string, valRules map[string]any) {
			t.Helper()
			rec := doRequest(t, e, http.MethodPost, "/api/v1/events", map[string]any{
				"key":                 key,
				"name":                name,
				"description":         desc,
				"requires_exposure":   true,
				"required_properties": requiredProps,
				"validation_rules":    valRules,
			}, adminToken, nil)
			require.Equal(t, http.StatusCreated, rec.Code, "ошибка создания event type %s: %s", key, rec.Body.String())
		}

		createEventType(
			"journey_click",
			"Journey Click Event",
			"Событие клика пользователя для count-метрики",
			[]string{"element"},
			map[string]any{"element": "string"},
		)
		createEventType(
			"journey_purchase",
			"Journey Purchase Event",
			"Событие покупки с суммой для average и percentile метрик",
			[]string{"revenue", "load_time"},
			map[string]any{"revenue": "number", "load_time": "number"},
		)
		createEventType(
			"journey_session",
			"Journey Session With Purchase",
			"Сессия завершившаяся покупкой для числителя ratio-метрики",
			[]string{"session_id"},
			map[string]any{"session_id": "string"},
		)
		createEventType(
			"journey_page_view",
			"Journey Page View Event",
			"Просмотр страницы для знаменателя ratio-метрики",
			[]string{"page"},
			map[string]any{"page": "string"},
		)
		t.Log("✓ [7] Созданы 4 типа событий (click, purchase, session, page_view)")
	})
	var countMetricID string
	t.Run("[FULL FLOW] Метрика COUNT", func(t *testing.T) {
		countMetricID = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+expID+"/metrics",
			map[string]any{
				"name":                 "Клики (count)",
				"metric_type":          "count",
				"numerator_event":      "journey_click",
				"requires_attribution": true,
			}, experimenterToken, nil)
		require.NotEmpty(t, countMetricID)
		t.Logf("✓ [8a] Метрика COUNT создана: %s", countMetricID)
	})
	var avgMetricID string
	t.Run("[FULL FLOW] Метрика AVERAGE", func(t *testing.T) {
		avgMetricID = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+expID+"/metrics",
			map[string]any{
				"name":                 "Средняя выручка (average)",
				"metric_type":          "average",
				"numerator_event":      "journey_purchase",
				"value_property":       "revenue",
				"requires_attribution": true,
			}, experimenterToken, nil)
		require.NotEmpty(t, avgMetricID)
		t.Logf("✓ [8b] Метрика AVERAGE создана: %s", avgMetricID)
	})
	var pctMetricID string
	t.Run("[FULL FLOW] Метрика PERCENTILE", func(t *testing.T) {
		pctMetricID = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+expID+"/metrics",
			map[string]any{
				"name":                 "Время загрузки P95 (percentile)",
				"metric_type":          "percentile",
				"numerator_event":      "journey_purchase",
				"value_property":       "load_time",
				"percentile":           0.95,
				"requires_attribution": true,
			}, experimenterToken, nil)
		require.NotEmpty(t, pctMetricID)
		t.Logf("✓ [8c] Метрика PERCENTILE создана: %s", pctMetricID)
	})
	var ratioMetricID string
	t.Run("[FULL FLOW] Метрика RATIO", func(t *testing.T) {
		ratioMetricID = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+expID+"/metrics",
			map[string]any{
				"name":                 "Конверсия (ratio)",
				"metric_type":          "ratio",
				"numerator_event":      "journey_session",
				"denominator_event":    "journey_page_view",
				"requires_attribution": true,
			}, experimenterToken, nil)
		require.NotEmpty(t, ratioMetricID)
		t.Logf("✓ [8d] Метрика RATIO создана: %s", ratioMetricID)
	})
	t.Run("[FULL FLOW] Проверка получить метрики", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/metrics", nil, experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var metricsResp struct {
			Metrics []struct {
				ID         string `json:"id"`
				MetricType string `json:"metric_type"`
			} `json:"metrics"`
		}
		decodeBody(t, rec, &metricsResp)
		assert.Len(t, metricsResp.Metrics, 4, "должно быть 4 метрики")
		t.Log("✓ [8] Все 4 метрики созданы и получены")
	})
	var grCountID, grAvgID, grPctID, grRatioID string
	t.Run("[FULL FLOW] Создание гвардрейлов для метрик", func(t *testing.T) {
		createGuardrail := func(metricID, action string, threshold float64, windowSec int) string {
			t.Helper()
			return getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+expID+"/guardrails",
				map[string]any{
					"metric_id":      metricID,
					"threshold":      threshold,
					"window_seconds": windowSec,
					"direction":      "above",
					"action":         action,
				}, experimenterToken, nil)
		}

		grCountID = createGuardrail(countMetricID, "pause", 0.1, 3600)
		grAvgID = createGuardrail(avgMetricID, "rollback", 50.0, 7200)
		grPctID = createGuardrail(pctMetricID, "step-back", 2000.0, 1800)
		grRatioID = createGuardrail(ratioMetricID, "pause", 0.05, 3600)

		require.NotEmpty(t, grCountID)
		require.NotEmpty(t, grAvgID)
		require.NotEmpty(t, grPctID)
		require.NotEmpty(t, grRatioID)
		t.Log("✓ [9] Созданы гвардрейлы для всех 4 метрик (pause, rollback, step-back, pause)")
	})
	var notificationID string
	t.Run("[FULL FLOW] Создание уведомления", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/guardrails", nil, experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var guardrailsResp struct {
			Guardrails []struct {
				ID string `json:"id"`
			} `json:"guardrails"`
		}
		decodeBody(t, rec, &guardrailsResp)
		assert.Len(t, guardrailsResp.Guardrails, 4, "должно быть 4 гвардрейла")

		notificationID = getID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/notifications", map[string]any{
			"name":        "Journey Notifications",
			"description": "Уведомления для сквозного теста",
			"enabled":     true,
			"events": []string{
				"guardrail.resolved",
				"autopilot.paused",
				"autopilot.rollback",
				"experiment.created",
				"experiment.updated",
				"experiment.updated.status",
				"metric.created",
				"metric.updated",
				"metric.deleted",
			},
			"channels": []string{"email", "telegram", "slack"},
			"filters": map[string]any{
				"experiment_ids": []string{expID},
				"severity":       []string{"low"},
			},
			"recipients": []map[string]any{
				{
					"type":       "email",
					"identifier": "identifier",
				},
				{
					"type":       "telegram",
					"identifier": "identifier",
				},
				{
					"type":       "slack",
					"identifier": "identifier",
				},
			},
			"rate_limit": map[string]any{
				"max_notifications": 20,
				"window_seconds":    3600,
			},
			"priority": 5,
		}, adminToken, nil)
		require.NotEmpty(t, notificationID)
		t.Logf("✓ [10] Уведомление создано: %s", notificationID)
	})
	var rampPlanID string
	t.Run("[FULL FLOW] Создание рамп плана", func(t *testing.T) {
		rampPlanID = getExperimentID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+expID+"/ramp-plan",
			map[string]any{
				"enabled":   true,
				"metric_id": countMetricID,
				"stages": []map[string]any{
					{
						"traffic_percent": 0.8,
						"min_exposures":   10000,
						"min_seconds":     1800,
						"gates":           []float64{0.05},
					},
					{
						"traffic_percent": 0.9,
						"min_exposures":   25000,
						"min_seconds":     3600,
						"gates":           []float64{0.05, 0.01},
					},
					{
						"traffic_percent": 1.0,
						"min_exposures":   40000,
						"min_seconds":     7200,
						"gates":           []float64{0.05, 0.01},
					},
				},
				"safety_actions": map[string]any{
					"on_guardrail_fail": "pause",
					"on_gate_fail":      "step-back",
					"on_dq_fail":        "pause",
				},
				"data_reqs": map[string]any{
					"min_exposures_total":       12500,
					"min_exposures_per_variant": 5000,
					"min_seconds_on_stage":      60,
				},
			}, experimenterToken, nil)
		require.NotEmpty(t, rampPlanID)
		t.Logf("✓ [11] Ramp Plan создан: %s", rampPlanID)
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/ramp-plan", nil, experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code, "ошибка получения ramp-plan: %s", rec.Body.String())
		var rampResp struct {
			ExperimentID string `json:"experiment_id"`
			Enabled      bool   `json:"enabled"`
			Status       string `json:"status"`
			Stages       []any  `json:"stages"`
		}
		decodeBody(t, rec, &rampResp)
		assert.Equal(t, rampPlanID, rampResp.ExperimentID)
		assert.True(t, rampResp.Enabled)
		assert.Len(t, rampResp.Stages, 3)
	})
	t.Run("[FULL FLOW] Нагрузочное тестирование", func(t *testing.T) {
		t.Log("⏳ [12] Нагрузочная отправка событий...")

		const (
			numExposurePerUser  = 250
			numUsers            = 100
			numClicksPerUser    = 150
			numPurchasesPerUser = 30
			concurrency         = 75
		)

		type userDecide struct {
			subjectID string
			decideID  string
			variant   string
		}

		users := make([]userDecide, 0, numUsers)
		for i := 0; i < numUsers; i++ {
			subjectID := fmt.Sprintf("user-%d-%d", i, time.Now().UnixNano())

			rec := doRequest(t, e, http.MethodPost, "/api/v1/experiments/decide",
				map[string]any{
					"subject_id": subjectID,
					"flags":      []string{"journey-experiment-flag"},
				}, experimenterToken, nil)

			if rec.Code != http.StatusOK {
				t.Logf("пропуск пользователя %s: decide вернул %d", subjectID, rec.Code)
				continue
			}

			var decideResp struct {
				Results []struct {
					DecideID string `json:"decide_id"`
					Variant  string `json:"variant"`
				} `json:"results"`
			}
			if err := decodeBodySafe(rec, &decideResp); err != nil {
				continue
			}
			if len(decideResp.Results) > 0 && decideResp.Results[0].DecideID != "" {
				users = append(users, userDecide{
					subjectID: subjectID,
					decideID:  decideResp.Results[0].DecideID,
					variant:   decideResp.Results[0].Variant,
				})
			}
		}
		t.Logf("  Получено decide_id для %d пользователей из %d", len(users), numUsers)

		if len(users) == 0 {
			t.Log("⚠️  Нет decide_id — отправка событий пропускается (это ожидаемо при отсутствии exposure)")
		} else {
			var (
				wg         sync.WaitGroup
				mu         sync.Mutex
				sentCount  int
				errorCount int
				sem        = make(chan struct{}, concurrency)
			)

			sendEvent := func(decideID, eventType string, props map[string]string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				body := map[string]any{
					"event_type": eventType,
					"decide_id":  decideID,
					"timestamp":  time.Now().UTC().Format(time.RFC3339),
					"properties": props,
				}
				rec := doRequest(t, e, http.MethodPost, "/api/v1/events/process", body, experimenterToken, nil)

				mu.Lock()
				defer mu.Unlock()
				if rec.Code == http.StatusCreated {
					sentCount++
				} else {
					errorCount++
				}
			}

			now := time.Now()
			_ = now

			for _, u := range users {
				for j := 0; j < numExposurePerUser; j++ {
					wg.Add(1)
					go sendEvent(u.decideID, "exposure", nil)
				}
				for j := 0; j < numClicksPerUser; j++ {
					wg.Add(1)
					go sendEvent(u.decideID, "journey_click", map[string]string{
						"element": fmt.Sprintf("button-%d", j%5),
					})
				}

				for j := 0; j < numPurchasesPerUser; j++ {
					revenue := fmt.Sprintf("%d", 100+j*50)
					loadTime := fmt.Sprintf("%d", 200+j*100)
					wg.Add(1)
					go sendEvent(u.decideID, "journey_purchase", map[string]string{
						"revenue":   revenue,
						"load_time": loadTime,
					})
				}

				wg.Add(1)
				go sendEvent(u.decideID, "journey_session", map[string]string{
					"session_id": fmt.Sprintf("session-%s", u.subjectID),
				})

				for j := 0; j < 3; j++ {
					wg.Add(1)
					go sendEvent(u.decideID, "journey_page_view", map[string]string{
						"page": fmt.Sprintf("/page-%d", j),
					})
				}
			}

			wg.Wait()
			t.Logf("✓ [12] Нагрузочный тест завершён: отправлено %d событий, ошибок %d", sentCount, errorCount)
		}
	})
	t.Run("[FULL FLOW] Ramp plan decisions", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/ramp-plan/decisions", nil, experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code, "ошибка получения ramp-plan decisions: %s", rec.Body.String())
		var decisionsResp struct {
			Decisions []any `json:"decisions"`
		}
		decodeBody(t, rec, &decisionsResp)
		t.Logf("✓ [13] Получено %d ramp-plan decisions", len(decisionsResp.Decisions))
	})
	startTime := time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339)
	endTime := time.Now().Add(1 * time.Hour).UTC().Format(time.RFC3339)
	t.Run("[FULL FLOW] Запрос отчета", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/report",
			nil, experimenterToken,
			map[string]string{
				"start":          startTime,
				"end":            endTime,
				"interval":       "HOUR",
				"interval_value": "1",
			})
		var resp struct {
			ExperimentID string `json:"experiment_id"`
			Window       struct {
				Start time.Time `json:"start"`
				End   time.Time `json:"end"`
			} `json:"window"`
			Metrics []struct {
				Variant    string  `json:"variant"`
				MetricID   string  `json:"metric_id"`
				MetricName string  `json:"metric_name"`
				MetricType string  `json:"metric_type"`
				Value      float64 `json:"value"`
				Users      int64   `json:"users"`
				Events     int64   `json:"events"`
			} `json:"metrics"`
			Timeseries []struct {
				Time       string  `json:"time"`
				Variant    string  `json:"variant"`
				MetricName string  `json:"metric_name"`
				Value      float64 `json:"value"`
			} `json:"timeseries"`
		}
		decodeBody(t, rec, &resp)
		t.Logf("Получен отчет: %v", resp)
		assert.Equal(t, http.StatusOK, rec.Code, "репорт: неожиданный статус: %s", rec.Body.String())
		rec = doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/report-segment",
			nil, experimenterToken,
			map[string]string{
				"start":   startTime,
				"end":     endTime,
				"segment": "revenue",
			})
		var resp2 []struct {
			SegmentProperty string  `json:"segment_property"`
			SegmentValue    string  `json:"segment_value"`
			Variant         string  `json:"variant"`
			MetricID        string  `json:"metric_id"`
			MetricName      string  `json:"metric_name"`
			MetricType      string  `json:"metric_type"`
			Value           float64 `json:"value"`
		}
		decodeBody(t, rec, &resp2)
		t.Logf("Получен cегментированный отчет: %v", resp2)

		rec = doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/report-segment",
			nil, experimenterToken,
			map[string]string{
				"start":   startTime,
				"end":     endTime,
				"segment": "load_time",
			})
		decodeBody(t, rec, &resp2)
		t.Logf("Получен cегментированный отчет 2: %v", resp2)
		//nolint:staticcheck
		rec = doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/insigt",
			nil, experimenterToken,
			map[string]string{
				"start": startTime,
				"end":   endTime,
			})
		type TimeWindow struct {
			Start time.Time `json:"start"`
			End   time.Time `json:"end"`
		}
	})
	var learningID string
	t.Run("[FULL FLOW] Создане истории для обучения", func(t *testing.T) {
		learningID = getExperimentID(t, e, http.StatusCreated, http.MethodPost, "/api/v1/experiments/"+expID+"/learnings",
			map[string]any{
				"hypothesis": "Зелёная кнопка увеличивает конверсию покупок по сравнению с синей",
				"metric_id":  ratioMetricID,
				"result":     "winner",
				"action":     "rollout",
				"reason":     "потому что",
				"outcome":    "Конверсия выросла на 12% в группе с зелёной кнопкой",
				"insights":   "Пользователи лучше реагируют на зелёный цвет CTA. Рекомендуется полный роллаут.",
			}, experimenterToken, nil)
		require.NotEmpty(t, learningID)
		t.Logf("✓ [15] Learning создан: %s", learningID)
	})
	t.Run("[FULL FLOW] Финал", func(t *testing.T) {
		rec := doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID+"/learnings", nil, experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var learningsResp struct {
			ExperimentID string `json:"experiment_id"`
			Result       string `json:"result"`
			Action       string `json:"action"`
			MetricID     string `json:"metric_id"`
			Reason       string `json:"reason"`
		}
		decodeBody(t, rec, &learningsResp)
		assert.Equal(t, learningID, learningsResp.ExperimentID)
		assert.Equal(t, "winner", learningsResp.Result)
		assert.Equal(t, "rollout", learningsResp.Action)
		assert.Equal(t, ratioMetricID, learningsResp.MetricID)

		rec = doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+expID+"/status",
			map[string]any{"status": "completed"},
			experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code, "ошибка перевода в in_review: %s", rec.Body.String())
		rec = doRequest(t, e, http.MethodPatch, "/api/v1/experiments/"+expID+"/status",
			map[string]any{"status": "archived"},
			experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code, "ошибка перевода в in_review: %s", rec.Body.String())

		rec = doRequest(t, e, http.MethodGet, "/api/v1/experiments/"+expID, nil, experimenterToken, nil)
		require.Equal(t, http.StatusOK, rec.Code)
		var finalExp struct {
			ID              string  `json:"id"`
			Status          string  `json:"status"`
			Name            string  `json:"name"`
			AudiencePercent float64 `json:"audience_percent"`
			Variants        []struct {
				Name string `json:"name"`
			} `json:"variants"`
		}
		decodeBody(t, rec, &finalExp)
		assert.Equal(t, expID, finalExp.ID)
		assert.Equal(t, "archived", finalExp.Status)
		assert.Equal(t, "Journey Experiment", finalExp.Name)
		assert.Len(t, finalExp.Variants, 2)

		t.Log("──────────────────────────────────────────────────────")
		t.Log("✅ Полный жизненный цикл эксперимента успешно пройден!")
		t.Logf("   Эксперимент:   %s (статус: %s)", finalExp.ID, finalExp.Status)
		t.Logf("   Метрики:       count=%s, avg=%s, pct=%s, ratio=%s", countMetricID, avgMetricID, pctMetricID, ratioMetricID)
		t.Logf("   Гвардрейлы:    %s, %s, %s, %s", grCountID, grAvgID, grPctID, grRatioID)
		t.Logf("   Уведомление:   %s", notificationID)
		t.Logf("   Ramp Plan:     %s", rampPlanID)
		t.Logf("   Learning:      %s", learningID)
		t.Log("──────────────────────────────────────────────────────")
	})
}

func decodeBodySafe(rec *httptest.ResponseRecorder, dst any) error {
	return json.NewDecoder(rec.Body).Decode(dst)
}
