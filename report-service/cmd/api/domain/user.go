package domain

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
	Token    string `json:"token,omitempty"`
}

type UserActivity struct {
	UserID      int64                  `json:"user_id"`
	UserName    string                 `json:"user_name"`
	UserEmail   string                 `json:"user_email"`
	Activity    string                 `json:"activity"`
	ProcessedAt string                 `json:"processed_at"`
	ProcessedBy string                 `json:"processed_by"`
	Data        map[string]interface{} `json:"data,omitempty"`
}

type FullReport struct {
	GeneratedAt string         `json:"generated_at"`
	TotalUsers  int            `json:"total_users"`
	Users       []User         `json:"users"`
	Activities  []UserActivity `json:"activities"`
	Statistics  Statistics     `json:"statistics"`
}

type Statistics struct {
	TotalUsers          int     `json:"total_users"`
	TotalActivities     int     `json:"total_activities"`
	AverageActivities   float64 `json:"average_activities_per_user"`
	UsersWithActivities int     `json:"users_with_activities"`
}
