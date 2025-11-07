package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"report-service/cmd/api/domain"
	"time"
)

type ProcessingService struct {
	baseURL string
	client  *http.Client
}

func NewProcessingService() *ProcessingService {
	baseURL := os.Getenv("PROCESSING_SERVICE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8081"
	}

	return &ProcessingService{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *ProcessingService) ProcessUserActivity(userID, token string) (*domain.UserActivity, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/process/user/%s", s.baseURL, userID), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call processing service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to process user activity: %s", string(body))
	}

	var activity domain.UserActivity
	if err := json.NewDecoder(resp.Body).Decode(&activity); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &activity, nil
}

func (s *ProcessingService) ProcessBatch(token string) ([]domain.UserActivity, error) {
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/process/batch", s.baseURL), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call processing service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to process batch: %s", string(body))
	}

	var result struct {
		TotalProcessed int                   `json:"total_processed"`
		Activities     []domain.UserActivity `json:"activities"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Activities, nil
}

func (s *ProcessingService) GenerateUsersReport(token string) (map[string]interface{}, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/report/users", s.baseURL), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call processing service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to generate report: %s", string(body))
	}

	var report map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return report, nil
}
