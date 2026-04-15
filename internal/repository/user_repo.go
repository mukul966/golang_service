package repository

import (
	"GOLANG_SERVICE/config"
	"GOLANG_SERVICE/internal/models"
)

func CreateUser(user models.User) (int64, error) {
	result, err := config.DB.Exec(
		"INSERT INTO users(name,email,age) VALUES (?,?,?)",
		user.Name, user.Email, user.Age,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetAllUsers() ([]models.User, error) {
	rows, err := config.DB.Query("SELECT id,name,email,age FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Name, &u.Email, &u.Age)
		users = append(users, u)
	}

	return users, nil
}

func GetUserByID(id string) (models.User, error) {
	var user models.User

	err := config.DB.QueryRow(
		"SELECT id,name,email,age FROM users WHERE id=?",
		id,
	).Scan(&user.ID, &user.Name, &user.Email, &user.Age)

	return user, err
}

func UpdateUser(id string, user models.User) error {
	_, err := config.DB.Exec(
		"UPDATE users SET name=?, email=?, age=? WHERE id=?",
		user.Name, user.Email, user.Age, id,
	)
	return err
}

func DeleteUser(id string) error {
	_, err := config.DB.Exec("DELETE FROM users WHERE id=?", id)
	return err
}