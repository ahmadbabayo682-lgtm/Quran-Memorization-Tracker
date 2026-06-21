package data

import (
	"encoding/json"
	"os"

	"expense-app/models"
)

const FileName = "expense.json"

func SaveExpense(expenses []models.Expense) error {
	data, err := json.Marshal(expenses)
	if err != nil {
		return err
	}
	return os.WriteFile(FileName, data, 0644)
}
func LoadExpenses() ([]models.Expense, error) {
	var expenses []models.Expense
	data, err := os.ReadFile(FileName)

	if err != nil {
		if os.IsNotExist(err) {
			return expenses, nil
		}
		return expenses, err
	}
	err = json.Unmarshal(data, &expenses)
	return expenses, err
}

const SettingsFile = "settings.json"

func SaveSettings(settings models.Settings) error {
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return os.WriteFile(SettingsFile, data, 0644)
}
func LoadSettings() (models.Settings, error) {
	var settings models.Settings
	data, err := os.ReadFile(SettingsFile)

	if err != nil {
		if os.IsNotExist(err) {
			return settings, nil
		}
		return settings, err
	}
	err = json.Unmarshal(data, &settings)
	return settings, err
}
func SaveUsers(users []models.User) error {
	data, err := json.Marshal(users)
	if err != nil {
		return err
	}
	return os.WriteFile("users.json", data, 0644)
}
func LoadUsers() ([]models.User, error) {
	var users []models.User
	data, err := os.ReadFile("users.json")
	if err != nil {
		if os.IsNotExist(err) {
			return users, nil
		}
		return users, err
	}
	err = json.Unmarshal(data, &users)
	return users, err
}
