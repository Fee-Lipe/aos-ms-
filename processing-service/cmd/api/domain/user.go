package domain

// User representa o modelo de usuário retornado pelo serviço de autenticação
type User struct {
	ID    int64  `json:"ID"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Token string `json:"token"`
}

// UserActivity representa a atividade processada de um usuário
type UserActivity struct {
	UserID          int64   `json:"user_id"`
	UserName        string  `json:"user_name"`
	Email           string  `json:"email"`
	ActivityScore   float64 `json:"activity_score"`
	ProcessedAt     string  `json:"processed_at"`
	Status          string  `json:"status"`
	RecommendedPlan string  `json:"recommended_plan"`
}

// UserReport representa um relatório agregado de usuários
type UserReport struct {
	TotalUsers    int     `json:"total_users"`
	ActiveUsers   int     `json:"active_users"`
	InactiveUsers int     `json:"inactive_users"`
	AverageScore  float64 `json:"average_score"`
	GeneratedAt   string  `json:"generated_at"`
}
