package data

import (
	"encoding/json"
	"expense-app/models"
	"os"
)

func SaveUser(users []models.User) error {
	file, err := os.Create("users.json")
	if err != nil {
		return err
	}
	defer file.Close()

	return json.NewEncoder(file).Encode(users)
}

/*func loadUser() ([]models.User, error) {
	var users []models.User
	file, err := os.Open("users.json")
	if err != nil {
		return users, err
	}
	defer file.Close()
	err = json.NewDecoder(file).Decode(&users)
	return users, err
}

/*
func CreateBackup() error {
	source, err := os.Open("users.json")
	if err != nil {
		return err
	}
	defer source.Close()

	backup, err := os.Create("backup.json")
	if err != nil {
		return err
	}
	defer backup.Close()
	_, err = io.Copy(backup, source)
	return err
}
func RestoreBackup() error {
	backup, err := os.Open("backup.json")
	if err != nil {
		return err
	}
	defer backup.Close()

	userFile, err := os.Create("users.json")
	if err != nil {
		return err
	}
	defer userFile.Close()
	_, err = io.Copy(userFile, backup)
	return err
}
*/
