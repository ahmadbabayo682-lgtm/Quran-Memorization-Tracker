package data

import (
	"encoding/json"
	"expense-app/models"
	"os"
)

func SaveTheme(settings models.ThemeSettings) error {
	file, err := os.Create("theme.json")
	if err != nil {
		return err
	}
	defer file.Close()

	return json.NewEncoder(file).Encode(settings)
}

func LoadTheme() (models.ThemeSettings, error) {
	var settings models.ThemeSettings
	file, err := os.Open("theme.json")
	if err != nil {
		return settings, err
	}
	defer file.Close()
	err = json.NewDecoder(file).Decode(&settings)
	return settings, err
}
