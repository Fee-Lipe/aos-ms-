package services

import (
	"fmt"
	"math/rand"
	"processing-service/cmd/api/domain"
	"time"
)

type ProcessingService struct {
	authService *AuthService
}

func NewProcessingService(authService *AuthService) *ProcessingService {
	return &ProcessingService{
		authService: authService,
	}
}

// ProcessUserActivity processa a atividade de um usuário específico
// Aplica lógica de negócio: calcula score, determina status e recomenda plano
func (s *ProcessingService) ProcessUserActivity(userID string, token string) (*domain.UserActivity, error) {
	// Busca dados do usuário no serviço de autenticação
	user, err := s.authService.GetUserByID(userID, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get user data: %w", err)
	}

	// Aplica lógica de processamento
	activity := &domain.UserActivity{
		UserID:          user.ID,
		UserName:        user.Name,
		Email:           user.Email,
		ActivityScore:   s.calculateActivityScore(user),
		ProcessedAt:     time.Now().Format(time.RFC3339),
		Status:          s.determineStatus(user),
		RecommendedPlan: s.recommendPlan(user),
	}

	return activity, nil
}

// GenerateUsersReport gera um relatório agregado de todos os usuários
func (s *ProcessingService) GenerateUsersReport(token string) (*domain.UserReport, error) {
	// Busca todos os usuários do serviço de autenticação
	users, err := s.authService.GetAllUsers(token)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	// Processa dados e gera estatísticas
	report := &domain.UserReport{
		TotalUsers:  len(users),
		GeneratedAt: time.Now().Format(time.RFC3339),
	}

	var totalScore float64
	activeCount := 0
	inactiveCount := 0

	for _, user := range users {
		score := s.calculateActivityScore(&user)
		totalScore += score

		if s.determineStatus(&user) == "active" {
			activeCount++
		} else {
			inactiveCount++
		}
	}

	report.ActiveUsers = activeCount
	report.InactiveUsers = inactiveCount

	if len(users) > 0 {
		report.AverageScore = totalScore / float64(len(users))
	}

	return report, nil
}

// ProcessBatch processa múltiplos usuários em lote
func (s *ProcessingService) ProcessBatch(token string) ([]domain.UserActivity, error) {
	users, err := s.authService.GetAllUsers(token)
	if err != nil {
		return nil, fmt.Errorf("failed to get users for batch processing: %w", err)
	}

	activities := make([]domain.UserActivity, 0, len(users))

	for _, user := range users {
		activity := domain.UserActivity{
			UserID:          user.ID,
			UserName:        user.Name,
			Email:           user.Email,
			ActivityScore:   s.calculateActivityScore(&user),
			ProcessedAt:     time.Now().Format(time.RFC3339),
			Status:          s.determineStatus(&user),
			RecommendedPlan: s.recommendPlan(&user),
		}
		activities = append(activities, activity)
	}

	return activities, nil
}

// Lógicas de processamento (exemplo - você pode adaptar conforme necessário)

func (s *ProcessingService) calculateActivityScore(user *domain.User) float64 {
	// Simulação de cálculo baseado em diversos fatores
	// Em produção, isso poderia vir de logs, análise de uso, etc.
	rand.Seed(time.Now().UnixNano() + user.ID)
	baseScore := rand.Float64() * 100

	// Ajusta score baseado no comprimento do nome (exemplo de lógica)
	nameBonus := float64(len(user.Name)) * 0.5

	return baseScore + nameBonus
}

func (s *ProcessingService) determineStatus(user *domain.User) string {
	score := s.calculateActivityScore(user)

	if score >= 50 {
		return "active"
	}
	return "inactive"
}

func (s *ProcessingService) recommendPlan(user *domain.User) string {
	score := s.calculateActivityScore(user)

	switch {
	case score >= 80:
		return "premium"
	case score >= 50:
		return "standard"
	default:
		return "basic"
	}
}
