package repositories

import (
	"log"
	"myapp/cmd/api/domain"

	"github.com/jinzhu/gorm"
)

type UserRepository interface {
	InsertUser(user *domain.User) (*domain.User, error)
	FindById(id string) (*domain.User, error)
	FindAll() ([]domain.User, error)
	Login(email string, password string) (*domain.User, error)
}

type UserRepositoryDb struct {
	Db *gorm.DB
}

func (repo UserRepositoryDb) Insert(user *domain.User) (*domain.User, error) {
	err := user.PrepareUser()
	if err != nil {
		log.Printf("Erro na preparacao do usuario %v", err)
		return user, err
	}
	err = repo.Db.Create(user).Error
	if err != nil {
		log.Printf("Erro na insercao do usuario %v", err)
		return user, err
	}
	return user, nil
}

func (repo UserRepositoryDb) FindById(id string) (*domain.User, error) {
	var user domain.User
	err := repo.Db.First(&user, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (repo UserRepositoryDb) FindAll() ([]domain.User, error) {
	var users []domain.User
	err := repo.Db.Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (repo UserRepositoryDb) Login(email string, password string) (*domain.User, error) {
	var user domain.User
	err := repo.Db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}

	if err = user.ValidatePassword(password); err != nil {
		return nil, err
	}

	return &user, nil
}
