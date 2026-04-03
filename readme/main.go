package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"time"
)

func getID(status int, method, url string, body any, token string, query map[string]string) (string, error) {
	res, err := doRequest(method, url, body, token, query)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != status {
		return "", fmt.Errorf("ожидался статус %d, получен %d", status, res.StatusCode)
	}

	var experiment struct {
		ID string `json:"id"`
	}
	if err = decodeBody(res, &experiment); err != nil {
		return "", err
	}
	return experiment.ID, nil
}

type DecideResult struct {
	Results []struct {
		DecideID string `json:"decide_id"`
		Variant  string `json:"variant"`
	}
}

func getDecideID(status int, method, url string, body any, token string, query map[string]string) (DecideResult, error) {
	res, err := doRequest(method, url, body, token, query)
	if err != nil {
		return DecideResult{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != status {
		return DecideResult{}, fmt.Errorf("ожидался статус %d, получен %d", status, res.StatusCode)
	}

	var result DecideResult
	if err = decodeBody(res, &result); err != nil {
		return DecideResult{}, err
	}
	return result, nil
}
func getExperimenterID(status int, method, url string, body any, token string, query map[string]string) (string, error) {
	res, err := doRequest(method, url, body, token, query)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != status {
		return "", fmt.Errorf("ожидался статус %d, получен %d", status, res.StatusCode)
	}

	var experiment struct {
		ExperimenterID string `json:"experimenter_id"`
	}
	if err = decodeBody(res, &experiment); err != nil {
		return "", err
	}
	return experiment.ExperimenterID, nil
}

func getExperimentID(status int, method, url string, body any, token string, query map[string]string) (string, error) {
	res, err := doRequest(method, url, body, token, query)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != status {
		return "", fmt.Errorf("ожидался статус %d, получен %d", status, res.StatusCode)
	}

	var experiment struct {
		ExperimentID string `json:"experiment_id"`
	}
	if err = decodeBody(res, &experiment); err != nil {
		return "", err
	}
	return experiment.ExperimentID, nil
}

func doRequest(method, url string, body any, token string, query map[string]string) (*http.Response, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		return nil, err
	}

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

	client := http.DefaultClient
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func decodeBody(res *http.Response, dst any) error {
	return json.NewDecoder(res.Body).Decode(dst)
}

func login(baseURL, email, password string) (string, error) {

	body := map[string]string{
		"email":    email,
		"password": password,
	}

	res, err := doRequest(http.MethodPost, baseURL+"/api/v1/auth/login", body, "", nil)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", errors.New(res.Status)
	}

	var resp struct {
		Token string `json:"token"`
	}
	err = decodeBody(res, &resp)
	if err != nil {
		return "", err
	}

	return resp.Token, nil
}

func main() {
	baseURL := "http://localhost:80"
	adminToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzM0NzM0MDYsImlhdCI6MTc3MzM4NzAwNiwicm9sZSI6ImFkbWluIiwic3ViIjoiZGM0NDgzZWUtOGZkYS00NWM1LTk1NzctZmIxZDNhYTExMzM2In0.yJ1Pi32YtanVwfwsC5jdaYeolQ2KX7gj4md30iPRJRk"
	approverID := "267983c9-c9cf-4b6f-aedc-2c34feea46e6"
	approverID_2 := "26e6e5d5-60a1-4e48-aff8-e3fd4f1e85cc"
	approverToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzM0NzM0ODAsImlhdCI6MTc3MzM4NzA4MCwicm9sZSI6ImFwcHJvdmVyIiwic3ViIjoiMjY3OTgzYzktYzljZi00YjZmLWFlZGMtMmMzNGZlZWE0NmU2In0.9dELx32UzhKnGYlQ0OZ6MYKWTOqszVI34rVmXxwVyjg"
	approver_2_token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzM0NzM1MDIsImlhdCI6MTc3MzM4NzEwMiwicm9sZSI6ImFwcHJvdmVyIiwic3ViIjoiMjY3OTgzYzktYzljZi00YjZmLWFlZGMtMmMzNGZlZWE0NmU2In0.Re5Xqu7q_J-huAw87iBFhf9HSai08VvG6GhUtkW9mdI"
	experimenterID := "6f2f5d92-8734-4f2e-b0c1-24ea58a29981"
	experimenterToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3NzM0NzM1MjAsImlhdCI6MTc3MzM4NzEyMCwicm9sZSI6ImV4cGVyaW1lbnRlciIsInN1YiI6IjZmMmY1ZDkyLTg3MzQtNGYyZS1iMGMxLTI0ZWE1OGEyOTk4MSJ9.q2aqN2Vfrd7880sZ-3iHgqbM_KZQj3fjAy0M4C6g8OU"
	_ = approverID
	_ = approver_2_token
	_ = approverID_2
	_ = approverToken
	_ = experimenterID
	metricID := "a0eb3b21-fcdb-40c0-819a-788ac101ed4b"
	_ = metricID
	guardrailID := "c79e8c42-20ae-46bf-a44e-883ead5d847c"
	_ = guardrailID
	decideID := "6943efb3-908f-4aaa-a796-b383862b7037:control:user_3312332\""
	_ = decideID
	experimentRollbackID := "6943efb3-908f-4aaa-a796-b383862b7037"
	_ = experimentRollbackID
	decideIDs := make([][]string, 0)
	varinats := make(map[string]int, 500)
	for i := range 500 {
		subjectID := "user_" + fmt.Sprint(i)
		log.Printf("[DECIDE] Получение решения для пользователя %s", subjectID)
		decides, err := getDecideID(http.StatusOK, http.MethodPost, baseURL+"/api/v1/experiments/decide", map[string]any{
			"fields": []map[string]any{
				{
					"field": "age",
					"value": 24,
				},
			},
			"flags":      []string{"button_color"},
			"subject_id": subjectID,
		}, adminToken, nil)
		if err != nil {
			log.Println(err)
		}
		decidies := make([]string, 0)
		for _, decide := range decides.Results {
			varinats[strings.Split(decide.DecideID, ":")[2]] += 1
			decidies = append(decidies, decide.DecideID)
		}

		decideIDs = append(decideIDs, decidies)

	}
	fmt.Println(varinats)
	for i := range 500 {
		timestamp := time.Now().UTC()
		for _, decideID := range decideIDs[i] {
			for _ = range 2 {
				res, err := doRequest(http.MethodPost, baseURL+"/api/v1/events/process", map[string]any{
					"decide_id":  decideID,
					"event_type": "exposure",
					"properties": map[string]any{
						"element": "checkout_button",
					},
					"timestamp": timestamp,
				}, experimenterToken, nil)
				if err != nil {
					log.Println(err)
				}
				defer res.Body.Close()
				body, err := ioutil.ReadAll(res.Body)
				if err != nil {
					log.Println(err)
				}
				if res.StatusCode != http.StatusCreated {
					log.Println(string(body))
				}
			}
		}
	}
	for i := 0; i < 500; i += 2 {
		timestamp := time.Now().UTC()
		for _, decideID := range decideIDs[i] {
			res, err := doRequest(http.MethodPost, baseURL+"/api/v1/events/process", map[string]any{
				"decide_id":  decideID,
				"event_type": "click",
				"properties": map[string]any{
					"element": "checkout_button",
				},
				"timestamp": timestamp,
			}, experimenterToken, nil)
			if err != nil {
				log.Println(err)
			}
			defer res.Body.Close()
			body, err := ioutil.ReadAll(res.Body)
			if err != nil {
				log.Println(err)
			}
			if res.StatusCode != http.StatusCreated {
				log.Println(string(body))
			}

		}
	}
	for i := range 3 {
		timestamp := time.Now().UTC()
		for _, decideID := range decideIDs[i] {
			res, err := doRequest(http.MethodPost, baseURL+"/api/v1/events/process", map[string]any{
				"decide_id":  decideID,
				"event_type": "latency",
				"properties": map[string]any{
					"duration_ms": "3000",
				},
				"timestamp": timestamp,
			}, experimenterToken, nil)
			if err != nil {
				log.Println(err)
			}
			defer res.Body.Close()
			if res.StatusCode != http.StatusCreated {
				log.Println(res.Status)
			}
		}
	}

}
