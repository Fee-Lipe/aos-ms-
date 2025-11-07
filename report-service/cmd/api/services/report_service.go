package services

import (
	"fmt"
	"report-service/cmd/api/domain"
	"time"
)

type ReportService struct {
	authService       *AuthService
	processingService *ProcessingService
}

func NewReportService(authService *AuthService, processingService *ProcessingService) *ReportService {
	return &ReportService{
		authService:       authService,
		processingService: processingService,
	}
}

func (s *ReportService) GenerateUsersReport(token string) ([]domain.User, error) {
	users, err := s.authService.GetAllUsers(token)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	return users, nil
}

func (s *ReportService) GenerateUserReport(userID, token string) (*domain.User, error) {
	user, err := s.authService.GetUserByID(userID, token)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (s *ReportService) GenerateFullReport(token string) (*domain.FullReport, error) {
	// Buscar todos os usuários
	users, err := s.authService.GetAllUsers(token)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	// Processar atividades em lote
	activities, err := s.processingService.ProcessBatch(token)
	if err != nil {
		// Se falhar, tenta processar individualmente
		activities = []domain.UserActivity{}
		for _, user := range users {
			activity, err := s.processingService.ProcessUserActivity(fmt.Sprintf("%d", user.ID), token)
			if err == nil {
				activities = append(activities, *activity)
			}
		}
	}

	// Calcular estatísticas
	stats := s.calculateStatistics(users, activities)

	report := &domain.FullReport{
		GeneratedAt: time.Now().Format(time.RFC3339),
		TotalUsers:  len(users),
		Users:       users,
		Activities:  activities,
		Statistics:  stats,
	}

	return report, nil
}

func (s *ReportService) GenerateStatistics(token string) (*domain.Statistics, error) {
	users, err := s.authService.GetAllUsers(token)
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	activities, err := s.processingService.ProcessBatch(token)
	if err != nil {
		// Se falhar, retorna estatísticas básicas
		return &domain.Statistics{
			TotalUsers:          len(users),
			TotalActivities:     0,
			AverageActivities:   0,
			UsersWithActivities: 0,
		}, nil
	}

	stats := s.calculateStatistics(users, activities)
	return &stats, nil
}

func (s *ReportService) calculateStatistics(users []domain.User, activities []domain.UserActivity) domain.Statistics {
	totalUsers := len(users)
	totalActivities := len(activities)

	// Contar usuários com atividades
	userActivityMap := make(map[int64]bool)
	for _, activity := range activities {
		userActivityMap[activity.UserID] = true
	}
	usersWithActivities := len(userActivityMap)

	// Calcular média
	avgActivities := 0.0
	if totalUsers > 0 {
		avgActivities = float64(totalActivities) / float64(totalUsers)
	}

	return domain.Statistics{
		TotalUsers:          totalUsers,
		TotalActivities:     totalActivities,
		AverageActivities:   avgActivities,
		UsersWithActivities: usersWithActivities,
	}
}
