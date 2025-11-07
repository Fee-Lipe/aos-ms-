package main

import (
	"log"
	"myapp/cmd/api/domain"
	"myapp/cmd/api/framework/utils"
	"myapp/cmd/api/repositories"
	"net/http"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "healthy",
			"service": "myapp",
		})
	})

	e.POST("/users", func(c echo.Context) error {
		db := utils.ConnectDB()

		user := domain.NewUser()
		if err := c.Bind(user); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}

		userRepo := repositories.UserRepositoryDb{Db: db}
		result, err := userRepo.Insert(user)
		if err != nil {
			log.Printf("Error creating user: %v", err)
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		log.Printf("User created: %+v", result)
		return c.JSON(http.StatusCreated, result)
	})

	e.GET("/users/:id", func(c echo.Context) error {
		db := utils.ConnectDB()
		id := c.Param("id")

		userRepo := repositories.UserRepositoryDb{Db: db}
		user, err := userRepo.FindById(id)
		if err != nil {
			return echo.NewHTTPError(http.StatusNotFound, "User not found")
		}

		return c.JSON(http.StatusOK, user)
	})

	e.GET("/users", func(c echo.Context) error {
		db := utils.ConnectDB()
		userRepo := repositories.UserRepositoryDb{Db: db}

		users, err := userRepo.FindAll()
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}

		return c.JSON(http.StatusOK, users)
	})

	e.POST("/login", func(c echo.Context) error {
		type LoginRequest struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		db := utils.ConnectDB()
		userRepo := repositories.UserRepositoryDb{Db: db}

		loginReq := new(LoginRequest)
		if err := c.Bind(loginReq); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}

		user, err := userRepo.Login(loginReq.Email, loginReq.Password)
		if err != nil {
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid credentials")
		}

		return c.JSON(http.StatusOK, user)
	})

	e.Logger.Fatal(e.Start(":8080"))
}
