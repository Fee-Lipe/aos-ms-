package utils

import (
	"myapp/cmd/api/domain"
	"os"

	"github.com/jinzhu/gorm"
	"github.com/joho/godotenv"

	_ "github.com/lib/pq"
)

func ConnectDB() *gorm.DB {

	// Tenta carregar .env mas não falha se não existir (útil para Docker)
	_ = godotenv.Load()

	dsn := os.Getenv("dsn")
	if dsn == "" {
		// Fallback para variáveis de ambiente individuais (Docker)
		host := os.Getenv("DB_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("DB_PORT")
		if port == "" {
			port = "5432"
		}
		user := os.Getenv("DB_USER")
		if user == "" {
			user = "postgres"
		}
		password := os.Getenv("DB_PASSWORD")
		if password == "" {
			password = "root"
		}
		dbname := os.Getenv("DB_NAME")
		if dbname == "" {
			dbname = "codeedu"
		}
		dsn = "host=" + host + " port=" + port + " user=" + user + " dbname=" + dbname + " password=" + password + " sslmode=disable"
	}

	db, err := gorm.Open("postgres", dsn)
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&domain.User{})

	return db
}
