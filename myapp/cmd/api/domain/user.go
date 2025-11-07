package domain

import (
	"fmt"
	"log"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"

	uuid "github.com/satori/go.uuid"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

type User struct {
	ID       int64  `gorm:"primary_key;auto_increment"`
	Name     string `gorm:"type:varchar(255)" json:"name" validate:"required"`
	Email    string `gorm:"type:varchar(255);unique_index" json:"email" validate:"required,email"`
	Password string `gorm:"type:varchar(255)" validate:"required,min=6"`
	Token    string `gorm:"type:varchar(255);unique_index" json:"token,omitempty"`
}

func NewUser() *User {
	return &User{}
}

func (user *User) PrepareUser() error {

	passworld, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	if err != nil {
		log.Fatalf("Erro na geracao de passoworld %v", err)
		return err
	}

	user.Password = string(passworld)
	user.Token = uuid.NewV4().String()

	err = user.Validate()
	if err != nil {
		log.Fatalf("Error na validacao do usuario %v", err)
		return err
	}

	return nil
}

func (user *User) Validate() error {
	if err := validate.Struct(user); err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				switch e.Field() {
				case "Name":
					return fmt.Errorf("name is required")
				case "Email":
					if e.Tag() == "required" {
						return fmt.Errorf("email is required")
					}
					return fmt.Errorf("invalid email format")
				case "Password":
					if e.Tag() == "required" {
						return fmt.Errorf("password is required")
					}
					return fmt.Errorf("password must be at least 6 characters")
				}
			}
		}
		return err
	}
	return nil
}

func (user *User) ValidatePassword(password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err
}
