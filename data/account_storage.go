package data

import (
	"encoding/json"
	"expense-app/models"
	"os"
)

const accountFile = "accounts.json"

func SaveAccounts(accounts []models.Account) error {
	data, err := json.MarshalIndent(
		accounts,
		"",
		" ",
	)
	if err != nil {
		return err
	}
	return os.WriteFile(
		accountFile,
		data,
		0644,
	)
}
func LoadAccounts() ([]models.Account, error) {
	var accounts []models.Account
	data, err := os.ReadFile(accountFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Account{}, nil
		}
		return nil, err
	}
	err = json.Unmarshal(
		data,
		&accounts,
	)
	if err != nil {
		return nil, err
	}
	return accounts, nil
}
