package service

import (
	"GOLANG_SERVICE/internal/models"
	"GOLANG_SERVICE/internal/repository"
)

func CreateUser(user models.User) (int64, error) {
	return repository.CreateUser(user)
}

func GetUsers() ([]models.User, error) {
	return repository.GetAllUsers()
}

func GetUser(id string) (models.User, error) {
	return repository.GetUserByID(id)
}

func UpdateUser(id string, user models.User) error {
	return repository.UpdateUser(id, user)
}

func DeleteUser(id string) error {
	return repository.DeleteUser(id)
}