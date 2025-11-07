package main

import (
	"log"
	"net/http"
	"os"
	"processing-service/cmd/api/services"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Carrega variáveis de ambiente
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Inicializa serviços
	authService := services.NewAuthService()
	processingService := services.NewProcessingService(authService)

	// Middleware de autenticação customizado
	authMiddleware := func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			token := c.Request().Header.Get("Authorization")
			if token == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization token")
			}
			// Remove "Bearer " do token se presente
			if len(token) > 7 && token[:7] == "Bearer " {
				token = token[7:]
			}
			c.Set("token", token)
			return next(c)
		}
	}

	// Rota de health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "healthy",
			"service": "processing-service",
		})
	})

	// Rota de autenticação (proxy para o serviço de auth)
	e.POST("/authenticate", func(c echo.Context) error {
		type AuthRequest struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		authReq := new(AuthRequest)
		if err := c.Bind(authReq); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}

		user, err := authService.AuthenticateUser(authReq.Email, authReq.Password)
		if err != nil {
			log.Printf("Authentication error: %v", err)
			return echo.NewHTTPError(http.StatusUnauthorized, "authentication failed")
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"message": "authentication successful",
			"user":    user,
			"token":   user.Token,
		})
	})

	// Grupo de rotas protegidas
	protected := e.Group("/api")
	protected.Use(authMiddleware)

	// Processa atividade de um usuário específico
	protected.GET("/process/user/:id", func(c echo.Context) error {
		userID := c.Param("id")
		token := c.Get("token").(string)

		activity, err := processingService.ProcessUserActivity(userID, token)
		if err != nil {
			log.Printf("Error processing user activity: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return c.JSON(http.StatusOK, activity)
	})

	// Gera relatório de todos os usuários
	protected.GET("/report/users", func(c echo.Context) error {
		token := c.Get("token").(string)

		report, err := processingService.GenerateUsersReport(token)
		if err != nil {
			log.Printf("Error generating report: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return c.JSON(http.StatusOK, report)
	})

	// Processamento em lote de todos os usuários
	protected.POST("/process/batch", func(c echo.Context) error {
		token := c.Get("token").(string)

		activities, err := processingService.ProcessBatch(token)
		if err != nil {
			log.Printf("Error processing batch: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"total_processed": len(activities),
			"activities":      activities,
		})
	})

	// Inicia o servidor
	port := os.Getenv("PROCESSING_SERVICE_PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Processing Service starting on port %s", port)
	e.Logger.Fatal(e.Start(":" + port))
}
