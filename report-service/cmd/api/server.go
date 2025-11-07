package main

import (
	"log"
	"net/http"
	"os"
	"report-service/cmd/api/formatters"
	"report-service/cmd/api/services"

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
	processingService := services.NewProcessingService()
	reportService := services.NewReportService(authService, processingService)

	// Formatadores
	jsonFormatter := formatters.NewJSONFormatter()
	csvFormatter := formatters.NewCSVFormatter()
	htmlFormatter := formatters.NewHTMLFormatter()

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

	// Helper para formatar resposta
	formatResponse := func(c echo.Context, data interface{}) error {
		format := c.QueryParam("format")
		if format == "" {
			format = "json"
		}

		var content []byte
		var contentType string
		var err error

		switch format {
		case "csv":
			content, contentType, err = csvFormatter.Format(data)
		case "html":
			content, contentType, err = htmlFormatter.Format(data)
		default:
			content, contentType, err = jsonFormatter.Format(data)
		}

		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return c.Blob(http.StatusOK, contentType, content)
	}

	// Rota de health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "healthy",
			"service": "report-service",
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

	// Relatório de usuários (suporta JSON, CSV, HTML)
	protected.GET("/report/users", func(c echo.Context) error {
		token := c.Get("token").(string)

		users, err := reportService.GenerateUsersReport(token)
		if err != nil {
			log.Printf("Error generating users report: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return formatResponse(c, users)
	})

	// Relatório de usuário específico
	protected.GET("/report/user/:id", func(c echo.Context) error {
		userID := c.Param("id")
		token := c.Get("token").(string)

		user, err := reportService.GenerateUserReport(userID, token)
		if err != nil {
			log.Printf("Error generating user report: %v", err)
			return echo.NewHTTPError(http.StatusNotFound, err.Error())
		}

		return formatResponse(c, user)
	})

	// Relatório completo (usuários + atividades + estatísticas)
	protected.GET("/report/full", func(c echo.Context) error {
		token := c.Get("token").(string)

		report, err := reportService.GenerateFullReport(token)
		if err != nil {
			log.Printf("Error generating full report: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return formatResponse(c, report)
	})

	// Relatório de estatísticas
	protected.GET("/report/statistics", func(c echo.Context) error {
		token := c.Get("token").(string)

		stats, err := reportService.GenerateStatistics(token)
		if err != nil {
			log.Printf("Error generating statistics: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return formatResponse(c, stats)
	})

	// Inicia o servidor
	port := os.Getenv("REPORT_SERVICE_PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("Report Service starting on port %s", port)
	e.Logger.Fatal(e.Start(":" + port))
}
